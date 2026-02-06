package notifica

import (
	"context"
	"fmt"
)

// APIKeyService handles API key operations.
type APIKeyService struct {
	client *Client
}

// APIKey represents an API key.
type APIKey struct {
	ID          string     `json:"id"`
	KeyPrefix   string     `json:"key_prefix"`
	KeyType     string     `json:"key_type"` // "secret" or "public"
	Environment string     `json:"environment"` // "production" or "sandbox"
	Label       string     `json:"label"`
	Key         string     `json:"key,omitempty"` // Only returned on creation
	LastUsedAt  *Timestamp `json:"last_used_at,omitempty"`
	RevokedAt   *Timestamp `json:"revoked_at,omitempty"`
	CreatedAt   Timestamp  `json:"created_at"`
}

// CreateAPIKeyParams are the parameters for creating an API key.
type CreateAPIKeyParams struct {
	KeyType     string `json:"key_type"`     // "secret" or "public"
	Label       string `json:"label"`
	Environment string `json:"environment"` // "sandbox" or "production"
}

// Create creates a new API key. The raw key is only returned on creation.
func (s *APIKeyService) Create(ctx context.Context, params *CreateAPIKeyParams) (*APIKey, error) {
	var resp struct {
		Data APIKey `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/api-keys", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all non-revoked API keys.
func (s *APIKeyService) List(ctx context.Context) ([]APIKey, error) {
	var resp struct {
		Data []APIKey `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/api-keys", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Revoke revokes an API key.
func (s *APIKeyService) Revoke(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/api-keys/%s", id))
}
