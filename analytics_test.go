package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestAnalyticsOverview(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/analytics/overview" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("period") != "7d" {
			t.Errorf("expected period '7d', got %q", r.URL.Query().Get("period"))
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"sent":      100,
				"delivered": 95,
				"failed":    5,
			},
		})
	})

	overview, err := client.Analytics.Overview(context.Background(), "7d")
	if err != nil {
		t.Fatal(err)
	}
	if overview.Sent != 100 {
		t.Errorf("expected 100 sent, got %d", overview.Sent)
	}
	if overview.Delivered != 95 {
		t.Errorf("expected 95 delivered, got %d", overview.Delivered)
	}
	if overview.Failed != 5 {
		t.Errorf("expected 5 failed, got %d", overview.Failed)
	}
}

func TestAnalyticsByChannel(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"channel": "email", "sent": 50, "delivered": 48, "failed": 2},
				{"channel": "sms", "sent": 30, "delivered": 28, "failed": 2},
			},
		})
	})

	stats, err := client.Analytics.ByChannel(context.Background(), "30d")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Errorf("expected 2 channel stats, got %d", len(stats))
	}
	if stats[0].Channel != "email" {
		t.Errorf("expected 'email', got %q", stats[0].Channel)
	}
}

func TestAnalyticsTimeseries(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("granularity") != "day" {
			t.Errorf("expected granularity 'day', got %q", r.URL.Query().Get("granularity"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"timestamp": "2025-01-01", "sent": 10, "delivered": 9, "failed": 1},
				{"timestamp": "2025-01-02", "sent": 15, "delivered": 14, "failed": 1},
			},
		})
	})

	points, err := client.Analytics.Timeseries(context.Background(), &TimeseriesParams{
		Period:      "7d",
		Granularity: "day",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 2 {
		t.Errorf("expected 2 points, got %d", len(points))
	}
}

func TestAnalyticsTopTemplates(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("expected limit 5, got %q", r.URL.Query().Get("limit"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"template_id": "t1", "name": "Welcome", "slug": "welcome", "channel": "email", "count": 500},
			},
		})
	})

	templates, err := client.Analytics.TopTemplates(context.Background(), &TopTemplatesParams{
		Period: "30d",
		Limit:  5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 1 {
		t.Errorf("expected 1 template, got %d", len(templates))
	}
	if templates[0].Count != 500 {
		t.Errorf("expected count 500, got %d", templates[0].Count)
	}
}
