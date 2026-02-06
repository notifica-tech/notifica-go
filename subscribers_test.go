package notifica

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestSubscribersCreate(t *testing.T) {
	var gotBody map[string]any

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/subscribers" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":          "sub-123",
				"external_id": "user-abc",
				"email":       "user@example.com",
				"name":        "Maria",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	sub, err := client.Subscribers.Create(context.Background(), &CreateSubscriberParams{
		ExternalID: "user-abc",
		Email:      "user@example.com",
		Name:       "Maria",
		CustomProperties: map[string]any{"plan": "pro"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotBody["external_id"] != "user-abc" {
		t.Errorf("expected external_id 'user-abc', got %v", gotBody["external_id"])
	}
	if sub.ID != "sub-123" {
		t.Errorf("expected id 'sub-123', got %q", sub.ID)
	}
	if sub.ExternalID != "user-abc" {
		t.Errorf("expected external_id 'user-abc', got %q", sub.ExternalID)
	}
}

func TestSubscribersList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("search") != "maria" {
			t.Errorf("expected search 'maria', got %q", r.URL.Query().Get("search"))
		}
		if r.URL.Query().Get("limit") != "20" {
			t.Errorf("expected limit 20, got %q", r.URL.Query().Get("limit"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "s1", "external_id": "u1", "email": "maria@test.com", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
			"total": 1,
		})
	})

	page, err := client.Subscribers.List(context.Background(), &ListSubscribersParams{
		Search: "maria",
		Limit:  20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 {
		t.Errorf("expected 1 subscriber, got %d", len(page.Data))
	}
	if page.Total != 1 {
		t.Errorf("expected total 1, got %d", page.Total)
	}
}

func TestSubscribersGet(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/sub-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "sub-123",
				"external_id": "u1",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	sub, err := client.Subscribers.Get(context.Background(), "sub-123")
	if err != nil {
		t.Fatal(err)
	}
	if sub.ID != "sub-123" {
		t.Errorf("expected id 'sub-123', got %q", sub.ID)
	}
}

func TestSubscribersUpdate(t *testing.T) {
	var gotBody map[string]any

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "sub-123",
				"external_id": "u1",
				"name":        "Maria Santos",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	sub, err := client.Subscribers.Update(context.Background(), "sub-123", &UpdateSubscriberParams{
		Name: String("Maria Santos"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["name"] != "Maria Santos" {
		t.Errorf("expected name update, got %v", gotBody["name"])
	}
	if sub.Name == nil || *sub.Name != "Maria Santos" {
		t.Error("expected updated name")
	}
}

func TestSubscribersDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/subscribers/sub-123" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := client.Subscribers.Delete(context.Background(), "sub-123")
	if err != nil {
		t.Fatal(err)
	}
}

func TestSubscribersPreferences(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			respondJSON(w, 200, map[string]any{
				"data": []map[string]any{
					{"id": "p1", "category": "marketing", "channel": "email", "enabled": true},
				},
			})
		case "PUT":
			respondJSON(w, 200, map[string]any{
				"data": []map[string]any{
					{"id": "p1", "category": "marketing", "channel": "email", "enabled": false},
				},
			})
		}
	})

	// Get
	prefs, err := client.Subscribers.GetPreferences(context.Background(), "sub-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(prefs) != 1 || !prefs[0].Enabled {
		t.Error("expected 1 enabled preference")
	}

	// Set
	prefs, err = client.Subscribers.SetPreferences(context.Background(), "sub-1", &SetPreferencesParams{
		Preferences: []PreferenceInput{
			{Category: "marketing", Channel: "email", Enabled: false},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if prefs[0].Enabled {
		t.Error("expected disabled preference")
	}
}

func TestSubscribersBulkImport(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/import" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"imported": 2,
			"subscribers": []map[string]any{
				{"id": "s1", "external_id": "u1", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
				{"id": "s2", "external_id": "u2", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	result, err := client.Subscribers.BulkImport(context.Background(), &BulkImportParams{
		Subscribers: []CreateSubscriberParams{
			{ExternalID: "u1", Email: "a@b.com"},
			{ExternalID: "u2", Email: "c@d.com"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 2 {
		t.Errorf("expected 2 imported, got %d", result.Imported)
	}
}
