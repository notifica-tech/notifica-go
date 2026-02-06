package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestAPIKeysCreate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/api-keys" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":          "key-1",
				"key_prefix":  "nk_live_",
				"key_type":    "secret",
				"environment": "production",
				"label":       "My API Key",
				"key":         "nk_live_abc123def456",
				"created_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	key, err := client.APIKeys.Create(context.Background(), &CreateAPIKeyParams{
		KeyType:     "secret",
		Label:       "My API Key",
		Environment: "production",
	})
	if err != nil {
		t.Fatal(err)
	}
	if key.Key != "nk_live_abc123def456" {
		t.Errorf("expected raw key on creation, got %q", key.Key)
	}
	if key.Label != "My API Key" {
		t.Errorf("expected label 'My API Key', got %q", key.Label)
	}
}

func TestAPIKeysList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "key-1", "key_prefix": "nk_live_", "key_type": "secret", "environment": "production", "label": "Key 1", "created_at": "2025-01-01T00:00:00Z"},
				{"id": "key-2", "key_prefix": "pk_live_", "key_type": "public", "environment": "production", "label": "Key 2", "created_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	keys, err := client.APIKeys.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
}

func TestAPIKeysRevoke(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/api-keys/key-1" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := client.APIKeys.Revoke(context.Background(), "key-1")
	if err != nil {
		t.Fatal(err)
	}
}
