package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// SubscriberService handles subscriber operations.
type SubscriberService struct {
	client *Client
}

// Subscriber represents a subscriber.
type Subscriber struct {
	ID               string         `json:"id"`
	ExternalID       string         `json:"external_id"`
	Email            *string        `json:"email,omitempty"`
	Phone            *string        `json:"phone,omitempty"`
	Name             *string        `json:"name,omitempty"`
	Locale           *string        `json:"locale,omitempty"`
	Timezone         *string        `json:"timezone,omitempty"`
	CustomProperties map[string]any `json:"custom_properties,omitempty"`
	Consent          *Consent       `json:"consent,omitempty"`
	InsertedAt       Timestamp      `json:"inserted_at"`
	UpdatedAt        Timestamp      `json:"updated_at"`
}

// Consent tracks LGPD consent information.
type Consent struct {
	GivenAt   *Timestamp `json:"given_at,omitempty"`
	Method    string     `json:"method,omitempty"`
	IP        string     `json:"ip,omitempty"`
	RevokedAt *Timestamp `json:"revoked_at,omitempty"`
}

// SubscriberPreference represents a notification preference.
type SubscriberPreference struct {
	ID        string     `json:"id"`
	Category  string     `json:"category"`
	Channel   string     `json:"channel"`
	Enabled   bool       `json:"enabled"`
	OptedOutAt *Timestamp `json:"opted_out_at,omitempty"`
}

// CreateSubscriberParams are the parameters for creating or upserting a subscriber.
type CreateSubscriberParams struct {
	ExternalID       string         `json:"external_id"`
	Email            string         `json:"email,omitempty"`
	Phone            string         `json:"phone,omitempty"`
	Name             string         `json:"name,omitempty"`
	Locale           string         `json:"locale,omitempty"`
	Timezone         string         `json:"timezone,omitempty"`
	CustomProperties map[string]any `json:"custom_properties,omitempty"`
}

// Create creates or upserts a subscriber by external_id.
func (s *SubscriberService) Create(ctx context.Context, params *CreateSubscriberParams) (*Subscriber, error) {
	var resp struct {
		Data Subscriber `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/subscribers", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListSubscribersParams are the optional filters for listing subscribers.
type ListSubscribersParams struct {
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Search string `json:"search,omitempty"`
}

// List lists subscribers with offset-based pagination.
func (s *SubscriberService) List(ctx context.Context, params *ListSubscribersParams) (*OffsetPage[Subscriber], error) {
	q := url.Values{}
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Offset > 0 {
			q.Set("offset", strconv.Itoa(params.Offset))
		}
		if params.Search != "" {
			q.Set("search", params.Search)
		}
	}

	var resp OffsetPage[Subscriber]
	if err := s.client.get(ctx, "/v1/subscribers", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a subscriber by ID.
func (s *SubscriberService) Get(ctx context.Context, id string) (*Subscriber, error) {
	var resp struct {
		Data Subscriber `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/subscribers/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateSubscriberParams are the parameters for updating a subscriber.
type UpdateSubscriberParams struct {
	Email            *string        `json:"email,omitempty"`
	Phone            *string        `json:"phone,omitempty"`
	Name             *string        `json:"name,omitempty"`
	Locale           *string        `json:"locale,omitempty"`
	Timezone         *string        `json:"timezone,omitempty"`
	CustomProperties map[string]any `json:"custom_properties,omitempty"`
}

// Update updates a subscriber.
func (s *SubscriberService) Update(ctx context.Context, id string, params *UpdateSubscriberParams) (*Subscriber, error) {
	var resp struct {
		Data Subscriber `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/subscribers/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete soft-deletes a subscriber (LGPD-compliant PII nullification).
func (s *SubscriberService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/subscribers/%s", id))
}

// GetPreferences retrieves notification preferences for a subscriber.
func (s *SubscriberService) GetPreferences(ctx context.Context, subscriberID string) ([]SubscriberPreference, error) {
	var resp struct {
		Data []SubscriberPreference `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/subscribers/%s/preferences", subscriberID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// SetPreferencesParams are the parameters for setting subscriber preferences.
type SetPreferencesParams struct {
	Preferences []PreferenceInput `json:"preferences"`
}

// PreferenceInput is a single preference entry.
type PreferenceInput struct {
	Category string `json:"category"`
	Channel  string `json:"channel"`
	Enabled  bool   `json:"enabled"`
}

// SetPreferences sets notification preferences for a subscriber.
func (s *SubscriberService) SetPreferences(ctx context.Context, subscriberID string, params *SetPreferencesParams) ([]SubscriberPreference, error) {
	var resp struct {
		Data []SubscriberPreference `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/subscribers/%s/preferences", subscriberID), params, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// BulkImportParams are the parameters for bulk importing subscribers.
type BulkImportParams struct {
	Subscribers []CreateSubscriberParams `json:"subscribers"`
}

// BulkImportResult is the result of a bulk import.
type BulkImportResult struct {
	Imported    int          `json:"imported"`
	Subscribers []Subscriber `json:"subscribers"`
}

// BulkImport imports multiple subscribers in a single transaction.
func (s *SubscriberService) BulkImport(ctx context.Context, params *BulkImportParams) (*BulkImportResult, error) {
	var resp BulkImportResult
	if err := s.client.post(ctx, "/v1/subscribers/import", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
