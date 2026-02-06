package notifica

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestNotificationsSend(t *testing.T) {
	var gotMethod, gotPath, gotIdempotencyKey string
	var gotBody map[string]any

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		json.NewDecoder(r.Body).Decode(&gotBody)
		respondJSON(w, 202, map[string]any{
			"data": map[string]any{
				"id":          "notif-123",
				"channel":     "email",
				"recipient":   "user@example.com",
				"status":      "accepted",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	n, err := client.Notifications.Send(context.Background(), &SendNotificationParams{
		Channel:        ChannelEmail,
		Recipient:      "user@example.com",
		TemplateID:     "welcome",
		Payload:        map[string]any{"name": "Maria"},
		IdempotencyKey: "req-abc",
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotMethod != "POST" {
		t.Errorf("expected POST, got %s", gotMethod)
	}
	if gotPath != "/v1/notifications" {
		t.Errorf("expected /v1/notifications, got %s", gotPath)
	}
	if gotIdempotencyKey != "req-abc" {
		t.Errorf("expected idempotency key 'req-abc', got %q", gotIdempotencyKey)
	}
	if gotBody["channel"] != "email" {
		t.Errorf("expected channel 'email', got %v", gotBody["channel"])
	}
	if gotBody["recipient"] != "user@example.com" {
		t.Errorf("expected recipient, got %v", gotBody["recipient"])
	}

	if n.ID != "notif-123" {
		t.Errorf("expected id 'notif-123', got %q", n.ID)
	}
	if n.Status != StatusAccepted {
		t.Errorf("expected status 'accepted', got %q", n.Status)
	}
}

func TestNotificationsList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Query().Get("status") != "delivered" {
			t.Errorf("expected status query 'delivered', got %q", r.URL.Query().Get("status"))
		}
		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("expected limit 10, got %q", r.URL.Query().Get("limit"))
		}

		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "n1", "channel": "email", "status": "delivered", "recipient": "a@b.com", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
				{"id": "n2", "channel": "sms", "status": "delivered", "recipient": "+55119", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
			"meta": map[string]any{
				"cursor":   "abc123",
				"has_more": true,
			},
		})
	})

	page, err := client.Notifications.List(context.Background(), &ListNotificationsParams{
		Status: StatusDelivered,
		Limit:  10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 2 {
		t.Errorf("expected 2 notifications, got %d", len(page.Data))
	}
	if !page.Meta.HasMore {
		t.Error("expected has_more to be true")
	}
	if page.Meta.Cursor == nil || *page.Meta.Cursor != "abc123" {
		t.Error("expected cursor 'abc123'")
	}
}

func TestNotificationsGet(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/notifications/notif-456" {
			t.Errorf("expected path /v1/notifications/notif-456, got %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "notif-456",
				"channel":     "sms",
				"recipient":   "+5511999",
				"status":      "sent",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
				"attempts": []map[string]any{
					{"id": "att-1", "channel": "sms", "provider": "twilio", "status": "success", "attempt_number": 1},
				},
			},
		})
	})

	n, err := client.Notifications.Get(context.Background(), "notif-456")
	if err != nil {
		t.Fatal(err)
	}
	if n.Channel != ChannelSMS {
		t.Errorf("expected sms channel, got %s", n.Channel)
	}
	if len(n.Attempts) != 1 {
		t.Errorf("expected 1 attempt, got %d", len(n.Attempts))
	}
}

func TestNotificationsListAttempts(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/notifications/notif-789/attempts" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "att-1", "channel": "email", "provider": "ses", "status": "success", "attempt_number": 1},
				{"id": "att-2", "channel": "email", "provider": "ses", "status": "failed", "attempt_number": 2, "error": "timeout"},
			},
		})
	})

	attempts, err := client.Notifications.ListAttempts(context.Background(), "notif-789")
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Errorf("expected 2 attempts, got %d", len(attempts))
	}
	if attempts[1].Error == nil || *attempts[1].Error != "timeout" {
		t.Error("expected error 'timeout' on second attempt")
	}
}
