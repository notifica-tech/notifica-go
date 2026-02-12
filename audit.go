package notifica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// AuditService handles audit log operations.
// Note: Audit logs require admin authentication (Bearer token from backoffice login).
// They are not accessible with regular API keys.
type AuditService struct {
	client *Client
}

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID           string                 `json:"id"`
	TenantID     string                 `json:"tenant_id"`
	ActorID      string                 `json:"actor_id,omitempty"`
	ActorType    string                 `json:"actor_type"` // "user", "system", or "api_key"
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   string                 `json:"resource_id"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	IPAddress    string                 `json:"ip_address,omitempty"`
	UserAgent    string                 `json:"user_agent,omitempty"`
	InsertedAt   Timestamp              `json:"inserted_at"`
}

// ListAuditLogsParams are the parameters for listing audit logs.
type ListAuditLogsParams struct {
	Action       string // Filter by action (e.g., "api_key.rotated")
	ResourceType string // Filter by resource type (e.g., "api_key")
	ActorType    string // Filter by actor type (e.g., "user", "system", "api_key")
	Limit        int    // Maximum number of results (default 50)
	Cursor       string // Pagination cursor
}

// AuditLogList is a paginated list of audit logs.
type AuditLogList struct {
	Data []AuditLog `json:"data"`
	Meta CursorMeta `json:"meta"`
}

// List returns a paginated list of audit logs.
// Requires admin authentication.
func (s *AuditService) List(ctx context.Context, params *ListAuditLogsParams) (*AuditLogList, error) {
	query := url.Values{}
	if params != nil {
		if params.Action != "" {
			query.Set("action", params.Action)
		}
		if params.ResourceType != "" {
			query.Set("resource_type", params.ResourceType)
		}
		if params.ActorType != "" {
			query.Set("actor_type", params.ActorType)
		}
		if params.Limit > 0 {
			query.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Cursor != "" {
			query.Set("cursor", params.Cursor)
		}
	}

	var resp AuditLogList
	if err := s.client.get(ctx, "/api/internal/audit-logs", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single audit log by ID.
// Requires admin authentication.
func (s *AuditService) Get(ctx context.Context, id string) (*AuditLog, error) {
	var resp struct {
		Data AuditLog `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/api/internal/audit-logs/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
