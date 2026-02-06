package notifica

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// testServer creates a test HTTP server and a client pointing to it.
func testServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client := NewClient("nk_test_key123", WithBaseURL(srv.URL))
	return client, srv
}

// respondJSON writes a JSON response.
func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func TestNewClient(t *testing.T) {
	c := NewClient("nk_live_abc")
	if c.apiKey != "nk_live_abc" {
		t.Errorf("expected apiKey 'nk_live_abc', got %q", c.apiKey)
	}
	if c.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL %q, got %q", defaultBaseURL, c.baseURL)
	}
	if c.Notifications == nil {
		t.Error("Notifications service not initialized")
	}
	if c.Subscribers == nil {
		t.Error("Subscribers service not initialized")
	}
}

func TestNewClientOptions(t *testing.T) {
	hc := &http.Client{}
	c := NewClient("key", WithBaseURL("https://custom.api"), WithHTTPClient(hc))
	if c.baseURL != "https://custom.api" {
		t.Errorf("expected custom base URL, got %q", c.baseURL)
	}
	if c.httpClient != hc {
		t.Error("expected custom HTTP client")
	}
}

func TestAuthorizationHeader(t *testing.T) {
	var gotAuth string
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		respondJSON(w, 200, map[string]any{"data": map[string]any{}})
	})

	client.get(context.Background(), "/test", nil, &map[string]any{})
	if gotAuth != "Bearer nk_test_key123" {
		t.Errorf("expected 'Bearer nk_test_key123', got %q", gotAuth)
	}
}

func TestUserAgentHeader(t *testing.T) {
	var gotUA string
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		respondJSON(w, 200, map[string]any{"data": map[string]any{}})
	})

	client.get(context.Background(), "/test", nil, &map[string]any{})
	if gotUA != userAgent {
		t.Errorf("expected user agent %q, got %q", userAgent, gotUA)
	}
}
