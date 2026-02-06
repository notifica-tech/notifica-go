package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// WebhookService handles outbound webhook operations.
type WebhookService struct {
	client *Client
}

// Webhook represents an outbound webhook.
type Webhook struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	Events     []string  `json:"events"`
	Secret     string    `json:"secret,omitempty"`
	Active     bool      `json:"active"`
	InsertedAt Timestamp `json:"inserted_at"`
	UpdatedAt  Timestamp `json:"updated_at"`
}

// WebhookDelivery represents a webhook delivery attempt.
type WebhookDelivery struct {
	ID             string     `json:"id"`
	EventType      string     `json:"event_type"`
	Attempts       int        `json:"attempts"`
	ResponseStatus *int       `json:"response_status,omitempty"`
	DeliveredAt    *Timestamp `json:"delivered_at,omitempty"`
	FailedAt       *Timestamp `json:"failed_at,omitempty"`
	NextRetryAt    *Timestamp `json:"next_retry_at,omitempty"`
	CreatedAt      Timestamp  `json:"created_at"`
}

// CreateWebhookParams are the parameters for creating a webhook.
type CreateWebhookParams struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Active *bool    `json:"active,omitempty"`
}

// Create creates a webhook. The signing secret is only returned on creation.
func (s *WebhookService) Create(ctx context.Context, params *CreateWebhookParams) (*Webhook, error) {
	var resp struct {
		Data Webhook `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/webhooks", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all webhooks.
func (s *WebhookService) List(ctx context.Context) ([]Webhook, error) {
	var resp struct {
		Data []Webhook `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/webhooks", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Get retrieves a webhook by ID. The secret will be masked.
func (s *WebhookService) Get(ctx context.Context, id string) (*Webhook, error) {
	var resp struct {
		Data Webhook `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/webhooks/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateWebhookParams are the parameters for updating a webhook.
type UpdateWebhookParams struct {
	URL    *string  `json:"url,omitempty"`
	Events []string `json:"events,omitempty"`
	Active *bool    `json:"active,omitempty"`
}

// Update updates a webhook.
func (s *WebhookService) Update(ctx context.Context, id string, params *UpdateWebhookParams) (*Webhook, error) {
	var resp struct {
		Data Webhook `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/webhooks/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a webhook.
func (s *WebhookService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/webhooks/%s", id))
}

// Test sends a test event to a webhook.
func (s *WebhookService) Test(ctx context.Context, id string) error {
	return s.client.post(ctx, fmt.Sprintf("/v1/webhooks/%s/test", id), nil, nil)
}

// ListDeliveriesParams are the optional filters for listing webhook deliveries.
type ListDeliveriesParams struct {
	Limit int `json:"limit,omitempty"`
}

// ListDeliveries lists delivery attempts for a webhook.
func (s *WebhookService) ListDeliveries(ctx context.Context, webhookID string, params *ListDeliveriesParams) (*CursorPage[WebhookDelivery], error) {
	q := url.Values{}
	if params != nil && params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}

	var resp CursorPage[WebhookDelivery]
	if err := s.client.get(ctx, fmt.Sprintf("/v1/webhooks/%s/deliveries", webhookID), q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
