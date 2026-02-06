package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestInAppList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/sub-1/notifications" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("unread_only") != "true" {
			t.Errorf("expected unread_only=true, got %q", r.URL.Query().Get("unread_only"))
		}
		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("expected limit=10, got %q", r.URL.Query().Get("limit"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "in-1", "title": "New feature", "body": "Check it out", "created_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	notifications, err := client.InApp.List(context.Background(), "sub-1", &ListInAppParams{
		UnreadOnly: true,
		Limit:      10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(notifications) != 1 {
		t.Errorf("expected 1 notification, got %d", len(notifications))
	}
	if notifications[0].Title != "New feature" {
		t.Errorf("expected title 'New feature', got %q", notifications[0].Title)
	}
}

func TestInAppMarkRead(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/subscribers/sub-1/notifications/in-1/read" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(200)
	})

	err := client.InApp.MarkRead(context.Background(), "sub-1", "in-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestInAppMarkAllRead(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/sub-1/notifications/read-all" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(200)
	})

	err := client.InApp.MarkAllRead(context.Background(), "sub-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestInAppGetUnreadCount(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/sub-1/notifications/unread-count" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"count": 5,
			},
		})
	})

	count, err := client.InApp.GetUnreadCount(context.Background(), "sub-1")
	if err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Errorf("expected count 5, got %d", count)
	}
}
