package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// InAppService handles in-app notification operations.
type InAppService struct {
	client *Client
}

// InAppNotification represents an in-app notification for a subscriber.
type InAppNotification struct {
	ID        string         `json:"id"`
	Title     string         `json:"title,omitempty"`
	Body      string         `json:"body,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	ReadAt    *Timestamp     `json:"read_at,omitempty"`
	CreatedAt Timestamp      `json:"created_at"`
}

// UnreadCount represents the unread notification count.
type UnreadCount struct {
	Count int `json:"count"`
}

// ListInAppParams are the optional filters for listing in-app notifications.
type ListInAppParams struct {
	Limit      int  `json:"limit,omitempty"`
	Offset     int  `json:"offset,omitempty"`
	UnreadOnly bool `json:"unread_only,omitempty"`
}

// List lists in-app notifications for a subscriber.
func (s *InAppService) List(ctx context.Context, subscriberID string, params *ListInAppParams) ([]InAppNotification, error) {
	q := url.Values{}
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Offset > 0 {
			q.Set("offset", strconv.Itoa(params.Offset))
		}
		if params.UnreadOnly {
			q.Set("unread_only", "true")
		}
	}

	var resp struct {
		Data []InAppNotification `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/subscribers/%s/notifications", subscriberID), q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// MarkRead marks a single in-app notification as read.
func (s *InAppService) MarkRead(ctx context.Context, subscriberID, notificationID string) error {
	return s.client.post(ctx, fmt.Sprintf("/v1/subscribers/%s/notifications/%s/read", subscriberID, notificationID), nil, nil)
}

// MarkAllRead marks all in-app notifications as read for a subscriber.
func (s *InAppService) MarkAllRead(ctx context.Context, subscriberID string) error {
	return s.client.post(ctx, fmt.Sprintf("/v1/subscribers/%s/notifications/read-all", subscriberID), nil, nil)
}

// GetUnreadCount returns the unread notification count for a subscriber.
func (s *InAppService) GetUnreadCount(ctx context.Context, subscriberID string) (int, error) {
	var resp struct {
		Data UnreadCount `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/subscribers/%s/notifications/unread-count", subscriberID), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Data.Count, nil
}
