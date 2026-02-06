package notifica

import (
	"context"
	"fmt"
	"net/url"
)

// TemplateService handles template operations.
type TemplateService struct {
	client *Client
}

// Template represents a notification template.
type Template struct {
	ID                 string         `json:"id"`
	Channel            Channel        `json:"channel"`
	Slug               string         `json:"slug"`
	Name               *string        `json:"name,omitempty"`
	Language           *string        `json:"language,omitempty"`
	Content            string         `json:"content"`
	Variables          []string       `json:"variables,omitempty"`
	Variants           map[string]any `json:"variants,omitempty"`
	Metadata           map[string]any `json:"metadata,omitempty"`
	Status             TemplateStatus `json:"status"`
	ProviderTemplateID *string        `json:"provider_template_id,omitempty"`
	InsertedAt         Timestamp      `json:"inserted_at"`
	UpdatedAt          Timestamp      `json:"updated_at"`
}

// CreateTemplateParams are the parameters for creating a template.
type CreateTemplateParams struct {
	Channel  Channel        `json:"channel"`
	Slug     string         `json:"slug"`
	Name     string         `json:"name,omitempty"`
	Content  string         `json:"content"`
	Variables []string      `json:"variables,omitempty"`
	Variants map[string]any `json:"variants,omitempty"`
	Language string         `json:"language,omitempty"`
	Status   TemplateStatus `json:"status,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Create creates a new template.
func (s *TemplateService) Create(ctx context.Context, params *CreateTemplateParams) (*Template, error) {
	var resp struct {
		Data Template `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/templates", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListTemplatesParams are the optional filters for listing templates.
type ListTemplatesParams struct {
	Channel Channel        `json:"channel,omitempty"`
	Status  TemplateStatus `json:"status,omitempty"`
}

// List lists all templates.
func (s *TemplateService) List(ctx context.Context, params *ListTemplatesParams) ([]Template, error) {
	q := url.Values{}
	if params != nil {
		if params.Channel != "" {
			q.Set("channel", string(params.Channel))
		}
		if params.Status != "" {
			q.Set("status", string(params.Status))
		}
	}

	var resp struct {
		Data []Template `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/templates", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Get retrieves a template by ID.
func (s *TemplateService) Get(ctx context.Context, id string) (*Template, error) {
	var resp struct {
		Data Template `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/templates/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateTemplateParams are the parameters for updating a template.
type UpdateTemplateParams struct {
	Name     *string        `json:"name,omitempty"`
	Content  *string        `json:"content,omitempty"`
	Variables []string      `json:"variables,omitempty"`
	Variants map[string]any `json:"variants,omitempty"`
	Language *string        `json:"language,omitempty"`
	Status   TemplateStatus `json:"status,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Update updates a template.
func (s *TemplateService) Update(ctx context.Context, id string, params *UpdateTemplateParams) (*Template, error) {
	var resp struct {
		Data Template `json:"data"`
	}
	if err := s.client.put(ctx, fmt.Sprintf("/v1/templates/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a template.
func (s *TemplateService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/templates/%s", id))
}

// PreviewResult is the result of a template preview or validation.
type PreviewResult struct {
	Output     string           `json:"output,omitempty"`
	Variables  []string         `json:"variables,omitempty"`
	Valid      bool             `json:"valid"`
	Errors     []string         `json:"errors,omitempty"`
	Warnings   []string         `json:"warnings,omitempty"`
}

// PreviewParams are the parameters for previewing a template.
type PreviewParams struct {
	Variables map[string]any `json:"variables,omitempty"`
}

// Preview renders a saved template with sample data.
func (s *TemplateService) Preview(ctx context.Context, id string, params *PreviewParams) (*PreviewResult, error) {
	var resp PreviewResult
	if err := s.client.post(ctx, fmt.Sprintf("/v1/templates/%s/preview", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PreviewContentParams are the parameters for previewing unsaved template content.
type PreviewContentParams struct {
	Content   string         `json:"content"`
	Channel   Channel        `json:"channel"`
	Variables map[string]any `json:"variables,omitempty"`
	Variants  map[string]any `json:"variants,omitempty"`
}

// PreviewContent renders unsaved template content with sample data.
func (s *TemplateService) PreviewContent(ctx context.Context, params *PreviewContentParams) (*PreviewResult, error) {
	var resp PreviewResult
	if err := s.client.post(ctx, "/v1/templates/preview", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Validate validates a saved template.
func (s *TemplateService) Validate(ctx context.Context, id string) (*PreviewResult, error) {
	var resp PreviewResult
	if err := s.client.post(ctx, fmt.Sprintf("/v1/templates/%s/validate", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ValidateContentParams are the parameters for validating unsaved template content.
type ValidateContentParams struct {
	Content  string         `json:"content"`
	Channel  Channel        `json:"channel"`
	Variants map[string]any `json:"variants,omitempty"`
}

// ValidateContent validates unsaved template content.
func (s *TemplateService) ValidateContent(ctx context.Context, params *ValidateContentParams) (*PreviewResult, error) {
	var resp PreviewResult
	if err := s.client.post(ctx, "/v1/templates/validate", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
