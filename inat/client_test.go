package inat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// newTestClient returns a client with pacing switched off. Only the pacing
// tests want a real delay between requests; everywhere else it would add
// minutes to the suite and cover nothing.
func newTestClient(baseURL, apiToken, userAgent string) *Client {
	c := NewClient(baseURL, apiToken, userAgent)
	c.SetMinRequestInterval(0)
	return c
}

func TestClient_CreateObservation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/observations" {
			t.Errorf("Expected path /observations, got %s", r.URL.Path)
		}
		// Every request identifies the client and carries the token
		// (birdsync.inatUserAgent). iNaturalist may throttle a client that omits either.
		if got := r.Header.Get("User-Agent"); got != "test-user-agent" {
			t.Errorf("User-Agent = %q, want %q (birdsync.inatUserAgent)", got, "test-user-agent")
		}
		if got := r.Header.Get("Authorization"); got != "test-token" {
			t.Errorf("Authorization = %q, want %q", got, "test-token")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")

	obs := Observation{UUID: uuid.New()}
	if err := client.CreateObservation(obs); err != nil {
		t.Errorf("CreateObservation() error = %v", err)
	}
}

// TestClient_UpdateObservation checks that an update always sets
// ignore_photos. Without it, iNaturalist treats the absent photo list as an
// instruction to detach the observation's photos — so birdsync appending an
// asset URL to a description would silently destroy the media it just
// uploaded. Nothing asserted this before.
func TestClient_UpdateObservation(t *testing.T) {
	obsUUID := uuid.New()
	var body UpdateObservation
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("Expected PUT, got %s", r.Method)
		}
		expectedPath := fmt.Sprintf("/observations/%s", obsUUID)
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("Decoding request body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")

	obs := Observation{UUID: obsUUID, Description: "updated"}
	if err := client.UpdateObservation(obs); err != nil {
		t.Errorf("UpdateObservation() error = %v", err)
	}
	if !body.IgnorePhotos {
		t.Error("ignore_photos = false, want true: an update must not detach attached media (tech.updateKeepsPhotos)")
	}
	if body.Observation.Description != "updated" {
		t.Errorf("Description = %q, want %q", body.Observation.Description, "updated")
	}
}

func TestClient_DeleteObservation(t *testing.T) {
	obsUUID := uuid.New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}
		expectedPath := fmt.Sprintf("/observations/%s", obsUUID)
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")

	if err := client.DeleteObservation(obsUUID); err != nil {
		t.Errorf("DeleteObservation() error = %v", err)
	}
}

// TestStatusErrorIncludesBody checks that a refusal carries iNaturalist's
// explanation. Without it every failure read "bad HTTP status: 422
// Unprocessable Entity", whether the file was too large, the format
// unsupported, or the asset withdrawn — and the user had no way to tell which.
func TestStatusErrorIncludesBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "File is too large (max 50 MB)", http.StatusUnprocessableEntity)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")
	err := client.CreateObservation(Observation{})
	if err == nil {
		t.Fatal("CreateObservation() against a refusing server returned no error")
	}
	if !strings.Contains(err.Error(), "File is too large") {
		t.Errorf("Error %q doesn't include the server's explanation (tech.errorsIncludeBody)", err)
	}

	var statusErr *StatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("Error %v is not a *StatusError, so callers can't classify it (product.permanentUploadFailureRecorded)", err)
	}
	if !statusErr.Permanent() {
		t.Error("422 should be permanent: the service rejected the file itself (product.permanentUploadFailureRecorded)")
	}
}

// TestStatusErrorPermanence pins the classification down case by case. Getting
// it wrong in one direction retries forever; in the other it discards a user's
// photo on a transient error.
func TestStatusErrorPermanence(t *testing.T) {
	for _, tt := range []struct {
		code int
		want bool
	}{
		{http.StatusUnprocessableEntity, true},   // 422: file rejected
		{http.StatusRequestEntityTooLarge, true}, // 413: too big
		{http.StatusUnsupportedMediaType, true},  // 415: wrong format
		{http.StatusNotFound, true},              // 404: gone
		{http.StatusUnauthorized, false},         // 401: refresh the token
		{http.StatusRequestTimeout, false},       // 408: try again
		{http.StatusTooManyRequests, false},      // 429: explicitly try later
		{http.StatusInternalServerError, false},  // 5xx: their problem, not the file's
		{http.StatusServiceUnavailable, false},   //
		{http.StatusGatewayTimeout, false},       //
	} {
		e := &StatusError{StatusCode: tt.code}
		if got := e.Permanent(); got != tt.want {
			t.Errorf("StatusError{%d}.Permanent() = %v, want %v", tt.code, got, tt.want)
		}
	}
}

// TestStatusErrorDropsHTMLBody checks that a proxy's error page doesn't end up
// in the log. iNaturalist's own refusals are short text; a 413 comes from nginx
// as a seven-line HTML document that says nothing the status line doesn't.
func TestStatusErrorDropsHTMLBody(t *testing.T) {
	const nginx = `<html>
<head><title>413 Request Entity Too Large</title></head>
<body>
<center><h1>413 Request Entity Too Large</h1></center>
<hr><center>nginx</center>
</body>
</html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		w.Write([]byte(nginx))
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")
	err := client.CreateObservation(Observation{})
	if err == nil {
		t.Fatal("CreateObservation() against a refusing server returned no error")
	}
	if strings.Contains(err.Error(), "<html") || strings.Contains(err.Error(), "\n") {
		t.Errorf("Error carries the proxy's HTML page (tech.errorsIncludeBody): %q", err)
	}
	if !strings.Contains(err.Error(), "413") {
		t.Errorf("Error %q doesn't name the status", err)
	}
}

// TestStatusErrorCollapsesWhitespace keeps a genuine multi-line message on one
// log line.
func TestStatusErrorCollapsesWhitespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte("{\n  \"error\": \"File is too large\"\n}"))
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")
	err := client.CreateObservation(Observation{})
	if err == nil {
		t.Fatal("Expected an error")
	}
	if strings.Contains(err.Error(), "\n") {
		t.Errorf("Error spans multiple lines: %q", err)
	}
	if !strings.Contains(err.Error(), "File is too large") {
		t.Errorf("Error %q lost the explanation", err)
	}
}

// TestClientPacesRequests checks that requests are spaced out. iNaturalist asks
// for about one per second and warns that it may block IPs that persistently
// exceed that; a first sync of a media-heavy account is thousands of requests,
// and nothing else in birdsync slows them down.
func TestClientPacesRequests(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// A real second per request would make this test unbearable, so pace at a
	// scaled-down interval and check the spacing rather than the constant.
	const interval = 40 * time.Millisecond
	client := NewClient(server.URL, "", "")
	client.SetMinRequestInterval(interval)

	start := time.Now()
	for range 3 {
		if err := client.CreateObservation(Observation{}); err != nil {
			t.Fatalf("CreateObservation() error = %v", err)
		}
	}
	elapsed := time.Since(start)

	if requests != 3 {
		t.Fatalf("Server saw %d requests, want 3", requests)
	}
	// Three requests means two gaps; the first goes out immediately.
	if min := 2 * interval; elapsed < min {
		t.Errorf("3 requests took %v, want at least %v: they are not being paced (birdsync.requestRate)", elapsed, min)
	}
}

// TestDefaultMinRequestIntervalMatchesGuidance pins the constant to the rate
// the governing source asks for, so a future change to it has to be deliberate.
func TestDefaultMinRequestIntervalMatchesGuidance(t *testing.T) {
	if DefaultMinRequestInterval != time.Second {
		t.Errorf("DefaultMinRequestInterval = %v, want 1s: iNaturalist asks for about one request per second",
			DefaultMinRequestInterval)
	}
	if NewClient("http://example.invalid", "", "").minRequestInterval != DefaultMinRequestInterval {
		t.Error("NewClient does not pace by default; a caller that forgets to set it would run unthrottled")
	}
}

// TestClientEnforcesMaxRequests checks the client-side half of
// tech.dailyRequestBudget: once a Client has sent maxRequests calls, roundTrip
// refuses the next one with ErrRequestBudgetExceeded before hitting the
// server, and DefaultMaxRequests stays conservatively below iNaturalist's
// 10,000-per-day guideline.
func TestClientEnforcesMaxRequests(t *testing.T) {
	if DefaultMaxRequests != 9000 {
		t.Errorf("DefaultMaxRequests = %d, want 9000", DefaultMaxRequests)
	}
	if NewClient("http://example.invalid", "", "").maxRequests != DefaultMaxRequests {
		t.Error("NewClient does not set DefaultMaxRequests by default")
	}

	var serverHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverHits++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")
	client.SetMaxRequests(3)

	for i := range 3 {
		if err := client.CreateObservation(Observation{}); err != nil {
			t.Fatalf("request %d: CreateObservation() error = %v", i+1, err)
		}
	}
	err := client.CreateObservation(Observation{})
	if !errors.Is(err, ErrRequestBudgetExceeded) {
		t.Fatalf("4th request error = %v, want ErrRequestBudgetExceeded (tech.dailyRequestBudget)", err)
	}
	if serverHits != 3 {
		t.Errorf("Server received %d requests, want 3: budget check must stop before sending", serverHits)
	}
	if got := client.RequestCount(); got != 3 {
		t.Errorf("RequestCount() = %d, want 3", got)
	}
}

func TestUploadMedia_SoundSizeLimit(t *testing.T) {
	if MaxSoundBytes != 50<<20 {
		t.Fatalf("MaxSoundBytes = %d, want %d (50 MB)", MaxSoundBytes, 50<<20)
	}
	if NewClient("http://example.invalid", "", "").maxSoundBytes != MaxSoundBytes {
		t.Fatal("NewClient does not set MaxSoundBytes by default")
	}

	const limit int64 = 128
	dir := t.TempDir()
	overSound := filepath.Join(dir, "big.mp3")
	atLimitSound := filepath.Join(dir, "ok.mp3")
	overPhoto := filepath.Join(dir, "big.jpg")
	for path, size := range map[string]int64{
		overSound:    limit + 1,
		atLimitSound: limit,
		overPhoto:    limit + 64,
	} {
		if err := os.WriteFile(path, bytes.Repeat([]byte("x"), int(size)), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "test-token", "test-user-agent")
	client.maxSoundBytes = limit

	// Oversized sound rejected locally with zero HTTP requests.
	err := client.UploadMedia(overSound, false, "80001", uuid.New().String())
	var tooLarge *MediaTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("UploadMedia(overSound) error = %v, want *MediaTooLargeError", err)
	}
	if !tooLarge.Permanent() {
		t.Error("MediaTooLargeError.Permanent() = false, want true")
	}
	if !strings.Contains(err.Error(), "80001") || !strings.Contains(err.Error(), "129 bytes") {
		t.Errorf("error %q should name asset ID and byte size", err)
	}
	if len(paths) != 0 || client.RequestCount() != 0 {
		t.Errorf("oversized sound sent %d HTTP requests (RequestCount=%d), want 0", len(paths), client.RequestCount())
	}

	// Sound at exact limit uploads normally.
	if err := client.UploadMedia(atLimitSound, false, "80002", uuid.New().String()); err != nil {
		t.Fatalf("UploadMedia(atLimitSound) error = %v", err)
	}
	// Photo above sound limit uploads normally.
	if err := client.UploadMedia(overPhoto, true, "80003", uuid.New().String()); err != nil {
		t.Fatalf("UploadMedia(overPhoto) error = %v", err)
	}
	if len(paths) != 2 || paths[0] != "/observation_sounds" || paths[1] != "/observation_photos" {
		t.Errorf("uploaded paths = %v, want [/observation_sounds /observation_photos]", paths)
	}
}

func TestUnauthorizedSaysRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := newTestClient(server.URL, "expired-token", "test-user-agent")
	err := client.CreateObservation(Observation{})
	if err == nil {
		t.Fatal("CreateObservation() on 401 returned nil error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "401") {
		t.Errorf("401 error %q does not include status", msg)
	}
	if !strings.Contains(msg, "--login") && !strings.Contains(msg, "refresh") {
		t.Errorf("401 error %q should explain how to re-authenticate or refresh token", msg)
	}
}
