package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestChannelsCreate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/channels" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":              "ch-1",
				"channel":         "email",
				"provider":        "ses",
				"has_credentials": true,
				"active":          true,
				"inserted_at":     "2025-01-01T00:00:00Z",
				"updated_at":      "2025-01-01T00:00:00Z",
			},
		})
	})

	ch, err := client.Channels.Create(context.Background(), &CreateChannelParams{
		Channel:     ChannelEmail,
		Provider:    "ses",
		Credentials: map[string]any{"access_key": "xxx"},
		Active:      Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if ch.Provider != "ses" {
		t.Errorf("expected provider 'ses', got %q", ch.Provider)
	}
	if !ch.HasCredentials {
		t.Error("expected has_credentials true")
	}
}

func TestChannelsList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "ch-1", "channel": "email", "provider": "ses", "active": true, "has_credentials": true, "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
				{"id": "ch-2", "channel": "sms", "provider": "twilio", "active": true, "has_credentials": true, "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	channels, err := client.Channels.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 2 {
		t.Errorf("expected 2 channels, got %d", len(channels))
	}
}

func TestChannelsGet(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/channels/email" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":              "ch-1",
				"channel":         "email",
				"provider":        "ses",
				"active":          true,
				"has_credentials": true,
				"inserted_at":     "2025-01-01T00:00:00Z",
				"updated_at":      "2025-01-01T00:00:00Z",
			},
		})
	})

	ch, err := client.Channels.Get(context.Background(), ChannelEmail)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Channel != ChannelEmail {
		t.Errorf("expected email channel, got %s", ch.Channel)
	}
}

func TestChannelsDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/channels/sms" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := client.Channels.Delete(context.Background(), ChannelSMS)
	if err != nil {
		t.Fatal(err)
	}
}

func TestChannelsTest(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/channels/email/test" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"message": "Test email sent successfully",
		})
	})

	result, err := client.Channels.Test(context.Background(), ChannelEmail)
	if err != nil {
		t.Fatal(err)
	}
	if result.Message != "Test email sent successfully" {
		t.Errorf("unexpected message: %q", result.Message)
	}
}
