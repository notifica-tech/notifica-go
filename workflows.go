package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// WorkflowService handles workflow operations.
type WorkflowService struct {
	client *Client
}

// Workflow represents a notification workflow.
type Workflow struct {
	ID         string         `json:"id"`
	Slug       string         `json:"slug"`
	Name       string         `json:"name"`
	Steps      []map[string]any `json:"steps"`
	Version    int            `json:"version"`
	Active     bool           `json:"active"`
	InsertedAt Timestamp      `json:"inserted_at"`
	UpdatedAt  Timestamp      `json:"updated_at"`
}

// WorkflowRun represents a single execution of a workflow.
type WorkflowRun struct {
	ID          string           `json:"id"`
	WorkflowID  string           `json:"workflow_id"`
	Status      string           `json:"status"`
	StepResults []map[string]any `json:"step_results,omitempty"`
	InsertedAt  Timestamp        `json:"inserted_at"`
	UpdatedAt   Timestamp        `json:"updated_at"`
}

// CreateWorkflowParams are the parameters for creating a workflow.
type CreateWorkflowParams struct {
	Slug   string           `json:"slug"`
	Name   string           `json:"name"`
	Steps  []map[string]any `json:"steps"`
	Active *bool            `json:"active,omitempty"`
}

// Create creates a new workflow.
func (s *WorkflowService) Create(ctx context.Context, params *CreateWorkflowParams) (*Workflow, error) {
	var resp struct {
		Data Workflow `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/workflows", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all workflows.
func (s *WorkflowService) List(ctx context.Context) ([]Workflow, error) {
	var resp struct {
		Data []Workflow `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/workflows", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Get retrieves a workflow by ID.
func (s *WorkflowService) Get(ctx context.Context, id string) (*Workflow, error) {
	var resp struct {
		Data Workflow `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/workflows/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateWorkflowParams are the parameters for updating a workflow.
type UpdateWorkflowParams struct {
	Name   *string          `json:"name,omitempty"`
	Steps  []map[string]any `json:"steps,omitempty"`
	Active *bool            `json:"active,omitempty"`
}

// Update updates a workflow. Bumps the version.
func (s *WorkflowService) Update(ctx context.Context, id string, params *UpdateWorkflowParams) (*Workflow, error) {
	var resp struct {
		Data Workflow `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/workflows/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete soft-deletes a workflow.
func (s *WorkflowService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/workflows/%s", id))
}

// TriggerWorkflowParams are the parameters for triggering a workflow.
type TriggerWorkflowParams struct {
	Recipient      string         `json:"recipient"`
	Data           map[string]any `json:"data,omitempty"`
	IdempotencyKey string         `json:"-"`
}

// Trigger triggers a workflow run by slug.
func (s *WorkflowService) Trigger(ctx context.Context, slug string, params *TriggerWorkflowParams) (*WorkflowRun, error) {
	var headers map[string]string
	if params.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": params.IdempotencyKey}
	}

	var resp struct {
		Data WorkflowRun `json:"data"`
	}
	if err := s.client.postWithHeaders(ctx, fmt.Sprintf("/v1/workflows/%s/trigger", slug), params, headers, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListRunsParams are the optional filters for listing workflow runs.
type ListRunsParams struct {
	Status     string `json:"status,omitempty"`
	WorkflowID string `json:"workflow_id,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

// ListRuns lists workflow runs.
func (s *WorkflowService) ListRuns(ctx context.Context, params *ListRunsParams) ([]WorkflowRun, error) {
	q := url.Values{}
	if params != nil {
		if params.Status != "" {
			q.Set("status", params.Status)
		}
		if params.WorkflowID != "" {
			q.Set("workflow_id", params.WorkflowID)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
	}

	var resp struct {
		Data []WorkflowRun `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/workflow-runs", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetRun retrieves a workflow run by ID with step results.
func (s *WorkflowService) GetRun(ctx context.Context, id string) (*WorkflowRun, error) {
	var resp struct {
		Data WorkflowRun `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/workflow-runs/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CancelRun cancels a running workflow. Returns an error if the run is not in a running state.
func (s *WorkflowService) CancelRun(ctx context.Context, id string) (*WorkflowRun, error) {
	var resp struct {
		Data WorkflowRun `json:"data"`
	}
	if err := s.client.post(ctx, fmt.Sprintf("/v1/workflow-runs/%s/cancel", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
