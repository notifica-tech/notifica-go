package notifica

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestWorkflowsCreate(t *testing.T) {
	var gotBody map[string]any

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":          "wf-1",
				"slug":        "onboarding",
				"name":        "Onboarding",
				"steps":       []map[string]any{{"type": "send"}},
				"version":     1,
				"active":      true,
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	wf, err := client.Workflows.Create(context.Background(), &CreateWorkflowParams{
		Slug: "onboarding",
		Name: "Onboarding",
		Steps: []map[string]any{
			{"type": "send", "channel": "email"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if wf.Slug != "onboarding" {
		t.Errorf("expected slug 'onboarding', got %q", wf.Slug)
	}
	if wf.Version != 1 {
		t.Errorf("expected version 1, got %d", wf.Version)
	}
}

func TestWorkflowsTrigger(t *testing.T) {
	var gotIdempotencyKey string

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		if r.URL.Path != "/v1/workflows/onboarding/trigger" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 202, map[string]any{
			"data": map[string]any{
				"id":          "run-1",
				"workflow_id": "wf-1",
				"status":      "running",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	run, err := client.Workflows.Trigger(context.Background(), "onboarding", &TriggerWorkflowParams{
		Recipient:      "user-123",
		Data:           map[string]any{"name": "Maria"},
		IdempotencyKey: "trigger-abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotIdempotencyKey != "trigger-abc" {
		t.Errorf("expected idempotency key 'trigger-abc', got %q", gotIdempotencyKey)
	}
	if run.Status != "running" {
		t.Errorf("expected status 'running', got %q", run.Status)
	}
}

func TestWorkflowsListRuns(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/workflow-runs" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("status") != "completed" {
			t.Errorf("expected status 'completed', got %q", r.URL.Query().Get("status"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "run-1", "workflow_id": "wf-1", "status": "completed", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	runs, err := client.Workflows.ListRuns(context.Background(), &ListRunsParams{
		Status: "completed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Errorf("expected 1 run, got %d", len(runs))
	}
}

func TestWorkflowsCancelRun(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/workflow-runs/run-1/cancel" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "run-1",
				"workflow_id": "wf-1",
				"status":      "cancelled",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	run, err := client.Workflows.CancelRun(context.Background(), "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "cancelled" {
		t.Errorf("expected status 'cancelled', got %q", run.Status)
	}
}

func TestWorkflowsDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/workflows/wf-1" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := client.Workflows.Delete(context.Background(), "wf-1")
	if err != nil {
		t.Fatal(err)
	}
}
