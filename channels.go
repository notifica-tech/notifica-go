package notifica

import (
	"context"
	"fmt"
)

// ChannelService handles channel configuration operations.
type ChannelService struct {
	client *Client
}

// ChannelConfiguration represents a configured delivery channel.
type ChannelConfiguration struct {
	ID             string         `json:"id"`
	Channel        Channel        `json:"channel"`
	Provider       string         `json:"provider"`
	Settings       map[string]any `json:"settings,omitempty"`
	HasCredentials bool           `json:"has_credentials"`
	VerifiedAt     *Timestamp     `json:"verified_at,omitempty"`
	Active         bool           `json:"active"`
	InsertedAt     Timestamp      `json:"inserted_at"`
	UpdatedAt      Timestamp      `json:"updated_at"`
}

// CreateChannelParams are the parameters for creating a channel configuration.
type CreateChannelParams struct {
	Channel     Channel        `json:"channel"`
	Provider    string         `json:"provider"`
	Credentials map[string]any `json:"credentials,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
	Active      *bool          `json:"active,omitempty"`
}

// Create creates a channel configuration.
func (s *ChannelService) Create(ctx context.Context, params *CreateChannelParams) (*ChannelConfiguration, error) {
	var resp struct {
		Data ChannelConfiguration `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/channels", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all channel configurations.
func (s *ChannelService) List(ctx context.Context) ([]ChannelConfiguration, error) {
	var resp struct {
		Data []ChannelConfiguration `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/channels", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Get retrieves a specific channel configuration.
func (s *ChannelService) Get(ctx context.Context, channel Channel) (*ChannelConfiguration, error) {
	var resp struct {
		Data ChannelConfiguration `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/channels/%s", channel), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateChannelParams are the parameters for updating a channel configuration.
type UpdateChannelParams struct {
	Provider    *string        `json:"provider,omitempty"`
	Credentials map[string]any `json:"credentials,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
	Active      *bool          `json:"active,omitempty"`
}

// Update updates a channel configuration.
func (s *ChannelService) Update(ctx context.Context, channel Channel, params *UpdateChannelParams) (*ChannelConfiguration, error) {
	var resp struct {
		Data ChannelConfiguration `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/channels/%s", channel), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a channel configuration.
func (s *ChannelService) Delete(ctx context.Context, channel Channel) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/channels/%s", channel))
}

// TestResult is the result of a channel test.
type TestResult struct {
	Message string `json:"message"`
}

// Test sends a test notification through a channel.
func (s *ChannelService) Test(ctx context.Context, channel Channel) (*TestResult, error) {
	var resp TestResult
	if err := s.client.post(ctx, fmt.Sprintf("/v1/channels/%s/test", channel), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
