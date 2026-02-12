// Package notifica provides a Go client for the Notifica API.
//
// Usage:
//
//	client := notifica.NewClient("nk_live_...")
//
//	// Send a notification
//	n, err := client.Notifications.Send(ctx, &notifica.SendNotificationParams{
//	    Channel:   notifica.ChannelEmail,
//	    Recipient: "user@example.com",
//	    Payload:   map[string]any{"name": "John"},
//	})
package notifica

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultBaseURL = "https://api.notifica.com.br"
	defaultTimeout = 30 * time.Second
	userAgent      = "notifica-go/0.1.0"
)

// Client is the Notifica API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	Notifications *NotificationService
	Subscribers   *SubscriberService
	Templates     *TemplateService
	Channels      *ChannelService
	Workflows     *WorkflowService
	Webhooks      *WebhookService
	Analytics     *AnalyticsService
	APIKeys       *APIKeyService
	Domains       *DomainService
	InApp         *InAppService
	Audit         *AuditService
}

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// NewClient creates a new Notifica API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
	for _, o := range opts {
		o(c)
	}

	c.Notifications = &NotificationService{client: c}
	c.Subscribers = &SubscriberService{client: c}
	c.Templates = &TemplateService{client: c}
	c.Channels = &ChannelService{client: c}
	c.Workflows = &WorkflowService{client: c}
	c.Webhooks = &WebhookService{client: c}
	c.Analytics = &AnalyticsService{client: c}
	c.APIKeys = &APIKeyService{client: c}
	c.Domains = &DomainService{client: c}
	c.InApp = &InAppService{client: c}
	c.Audit = &AuditService{client: c}

	return c
}

// request builds and executes an HTTP request against the Notifica API.
func (c *Client) request(ctx context.Context, method, path string, body any, query url.Values, headers map[string]string) (*http.Response, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("notifica: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("notifica: create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.httpClient.Do(req)
}

// do executes a request and decodes the JSON response into dest.
func (c *Client) do(ctx context.Context, method, path string, body any, query url.Values, headers map[string]string, dest any) error {
	resp, err := c.request(ctx, method, path, body, query, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return parseError(resp)
	}

	if dest != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
			return fmt.Errorf("notifica: decode response: %w", err)
		}
	}
	return nil
}

// get is a convenience wrapper for GET requests.
func (c *Client) get(ctx context.Context, path string, query url.Values, dest any) error {
	return c.do(ctx, http.MethodGet, path, nil, query, nil, dest)
}

// post is a convenience wrapper for POST requests.
func (c *Client) post(ctx context.Context, path string, body any, dest any) error {
	return c.do(ctx, http.MethodPost, path, body, nil, nil, dest)
}

// postWithHeaders is a convenience wrapper for POST requests with extra headers.
func (c *Client) postWithHeaders(ctx context.Context, path string, body any, headers map[string]string, dest any) error {
	return c.do(ctx, http.MethodPost, path, body, nil, headers, dest)
}

// put is a convenience wrapper for PUT requests.
func (c *Client) put(ctx context.Context, path string, body any, dest any) error {
	return c.do(ctx, http.MethodPut, path, body, nil, nil, dest)
}

// patch is a convenience wrapper for PATCH requests.
func (c *Client) patch(ctx context.Context, path string, body any, dest any) error {
	return c.do(ctx, http.MethodPatch, path, body, nil, nil, dest)
}

// del is a convenience wrapper for DELETE requests.
func (c *Client) del(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
