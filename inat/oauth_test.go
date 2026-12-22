package inat

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDefaultCredentialsPath(t *testing.T) {
	customDir := filepath.Join(t.TempDir(), "xdg-cfg")
	t.Setenv("XDG_CONFIG_HOME", customDir)
	got := DefaultCredentialsPath()
	want := filepath.Join(customDir, "birdsync", "credentials.json")
	if got != want {
		t.Errorf("DefaultCredentialsPath() with XDG_CONFIG_HOME = %q, want %q", got, want)
	}
}

func TestOAuthPKCELogin_LoopbackCallback(t *testing.T) {
	origOut := log.Writer()
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(origOut)

	t.Setenv("INAT_API_TOKEN", "")
	t.Setenv("INAT_USER_ID", "")
	t.Setenv("INAT_OAUTH_CLIENT_ID", "")

	now := time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	futureExp := now.Add(24 * time.Hour).Unix()
	wantJWT := makeTestJWT(t, map[string]any{"user_id": 4242, "exp": futureExp})

	var mu sync.Mutex
	var capturedAuthQuery url.Values
	var tokenForm url.Values
	var apiTokenAuth string
	var apiTokenUA string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			if r.Method != http.MethodPost {
				t.Errorf("/oauth/token method = %s, want POST", r.Method)
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			vals, err := url.ParseQuery(string(body))
			if err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			tokenForm = vals
			mu.Unlock()
			json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "oauth-access-123",
				"refresh_token": "oauth-refresh-456",
				"token_type":    "Bearer",
			})
		case "/users/api_token":
			if r.Method != http.MethodGet {
				t.Errorf("/users/api_token method = %s, want GET", r.Method)
			}
			mu.Lock()
			apiTokenAuth = r.Header.Get("Authorization")
			apiTokenUA = r.Header.Get("User-Agent")
			mu.Unlock()
			json.NewEncoder(w).Encode(map[string]string{
				"api_token": wantJWT,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	credsPath := filepath.Join(t.TempDir(), "nested", "credentials.json")
	browserErrCh := make(chan error, 1)

	cfg := OAuthConfig{
		SiteURL:         server.URL,
		RedirectURI:     "http://127.0.0.1:0/callback",
		CredentialsPath: credsPath,
		UserAgent:       "birdsync-test/1.0",
		Now:             func() time.Time { return now },
		CallbackTimeout: 2 * time.Second,
		In:              strings.NewReader(""),
		OpenBrowser: func(rawURL string) error {
			u, err := url.Parse(rawURL)
			if err != nil {
				return err
			}
			if u.Path != "/oauth/authorize" {
				t.Errorf("authorize path = %q, want /oauth/authorize", u.Path)
			}
			q := u.Query()
			mu.Lock()
			capturedAuthQuery = q
			mu.Unlock()

			// Simulate the user approving the app in their browser and
			// iNaturalist redirecting back to the loopback callback URI.
			go func() {
				cbURL, err := url.Parse(q.Get("redirect_uri"))
				if err != nil {
					browserErrCh <- err
					return
				}
				cbQ := cbURL.Query()
				cbQ.Set("code", "auth-code-789")
				cbQ.Set("state", q.Get("state"))
				cbURL.RawQuery = cbQ.Encode()
				resp, err := http.Get(cbURL.String())
				if err != nil {
					browserErrCh <- err
					return
				}
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Errorf("callback GET status = %d, want 200", resp.StatusCode)
				}
				browserErrCh <- nil
			}()
			return nil
		},
	}

	creds, err := Login(cfg)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if err := <-browserErrCh; err != nil {
		t.Fatalf("simulated browser callback error = %v", err)
	}

	if capturedAuthQuery.Get("client_id") != OAuthClientID {
		t.Errorf("client_id = %q, want %q", capturedAuthQuery.Get("client_id"), OAuthClientID)
	}
	if capturedAuthQuery.Get("response_type") != "code" {
		t.Errorf("response_type = %q, want code", capturedAuthQuery.Get("response_type"))
	}
	if capturedAuthQuery.Get("code_challenge_method") != "S256" {
		t.Errorf("code_challenge_method = %q, want S256", capturedAuthQuery.Get("code_challenge_method"))
	}
	verifier := tokenForm.Get("code_verifier")
	if len(verifier) < 43 || len(verifier) > 128 {
		t.Errorf("code_verifier length = %d, want 43..128", len(verifier))
	}
	sum := sha256.Sum256([]byte(verifier))
	wantChallenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if got := capturedAuthQuery.Get("code_challenge"); got != wantChallenge {
		t.Errorf("code_challenge = %q, want S256(%s) = %q", got, "verifier", wantChallenge)
	}
	if tokenForm.Get("client_secret") != "" {
		t.Errorf("public PKCE token exchange sent client_secret")
	}
	if tokenForm.Get("grant_type") != "authorization_code" {
		t.Errorf("grant_type = %q, want authorization_code", tokenForm.Get("grant_type"))
	}
	if tokenForm.Get("code") != "auth-code-789" {
		t.Errorf("code = %q, want auth-code-789", tokenForm.Get("code"))
	}
	if tokenForm.Get("redirect_uri") != capturedAuthQuery.Get("redirect_uri") {
		t.Errorf("redirect_uri mismatch: token=%q auth=%q", tokenForm.Get("redirect_uri"), capturedAuthQuery.Get("redirect_uri"))
	}
	if apiTokenAuth != "Bearer oauth-access-123" {
		t.Errorf("/users/api_token Authorization = %q, want Bearer oauth-access-123", apiTokenAuth)
	}
	if apiTokenUA != "birdsync-test/1.0" {
		t.Errorf("/users/api_token User-Agent = %q, want birdsync-test/1.0", apiTokenUA)
	}
	if creds.APIToken != wantJWT || creds.OAuthAccessToken != "oauth-access-123" || creds.OAuthRefreshToken != "oauth-refresh-456" {
		t.Errorf("unexpected returned credentials: %+v", creds)
	}
	if !creds.APITokenExpiresAt.Equal(time.Unix(futureExp, 0).UTC()) {
		t.Errorf("APITokenExpiresAt = %v, want %v", creds.APITokenExpiresAt, time.Unix(futureExp, 0).UTC())
	}

	info, err := os.Stat(credsPath)
	if err != nil {
		t.Fatalf("Stat(%s): %v", credsPath, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("credentials file permissions = %04o, want 0600", perm)
	}
	loaded, err := LoadCredentials(credsPath)
	if err != nil {
		t.Fatalf("LoadCredentials() error = %v", err)
	}
	if loaded == nil || loaded.APIToken != wantJWT || loaded.OAuthAccessToken != "oauth-access-123" {
		t.Errorf("loaded credentials = %+v, want saved JWT and OAuth token", loaded)
	}
}

func TestOAuthPKCELogin_CSRFStateAndManualFallback(t *testing.T) {
	origOut := log.Writer()
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(origOut)

	wantJWT := makeTestJWT(t, map[string]any{"user_id": 77, "exp": time.Now().Add(24 * time.Hour).Unix()})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			body, _ := io.ReadAll(r.Body)
			vals, _ := url.ParseQuery(string(body))
			json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok-for-" + vals.Get("code"),
			})
		case "/users/api_token":
			json.NewEncoder(w).Encode(map[string]string{"api_token": wantJWT})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Run("loopback rejects state mismatch", func(t *testing.T) {
		credsPath := filepath.Join(t.TempDir(), "credentials.json")
		cbStatusCh := make(chan int, 1)
		cfg := OAuthConfig{
			SiteURL:         server.URL,
			RedirectURI:     "http://127.0.0.1:0/callback",
			CredentialsPath: credsPath,
			CallbackTimeout: 2 * time.Second,
			In:              strings.NewReader(""),
			OpenBrowser: func(rawURL string) error {
				u, _ := url.Parse(rawURL)
				cbURL, _ := url.Parse(u.Query().Get("redirect_uri"))
				q := cbURL.Query()
				q.Set("code", "bad-code")
				q.Set("state", "wrong-state")
				cbURL.RawQuery = q.Encode()
				go func() {
					resp, err := http.Get(cbURL.String())
					if err != nil {
						cbStatusCh <- -1
						return
					}
					resp.Body.Close()
					cbStatusCh <- resp.StatusCode
				}()
				return nil
			},
		}
		if _, err := Login(cfg); err == nil {
			t.Fatal("Login() succeeded despite state mismatch")
		}
		if code := <-cbStatusCh; code != http.StatusBadRequest {
			t.Errorf("callback status on state mismatch = %d, want 400", code)
		}
	})

	t.Run("manual URL paste when OpenBrowser fails", func(t *testing.T) {
		credsPath := filepath.Join(t.TempDir(), "credentials.json")
		pr, pw := io.Pipe()
		defer pr.Close()

		cfg := OAuthConfig{
			SiteURL:         server.URL,
			RedirectURI:     "http://127.0.0.1:0/callback",
			CredentialsPath: credsPath,
			CallbackTimeout: 2 * time.Second,
			In:              pr,
			OpenBrowser: func(rawURL string) error {
				u, _ := url.Parse(rawURL)
				st := u.Query().Get("state")
				go func() {
					defer pw.Close()
					// First send an invalid line, then a full pasted callback URL.
					io.WriteString(pw, "http://127.0.0.1:8765/callback?error=temporarily_unavailable\n")
					io.WriteString(pw, "http://127.0.0.1:8765/callback?code=manual-42&state="+st+"\n")
				}()
				return errors.New("headless terminal")
			},
		}
		creds, err := Login(cfg)
		if err != nil {
			t.Fatalf("Login() manual fallback error = %v", err)
		}
		if creds.OAuthAccessToken != "tok-for-manual-42" {
			t.Errorf("OAuthAccessToken = %q, want tok-for-manual-42", creds.OAuthAccessToken)
		}
	})

	t.Run("EOF without browser or fallback writes no credentials", func(t *testing.T) {
		credsPath := filepath.Join(t.TempDir(), "credentials.json")
		cfg := OAuthConfig{
			SiteURL:         server.URL,
			RedirectURI:     "http://127.0.0.1:0/callback",
			CredentialsPath: credsPath,
			CallbackTimeout: 2 * time.Second,
			In:              strings.NewReader(""),
			OpenBrowser:     func(string) error { return errors.New("no browser") },
		}
		if _, err := Login(cfg); err == nil {
			t.Fatal("Login() succeeded on EOF without authorization")
		}
		if _, err := os.Stat(credsPath); !os.IsNotExist(err) {
			t.Errorf("credentials file %s should not exist on failed login", credsPath)
		}
	})
}

func TestResolveCredentials_JWTCacheAndRefresh(t *testing.T) {
	origOut := log.Writer()
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(origOut)

	t.Setenv("INAT_API_TOKEN", "")
	t.Setenv("INAT_USER_ID", "")

	now := time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	cachedJWT := makeTestJWT(t, map[string]any{"user_id": 1001, "exp": now.Add(2 * time.Hour).Unix()})
	freshJWT := makeTestJWT(t, map[string]any{"user_id": 1001, "exp": now.Add(24 * time.Hour).Unix()})
	reauthedJWT := makeTestJWT(t, map[string]any{"user_id": 2002, "exp": now.Add(24 * time.Hour).Unix()})

	var apiTokenHits int
	var refreshTokenHits int
	var mode string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/api_token":
			apiTokenHits++
			switch mode {
			case "ok":
				json.NewEncoder(w).Encode(map[string]string{"api_token": freshJWT})
			case "refresh_then_ok":
				if r.Header.Get("Authorization") == "Bearer refreshed-oauth" {
					json.NewEncoder(w).Encode(map[string]string{"api_token": freshJWT})
					return
				}
				w.WriteHeader(http.StatusUnauthorized)
			case "revoked_then_relogin":
				if r.Header.Get("Authorization") == "Bearer brand-new-oauth" {
					json.NewEncoder(w).Encode(map[string]string{"api_token": reauthedJWT})
					return
				}
				w.WriteHeader(http.StatusUnauthorized)
			default:
				t.Errorf("unexpected /users/api_token request in mode %q", mode)
			}
		case "/oauth/token":
			body, _ := io.ReadAll(r.Body)
			vals, _ := url.ParseQuery(string(body))
			if vals.Get("grant_type") == "refresh_token" {
				refreshTokenHits++
				if mode == "refresh_then_ok" {
					json.NewEncoder(w).Encode(map[string]string{
						"access_token":  "refreshed-oauth",
						"refresh_token": "next-refresh",
					})
					return
				}
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{
				"access_token": "brand-new-oauth",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	credsPath := filepath.Join(t.TempDir(), "credentials.json")
	cfg := OAuthConfig{
		SiteURL:         server.URL,
		RedirectURI:     "http://127.0.0.1:0/callback",
		CredentialsPath: credsPath,
		Now:             func() time.Time { return now },
		CallbackTimeout: 2 * time.Second,
		In:              strings.NewReader(""),
		OpenBrowser: func(rawURL string) error {
			u, _ := url.Parse(rawURL)
			cbURL, _ := url.Parse(u.Query().Get("redirect_uri"))
			q := cbURL.Query()
			q.Set("code", "reauth-code")
			q.Set("state", u.Query().Get("state"))
			cbURL.RawQuery = q.Encode()
			go func() {
				resp, err := http.Get(cbURL.String())
				if err == nil {
					resp.Body.Close()
				}
			}()
			return nil
		},
	}

	// 1. Unexpired cached JWT (>5m left) is reused without HTTP calls.
	mode = "unused"
	if err := SaveCredentials(credsPath, &Credentials{
		OAuthAccessToken:  "saved-oauth",
		OAuthRefreshToken: "saved-refresh",
		APIToken:          cachedJWT,
		APITokenExpiresAt: now.Add(2 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	tok, uid, err := ResolveCredentials(cfg)
	if err != nil {
		t.Fatalf("ResolveCredentials(cached) error = %v", err)
	}
	if tok != cachedJWT || uid != "1001" {
		t.Errorf("got (%q, %q), want (%q, 1001)", tok, uid, cachedJWT)
	}
	if apiTokenHits != 0 || refreshTokenHits != 0 {
		t.Errorf("expected 0 HTTP hits on cached JWT, got apiToken=%d refresh=%d", apiTokenHits, refreshTokenHits)
	}

	// 2. INAT_API_TOKEN takes precedence cleanly and leaves credentials.json untouched.
	envJWT := makeTestJWT(t, map[string]any{"user_id": 9999})
	t.Setenv("INAT_API_TOKEN", `{"api_token":"`+envJWT+`"}`)
	tok, uid, err = ResolveCredentials(cfg)
	if err != nil || tok != envJWT || uid != "9999" {
		t.Errorf("ResolveCredentials(INAT_API_TOKEN) = (%q, %q, %v), want (%q, 9999, nil)", tok, uid, err, envJWT)
	}
	t.Setenv("INAT_API_TOKEN", "")
	if loaded, _ := LoadCredentials(credsPath); loaded == nil || loaded.APIToken != cachedJWT {
		t.Errorf("INAT_API_TOKEN overwrote saved credentials: %+v", loaded)
	}

	// 3. Cached JWT within 5 minutes of exp refreshes via GET /users/api_token.
	mode = "ok"
	if err := SaveCredentials(credsPath, &Credentials{
		OAuthAccessToken:  "saved-oauth",
		APIToken:          cachedJWT,
		APITokenExpiresAt: now.Add(4 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	tok, uid, err = ResolveCredentials(cfg)
	if err != nil || tok != freshJWT || uid != "1001" {
		t.Fatalf("ResolveCredentials(expiring) = (%q, %q, %v), want (%q, 1001, nil)", tok, uid, err, freshJWT)
	}
	if apiTokenHits != 1 {
		t.Errorf("apiTokenHits = %d, want 1", apiTokenHits)
	}

	// 4. 401 on /users/api_token uses refresh_token when present.
	apiTokenHits = 0
	refreshTokenHits = 0
	mode = "refresh_then_ok"
	if err := SaveCredentials(credsPath, &Credentials{
		OAuthAccessToken:  "expired-oauth",
		OAuthRefreshToken: "saved-refresh",
	}); err != nil {
		t.Fatal(err)
	}
	tok, _, err = ResolveCredentials(cfg)
	if err != nil || tok != freshJWT {
		t.Fatalf("ResolveCredentials(refresh) = (%q, %v), want %q", tok, err, freshJWT)
	}
	if refreshTokenHits != 1 {
		t.Errorf("refreshTokenHits = %d, want 1", refreshTokenHits)
	}
	if loaded, _ := LoadCredentials(credsPath); loaded.OAuthAccessToken != "refreshed-oauth" || loaded.OAuthRefreshToken != "next-refresh" {
		t.Errorf("refreshed credentials not saved: %+v", loaded)
	}

	// 5. Revoked OAuth token + failed refresh falls back to PKCE re-login.
	mode = "revoked_then_relogin"
	if err := SaveCredentials(credsPath, &Credentials{
		OAuthAccessToken:  "revoked-oauth",
		OAuthRefreshToken: "bad-refresh",
	}); err != nil {
		t.Fatal(err)
	}
	tok, uid, err = ResolveCredentials(cfg)
	if err != nil || tok != reauthedJWT || uid != "2002" {
		t.Fatalf("ResolveCredentials(relogin) = (%q, %q, %v), want (%q, 2002, nil)", tok, uid, err, reauthedJWT)
	}

	// 6. Logout removes credentials idempotently.
	removed, err := Logout(cfg)
	if err != nil || !removed {
		t.Fatalf("first Logout() = (%v, %v), want (true, nil)", removed, err)
	}
	removed, err = Logout(cfg)
	if err != nil || removed {
		t.Fatalf("second Logout() = (%v, %v), want (false, nil)", removed, err)
	}
}

func TestOAuthCredentialsNeverExposed(t *testing.T) {
	const (
		secretAccess  = "SECRET_OAUTH_ACCESS_SENTINEL"
		secretRefresh = "SECRET_OAUTH_REFRESH_SENTINEL"
		secretCode    = "SECRET_AUTH_CODE_SENTINEL"
		secretAPI     = "SECRET_MINTED_JWT_SENTINEL"
	)

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	checkNoLeak := func(where string, err error) {
		t.Helper()
		for _, secret := range []string{secretAccess, secretRefresh, secretCode, secretAPI} {
			if err != nil && strings.Contains(err.Error(), secret) {
				t.Errorf("%s: error leaked %q: %v", where, secret, err)
			}
			if strings.Contains(logBuf.String(), secret) {
				t.Errorf("%s: log leaked %q", where, secret)
			}
		}
	}

	// Malformed credentials file on disk must not echo file contents.
	credsPath := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(credsPath, []byte(`{"oauth_access_token":"`+secretAccess), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadCredentials(credsPath)
	checkNoLeak("corrupt credentials file", err)

	// Invalid pasted callback input containing sensitive tokens must not echo input.
	_, err = parseCallbackInput("http://127.0.0.1:8765/callback?code="+secretCode+"&state=wrong", "expected")
	checkNoLeak("callback state mismatch", err)
	_, err = parseCallbackInput(secretAccess+" "+secretRefresh, "expected")
	checkNoLeak("malformed pasted code", err)

	// OAuth token endpoint returning invalid JSON after an access token sentinel.
	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			w.Write([]byte(`{"access_token":"` + secretAccess))
		case "/users/api_token":
			w.Write([]byte(`{"api_token":"` + secretAPI))
		}
	}))
	defer badServer.Close()

	cfg := OAuthConfig{SiteURL: badServer.URL, HTTPClient: badServer.Client()}
	_, err = exchangeAuthCode(cfg, secretCode, "http://127.0.0.1:8765/callback", "verifier-val")
	checkNoLeak("malformed /oauth/token JSON", err)
	_, _, err = fetchAPIToken(cfg, secretAccess)
	checkNoLeak("malformed /users/api_token JSON", err)
}
