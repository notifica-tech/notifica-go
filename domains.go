package notifica

import (
	"context"
	"fmt"
)

// DomainService handles sending domain operations.
type DomainService struct {
	client *Client
}

// Domain represents a sending domain.
type Domain struct {
	ID                string       `json:"id"`
	Domain            string       `json:"domain"`
	Status            DomainStatus `json:"status"`
	VerificationToken string       `json:"verification_token,omitempty"`
	DNSRecords        *DNSRecords  `json:"dns_records,omitempty"`
	DKIMSelector      string       `json:"dkim_selector,omitempty"`
	DKIMConfigured    bool         `json:"dkim_configured"`
	DKIMVerified      bool         `json:"dkim_verified"`
	DKIMPublicKey     string       `json:"dkim_public_key,omitempty"`
	VerifiedAt        *Timestamp   `json:"verified_at,omitempty"`
	InsertedAt        Timestamp    `json:"inserted_at"`
	UpdatedAt         Timestamp    `json:"updated_at"`
}

// DNSRecords contains the DNS verification records for a domain.
type DNSRecords struct {
	TXT          string `json:"txt,omitempty"`
	DKIMVerified bool   `json:"dkim_verified"`
	SPFVerified  bool   `json:"spf_verified"`
	DMARCVerified bool  `json:"dmarc_verified"`
}

// DomainHealth represents the health status of a domain.
type DomainHealth struct {
	SPF   HealthCheck `json:"spf"`
	DKIM  HealthCheck `json:"dkim"`
	DMARC HealthCheck `json:"dmarc"`
}

// HealthCheck represents a single DNS health check.
type HealthCheck struct {
	Status  string `json:"status"`
	Details string `json:"details,omitempty"`
}

// DomainAlert represents a domain health alert.
type DomainAlert struct {
	DomainID string `json:"domain_id"`
	Domain   string `json:"domain"`
	Type     string `json:"type"`
	Message  string `json:"message"`
}

// CreateDomainParams are the parameters for registering a domain.
type CreateDomainParams struct {
	Domain string `json:"domain"`
}

// Create registers a new sending domain for verification.
func (s *DomainService) Create(ctx context.Context, params *CreateDomainParams) (*Domain, error) {
	var resp struct {
		Data Domain `json:"data"`
	}
	if err := s.client.post(ctx, "/v1/domains", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all sending domains.
func (s *DomainService) List(ctx context.Context) ([]Domain, error) {
	var resp struct {
		Data []Domain `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/domains", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Get retrieves a domain with its DNS records.
func (s *DomainService) Get(ctx context.Context, id string) (*Domain, error) {
	var resp struct {
		Data Domain `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/domains/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Verify triggers DNS verification for a domain.
func (s *DomainService) Verify(ctx context.Context, id string) (*Domain, error) {
	var resp struct {
		Data Domain `json:"data"`
	}
	if err := s.client.post(ctx, fmt.Sprintf("/v1/domains/%s/verify", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a sending domain.
func (s *DomainService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/v1/domains/%s", id))
}

// GetHealth returns the health status of a domain.
func (s *DomainService) GetHealth(ctx context.Context, domainID string) (*DomainHealth, error) {
	var resp struct {
		Data DomainHealth `json:"data"`
	}
	if err := s.client.get(ctx, fmt.Sprintf("/v1/domains/%s/health", domainID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CheckHealth runs a health check on a domain.
func (s *DomainService) CheckHealth(ctx context.Context, domainID string) (*DomainHealth, error) {
	var resp struct {
		Data DomainHealth `json:"data"`
	}
	if err := s.client.post(ctx, fmt.Sprintf("/v1/domains/%s/health/check", domainID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListAlerts returns domain health alerts.
func (s *DomainService) ListAlerts(ctx context.Context) ([]DomainAlert, error) {
	var resp struct {
		Data []DomainAlert `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/domains/alerts", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
