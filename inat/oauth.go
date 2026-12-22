package inat

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	// SiteURL is the iNaturalist website host that serves OAuth 2.0 endpoints
	// and mints short-lived JWT API tokens.
	SiteURL = "https://www.inaturalist.org"

	// OAuthClientID is birdsync's registered public (non-confidential)
	// iNaturalist OAuth application ID for PKCE login.
	OAuthClientID = "3MFAfsENvR8WoYeCMLgrKU0Kze8Rt_gqiT_lQcIKRYc"

	// OAuthRedirectURI is the loopback redirect URI registered for birdsync.
	OAuthRedirectURI = "http://127.0.0.1:8765/callback"

	// jwtRefreshMargin refreshes cached JWTs shortly before their exp claim so
	// a multi-hour sync never starts with an about-to-expire token.
	jwtRefreshMargin = 5 * time.Minute

	defaultCallbackTimeout = 5 * time.Minute
)

// ErrOAuthUnauthorized is returned when the saved OAuth access token is
// rejected by iNaturalist (typically expired or revoked by the user).
var ErrOAuthUnauthorized = errors.New("OAuth access token rejected by iNaturalist")

// Credentials stores saved OAuth credentials and the cached 24-hour JWT in a
// dedicated 0600 file separate from birdsync's sync state cache.
type Credentials struct {
	OAuthAccessToken  string    `json:"oauth_access_token,omitempty"`
	OAuthRefreshToken string    `json:"oauth_refresh_token,omitempty"`
	APIToken          string    `json:"api_token,omitempty"`
	APITokenExpiresAt time.Time `json:"api_token_expires_at,omitempty"`
}

// OAuthConfig configures OAuth 2.0 PKCE login, token persistence, and test seams.
type OAuthConfig struct {
	SiteURL         string
	ClientID        string
	RedirectURI     string
	CredentialsPath string
	UserAgent       string
	OpenBrowser     func(url string) error
	In              io.Reader
	Now             func() time.Time
	CallbackTimeout time.Duration
	HTTPClient      *http.Client
}

func (c OAuthConfig) withDefaults() OAuthConfig {
	if c.SiteURL == "" {
		c.SiteURL = SiteURL
	}
	c.SiteURL = strings.TrimRight(c.SiteURL, "/")
	if c.ClientID == "" {
		c.ClientID = strings.TrimSpace(os.Getenv("INAT_OAUTH_CLIENT_ID"))
	}
	if c.ClientID == "" {
		c.ClientID = OAuthClientID
	}
	if c.RedirectURI == "" {
		c.RedirectURI = OAuthRedirectURI
	}
	if c.CredentialsPath == "" {
		c.CredentialsPath = DefaultCredentialsPath()
	}
	if c.UserAgent == "" {
		c.UserAgent = "birdsync/0.1"
	}
	if c.OpenBrowser == nil {
		c.OpenBrowser = openBrowser
	}
	if c.In == nil {
		c.In = os.Stdin
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.CallbackTimeout <= 0 {
		c.CallbackTimeout = defaultCallbackTimeout
	}
	if c.HTTPClient == nil {
		c.HTTPClient = http.DefaultClient
	}
	return c
}

// DefaultCredentialsPath returns the default 0600 credentials file path:
// $XDG_CONFIG_HOME/birdsync/credentials.json when XDG_CONFIG_HOME is set,
// falling back to os.UserConfigDir()/birdsync/credentials.json.
func DefaultCredentialsPath() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "birdsync", "credentials.json")
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "birdsync", "credentials.json")
}

// openBrowser launches the user's default browser using stdlib-only OS commands
// so birdsync stays platform-independent without extra dependencies.
func openBrowser(rawURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", rawURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// LoadCredentials loads saved credentials from path. A missing file returns
// (nil, nil); unreadable or corrupt files return an error without echoing
// file contents so credentials cannot leak into logs.
func LoadCredentials(path string) (*Credentials, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading credentials file: %w", err)
	}
	var creds Credentials
	if err := json.Unmarshal(b, &creds); err != nil {
		return nil, errors.New("invalid credentials JSON file")
	}
	return &creds, nil
}

// SaveCredentials writes creds atomically to path with 0600 permissions inside a
// 0700 directory. Errors omit credential values.
func SaveCredentials(path string, creds *Credentials) error {
	if path == "" || creds == nil {
		return errors.New("credentials path and payload are required")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating credentials directory: %w", err)
	}
	b, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling credentials: %w", err)
	}
	tmp, err := os.CreateTemp(dir, "credentials-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp credentials file: %w", err)
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		tmp.Close()
		if !renamed {
			os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		return fmt.Errorf("setting credentials permissions: %w", err)
	}
	if _, err := tmp.Write(b); err != nil {
		return fmt.Errorf("writing temp credentials file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp credentials file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("renaming credentials file into place: %w", err)
	}
	renamed = true
	return nil
}

// Logout deletes any saved OAuth credentials file and reports whether a file
// was removed. Missing files succeed idempotently with removed=false.
func Logout(cfg OAuthConfig) (bool, error) {
	cfg = cfg.withDefaults()
	if cfg.CredentialsPath == "" {
		return false, nil
	}
	err := os.Remove(cfg.CredentialsPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("removing credentials file: %w", err)
	}
	return true, nil
}

func randomBase64URL(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func generatePKCE() (verifier, challenge string, err error) {
	verifier, err = randomBase64URL(48)
	if err != nil {
		return "", "", fmt.Errorf("generating PKCE verifier: %w", err)
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

func buildAuthorizeURL(siteURL, clientID, redirectURI, challenge, state string) (string, error) {
	u, err := url.Parse(strings.TrimRight(siteURL, "/") + "/oauth/authorize")
	if err != nil {
		return "", fmt.Errorf("building authorize URL: %w", err)
	}
	q := u.Query()
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("code_challenge_method", "S256")
	q.Set("code_challenge", challenge)
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// parseCallbackInput extracts the authorization code from either a full
// redirected callback URL or a pasted authorization code string.
func parseCallbackInput(raw, expectedState string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty authorization response")
	}
	if strings.Contains(s, "://") || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "?") {
		u, err := url.Parse(s)
		if err != nil {
			return "", errors.New("invalid callback URL")
		}
		q := u.Query()
		if errCode := strings.TrimSpace(q.Get("error")); errCode != "" {
			if desc := strings.TrimSpace(q.Get("error_description")); desc != "" {
				return "", fmt.Errorf("authorization denied: %s (%s)", errCode, desc)
			}
			return "", fmt.Errorf("authorization denied: %s", errCode)
		}
		if gotState := q.Get("state"); gotState != "" && gotState != expectedState {
			return "", errors.New("OAuth callback state mismatch")
		}
		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			return "", errors.New("callback URL contains no authorization code")
		}
		return code, nil
	}
	if after, ok := strings.CutPrefix(s, "code="); ok {
		s = strings.TrimSpace(after)
	}
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return "", errors.New("invalid authorization code")
	}
	return s, nil
}

type callbackResult struct {
	code string
	err  error
}

// startLoopbackServer binds a temporary local HTTP server for the OAuth PKCE
// redirect callback. Using port 0 in redirectURI allows parallel unit tests
// without fixed-port collisions.
func startLoopbackServer(redirURL *url.URL, expectedState string, resCh chan<- callbackResult) (net.Listener, string, *http.Server, error) {
	ln, err := net.Listen("tcp", redirURL.Host)
	if err != nil {
		return nil, "", nil, err
	}
	actualRedirect := *redirURL
	if redirURL.Port() == "0" {
		actualRedirect.Host = ln.Addr().String()
	}
	callbackPath := actualRedirect.Path
	if callbackPath == "" {
		callbackPath = "/"
	}

	var once sync.Once
	send := func(res callbackResult) {
		once.Do(func() {
			resCh <- res
		})
	}

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errCode := strings.TrimSpace(q.Get("error")); errCode != "" {
			msg := errCode
			if desc := strings.TrimSpace(q.Get("error_description")); desc != "" {
				msg = errCode + ": " + desc
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "<!doctype html><html><body><h1>birdsync authorization failed</h1><p>%s</p></body></html>", html.EscapeString(msg))
			send(callbackResult{err: fmt.Errorf("authorization denied: %s", msg)})
			return
		}
		if q.Get("state") != expectedState {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, "<!doctype html><html><body><h1>birdsync authorization failed</h1><p>State mismatch.</p></body></html>")
			send(callbackResult{err: errors.New("OAuth callback state mismatch")})
			return
		}
		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, "<!doctype html><html><body><h1>birdsync authorization failed</h1><p>Missing authorization code.</p></body></html>")
			send(callbackResult{err: errors.New("OAuth callback missing authorization code")})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><html><body><h1>birdsync authorized</h1><p>Authentication complete. You may close this window and return to your terminal.</p></body></html>")
		send(callbackResult{code: code})
	})

	srv := &http.Server{Handler: mux}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			send(callbackResult{err: fmt.Errorf("OAuth callback server: %w", err)})
		}
	}()
	return ln, actualRedirect.String(), srv, nil
}

// Login runs the OAuth 2.0 Authorization Code + PKCE browser flow (with manual
// callback URL/code paste fallback), mints an initial JWT via /users/api_token,
// and saves the credentials atomically to disk with 0600 permissions.
func Login(cfg OAuthConfig) (*Credentials, error) {
	cfg = cfg.withDefaults()
	verifier, challenge, err := generatePKCE()
	if err != nil {
		return nil, err
	}
	state, err := randomBase64URL(24)
	if err != nil {
		return nil, fmt.Errorf("generating OAuth state: %w", err)
	}
	redirURL, err := url.Parse(cfg.RedirectURI)
	if err != nil || redirURL.Scheme != "http" || redirURL.Host == "" {
		return nil, fmt.Errorf("invalid OAuth redirect URI %q", cfg.RedirectURI)
	}

	callbackCh := make(chan callbackResult, 1)
	ln, effectiveRedirect, srv, listenErr := startLoopbackServer(redirURL, state, callbackCh)
	if srv != nil {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = srv.Shutdown(ctx)
			_ = ln.Close()
		}()
	} else {
		effectiveRedirect = redirURL.String()
	}

	authURL, err := buildAuthorizeURL(cfg.SiteURL, cfg.ClientID, effectiveRedirect, challenge, state)
	if err != nil {
		return nil, err
	}

	browserErr := cfg.OpenBrowser(authURL)
	if browserErr == nil {
		log.Printf("Opening iNaturalist authorization page in your browser.\nIf it does not open automatically, visit:\n%s", authURL)
	} else {
		log.Printf("Could not open browser (%v).\nOpen this URL in your browser to authorize birdsync:\n%s", browserErr, authURL)
	}

	if listenErr != nil {
		log.Printf("Loopback callback listener unavailable (%v); after approving, paste the redirected callback URL or authorization code below:", listenErr)
	} else if browserErr != nil {
		log.Print("Waiting for localhost callback, or paste the redirected callback URL or authorization code below:")
	}

	code, err := awaitAuthorizationCode(cfg, state, listenErr, browserErr, callbackCh)
	if err != nil {
		return nil, err
	}

	tokResp, err := exchangeAuthCode(cfg, code, effectiveRedirect, verifier)
	if err != nil {
		return nil, err
	}
	apiToken, expiresAt, err := fetchAPIToken(cfg, tokResp.AccessToken)
	if err != nil {
		return nil, err
	}

	creds := &Credentials{
		OAuthAccessToken:  tokResp.AccessToken,
		OAuthRefreshToken: tokResp.RefreshToken,
		APIToken:          apiToken,
		APITokenExpiresAt: expiresAt,
	}
	if err := SaveCredentials(cfg.CredentialsPath, creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func awaitAuthorizationCode(cfg OAuthConfig, expectedState string, listenErr, browserErr error, callbackCh <-chan callbackResult) (string, error) {
	if listenErr != nil && cfg.In == nil {
		return "", fmt.Errorf("listening for OAuth callback: %w", listenErr)
	}

	var stdinCh chan callbackResult
	if (listenErr != nil || browserErr != nil) && cfg.In != nil {
		stdinCh = make(chan callbackResult, 1)
		go func() {
			scanner := bufio.NewScanner(cfg.In)
			for scanner.Scan() {
				code, err := parseCallbackInput(scanner.Text(), expectedState)
				if err != nil {
					log.Printf("Invalid authorization response: %v; try again:", err)
					continue
				}
				stdinCh <- callbackResult{code: code}
				return
			}
			if err := scanner.Err(); err != nil {
				stdinCh <- callbackResult{err: fmt.Errorf("reading authorization code: %w", err)}
				return
			}
			stdinCh <- callbackResult{err: errors.New("no authorization code provided")}
		}()
	}

	timer := time.NewTimer(cfg.CallbackTimeout)
	defer timer.Stop()

	select {
	case res := <-callbackCh:
		if res.err != nil {
			return "", res.err
		}
		return res.code, nil
	case res := <-stdinCh:
		if res.err != nil {
			return "", res.err
		}
		return res.code, nil
	case <-timer.C:
		return "", errors.New("timed out waiting for iNaturalist OAuth authorization")
	}
}

type oauthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

func postOAuthToken(cfg OAuthConfig, form url.Values) (*oauthTokenResponse, error) {
	req, err := http.NewRequest(http.MethodPost, cfg.SiteURL+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("building OAuth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", cfg.UserAgent)

	resp, err := cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting OAuth token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("%w: %s", ErrOAuthUnauthorized, resp.Status)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OAuth token endpoint failed: %w", newStatusError(resp))
	}

	// Never echo raw JSON on parse errors so access tokens cannot leak into logs.
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading OAuth token response: %w", err)
	}
	var out oauthTokenResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, errors.New("invalid JSON response from OAuth token endpoint")
	}
	out.AccessToken = strings.TrimSpace(out.AccessToken)
	out.RefreshToken = strings.TrimSpace(out.RefreshToken)
	if out.AccessToken == "" {
		return nil, errors.New("OAuth token response contained no access_token")
	}
	return &out, nil
}

func exchangeAuthCode(cfg OAuthConfig, code, redirectURI, verifier string) (*oauthTokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")
	form.Set("code_verifier", verifier)
	return postOAuthToken(cfg, form)
}

func refreshOAuthToken(cfg OAuthConfig, refreshToken string) (*oauthTokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	form.Set("refresh_token", refreshToken)
	form.Set("grant_type", "refresh_token")
	return postOAuthToken(cfg, form)
}

func fetchAPIToken(cfg OAuthConfig, oauthAccessToken string) (string, time.Time, error) {
	req, err := http.NewRequest(http.MethodGet, cfg.SiteURL+"/users/api_token", nil)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("building api_token request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+oauthAccessToken)
	req.Header.Set("User-Agent", cfg.UserAgent)

	resp, err := cfg.HTTPClient.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("fetching iNaturalist API token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", time.Time{}, fmt.Errorf("%w: %s", ErrOAuthUnauthorized, resp.Status)
	}
	if resp.StatusCode != http.StatusOK {
		return "", time.Time{}, fmt.Errorf("fetching iNaturalist API token: %w", newStatusError(resp))
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("reading iNaturalist API token: %w", err)
	}
	tok, err := ParseAPIToken(string(b))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("parsing /users/api_token response: %w", err)
	}
	exp, _ := JWTExpiry(tok)
	return tok, exp, nil
}

// ResolveCredentials returns a valid JWT/API token and iNaturalist user ID.
//
// Resolution order:
//  1. INAT_API_TOKEN (manual/CI override; leaves saved OAuth credentials untouched)
//  2. Cached JWT from OAuth credentials if valid and not within 5 minutes of expiry
//  3. Fresh JWT minted via GET /users/api_token using the saved OAuth access token
//     (refreshing via refresh_token if available)
//  4. Interactive OAuth 2.0 PKCE login when no usable saved OAuth token exists
//
// The user ID comes from INAT_USER_ID if set, else the JWT's user_id claim,
// else an interactive prompt.
func ResolveCredentials(cfg OAuthConfig) (apiToken, userID string, err error) {
	return resolveCredentials(os.Getenv("INAT_API_TOKEN"), os.Getenv("INAT_USER_ID"), cfg)
}

// ResolveUserID resolves the user's iNaturalist user ID from INAT_USER_ID,
// the JWT's user_id claim, or cfg.In (defaulting to os.Stdin).
func ResolveUserID(cfg OAuthConfig, apiToken string) (string, error) {
	cfg = cfg.withDefaults()
	return getUserID(os.Getenv("INAT_USER_ID"), apiToken, cfg.In)
}

func resolveCredentials(envToken, envUserID string, cfg OAuthConfig) (string, string, error) {
	cfg = cfg.withDefaults()
	var apiToken string
	if envToken != "" {
		var err error
		apiToken, err = ParseAPIToken(envToken)
		if err != nil {
			return "", "", fmt.Errorf("INAT_API_TOKEN: %w", err)
		}
	} else {
		var err error
		apiToken, err = resolveOAuthAPIToken(cfg)
		if err != nil {
			return "", "", err
		}
	}

	userID, err := getUserID(envUserID, apiToken, cfg.In)
	if err != nil {
		return "", "", err
	}
	return apiToken, userID, nil
}

func resolveOAuthAPIToken(cfg OAuthConfig) (string, error) {
	creds, err := LoadCredentials(cfg.CredentialsPath)
	if err != nil {
		log.Printf("Warning: ignoring credentials file (%v); starting iNaturalist login", err)
		creds = nil
	}

	now := cfg.Now().UTC()
	if creds != nil && creds.OAuthAccessToken != "" {
		if creds.APIToken != "" && !creds.APITokenExpiresAt.IsZero() && now.Add(jwtRefreshMargin).Before(creds.APITokenExpiresAt) {
			return creds.APIToken, nil
		}
		tok, exp, err := fetchAPIToken(cfg, creds.OAuthAccessToken)
		if err == nil {
			creds.APIToken = tok
			creds.APITokenExpiresAt = exp
			if saveErr := SaveCredentials(cfg.CredentialsPath, creds); saveErr != nil {
				log.Printf("Warning: could not update cached API token (%v)", saveErr)
			}
			return tok, nil
		}
		if !errors.Is(err, ErrOAuthUnauthorized) {
			return "", err
		}
		if creds.OAuthRefreshToken != "" {
			if tokResp, refErr := refreshOAuthToken(cfg, creds.OAuthRefreshToken); refErr == nil {
				creds.OAuthAccessToken = tokResp.AccessToken
				if tokResp.RefreshToken != "" {
					creds.OAuthRefreshToken = tokResp.RefreshToken
				}
				if tok, exp, apiErr := fetchAPIToken(cfg, creds.OAuthAccessToken); apiErr == nil {
					creds.APIToken = tok
					creds.APITokenExpiresAt = exp
					if saveErr := SaveCredentials(cfg.CredentialsPath, creds); saveErr != nil {
						log.Printf("Warning: could not update cached API token (%v)", saveErr)
					}
					return tok, nil
				}
			}
		}
		log.Print("Saved iNaturalist session expired or was revoked; starting OAuth login...")
	}

	creds, err = Login(cfg)
	if err != nil {
		return "", err
	}
	return creds.APIToken, nil
}
