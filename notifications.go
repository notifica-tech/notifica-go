package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// NotificationService handles notification operations.
type NotificationService struct {
	client *Client
}

// Notification represents a notification object.
type Notification struct {
	ID             string             `json:"id"`
	Channel        Channel            `json:"channel"`
	TemplateID     *string            `json:"template_id,omitempty"`
	Recipient      string             `json:"recipient"`
	Payload        map[string]any     `json:"payload,omitempty"`
	Status         NotificationStatus `json:"status"`
	Metadata       map[string]any     `json:"metadata,omitempty"`
	IdempotencyKey *string            `json:"idempotency_key,omitempty"`
	AcceptedAt     *Timestamp         `json:"accepted_at,omitempty"`
	SentAt         *Timestamp         `json:"sent_at,omitempty"`
	DeliveredAt    *Timestamp         `json:"delivered_at,omitempty"`
	InsertedAt     Timestamp          `json:"inserted_at"`
	UpdatedAt      Timestamp          `json:"updated_at"`
	Attempts       []MessageAttempt   `json:"attempts,omitempty"`
}

// MessageAttempt represents a delivery attempt for a notification.
type MessageAttempt struct {
	ID               string  `json:"id"`
	Channel          string  `json:"channel"`
	Provider         string  `json:"provider"`
	Status           string  `json:"status"`
	ProviderResponse any     `json:"provider_response,omitempty"`
	AttemptNumber    int     `json:"attempt_number"`
	Error            *string `json:"error,omitempty"`
	StartedAt        *Timestamp `json:"started_at,omitempty"`
	CompletedAt      *Timestamp `json:"completed_at,omitempty"`
}

// SendNotificationParams are the parameters for sending a notification.
type SendNotificationParams struct {
	Channel        Channel        `json:"channel"`
	Recipient      string         `json:"recipient"`
	TemplateID     string         `json:"template_id,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	IdempotencyKey string         `json:"-"`
}

// Send sends a notification. Returns the notification with a 202 Accepted status.
func (s *NotificationService) Send(ctx context.Context, params *SendNotificationParams) (*Notification, error) {
	var headers map[string]string
	if params.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": params.IdempotencyKey}
	}

	var resp struct {
		Data Notification `json:"data"`
	}
	if err := s.client.postWithHeaders(ctx, "/v1/notifications", params, headers, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListNotificationsParams are the optional filters for listing notifications.
type ListNotificationsParams struct {
	Limit   int                `json:"limit,omitempty"`
	Cursor  string             `json:"cursor,omitempty"`
	Status  NotificationStatus `json:"status,omitempty"`
	Channel Channel            `json:"channel,omitempty"`
}

// List lists notifications with cursor-based pagination.
func (s *NotificationService) List(ctx context.Context, params *ListNotificationsParams) (*CursorPage[Notification], error) {
	q := url.Values{}
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.Status != "" {
			q.Set("status", string(params.Status))
		}
		if params.Channel != "" {
			q.Set("channel", string(params.Channel))
		}
	}

	var resp CursorPage[Notification]
	if err := s.client.get(ctx, "/v1/notifications", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a notification by ID, including its delivery attempts.
func (s *NotificationService) Get(ctx context.Context, id string) (*Notification, error) {
	var resp struct {
		Data Notification `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/notifications/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListAttempts lists the delivery attempts for a notification.
func (s *NotificationService) ListAttempts(ctx context.Context, notificationID string) ([]MessageAttempt, error) {
	var resp struct {
		Data []MessageAttempt `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/notifications/%s/attempts", notificationID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
