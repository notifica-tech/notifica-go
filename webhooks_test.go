package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestWebhooksCreate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":          "wh-1",
				"url":         "https://example.com/webhook",
				"events":      []string{"notification.sent"},
				"secret":      "whsec_raw_secret_value",
				"active":      true,
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	wh, err := client.Webhooks.Create(context.Background(), &CreateWebhookParams{
		URL:    "https://example.com/webhook",
		Events: []string{"notification.sent"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if wh.Secret != "whsec_raw_secret_value" {
		t.Errorf("expected secret on creation, got %q", wh.Secret)
	}
}

func TestWebhooksList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "wh-1", "url": "https://example.com/webhook", "events": []string{"notification.sent"}, "secret": "whsec_ab...", "active": true, "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	webhooks, err := client.Webhooks.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(webhooks) != 1 {
		t.Errorf("expected 1 webhook, got %d", len(webhooks))
	}
}

func TestWebhooksUpdate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "wh-1",
				"url":         "https://new.example.com/webhook",
				"events":      []string{"notification.sent"},
				"active":      true,
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	wh, err := client.Webhooks.Update(context.Background(), "wh-1", &UpdateWebhookParams{
		URL: String("https://new.example.com/webhook"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if wh.URL != "https://new.example.com/webhook" {
		t.Errorf("expected updated URL, got %q", wh.URL)
	}
}

func TestWebhooksDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	})

	err := client.Webhooks.Delete(context.Background(), "wh-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestWebhooksTest(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/webhooks/wh-1/test" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(200)
	})

	err := client.Webhooks.Test(context.Background(), "wh-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestWebhooksListDeliveries(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/webhooks/wh-1/deliveries" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "50" {
			t.Errorf("expected limit 50, got %q", r.URL.Query().Get("limit"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "d1", "event_type": "notification.sent", "attempts": 1, "response_status": 200, "created_at": "2025-01-01T00:00:00Z"},
			},
			"meta": map[string]any{
				"has_more":    false,
				"total_count": 1,
			},
		})
	})

	page, err := client.Webhooks.ListDeliveries(context.Background(), "wh-1", &ListDeliveriesParams{
		Limit: 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 {
		t.Errorf("expected 1 delivery, got %d", len(page.Data))
	}
	if page.Meta.HasMore {
		t.Error("expected has_more false")
	}
}
