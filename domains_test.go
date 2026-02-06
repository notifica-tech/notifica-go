package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestDomainsCreate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/domains" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":                 "dom-1",
				"domain":             "mail.example.com",
				"status":             "pending",
				"verification_token": "ntf_verify_abc",
				"dkim_configured":    false,
				"dkim_verified":      false,
				"inserted_at":        "2025-01-01T00:00:00Z",
				"updated_at":         "2025-01-01T00:00:00Z",
			},
		})
	})

	dom, err := client.Domains.Create(context.Background(), &CreateDomainParams{
		Domain: "mail.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if dom.Domain != "mail.example.com" {
		t.Errorf("expected domain 'mail.example.com', got %q", dom.Domain)
	}
	if dom.Status != DomainStatusPending {
		t.Errorf("expected pending status, got %q", dom.Status)
	}
}

func TestDomainsList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "dom-1", "domain": "mail.example.com", "status": "verified", "dkim_configured": true, "dkim_verified": true, "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	domains, err := client.Domains.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 1 {
		t.Errorf("expected 1 domain, got %d", len(domains))
	}
}

func TestDomainsVerify(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/domains/dom-1/verify" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":              "dom-1",
				"domain":          "mail.example.com",
				"status":          "verified",
				"dkim_configured": true,
				"dkim_verified":   true,
				"verified_at":     "2025-01-01T00:00:00Z",
				"inserted_at":     "2025-01-01T00:00:00Z",
				"updated_at":      "2025-01-01T00:00:00Z",
			},
		})
	})

	dom, err := client.Domains.Verify(context.Background(), "dom-1")
	if err != nil {
		t.Fatal(err)
	}
	if dom.Status != DomainStatusVerified {
		t.Errorf("expected verified status, got %q", dom.Status)
	}
}

func TestDomainsDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(204)
	})

	err := client.Domains.Delete(context.Background(), "dom-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestDomainsCheckHealth(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/domains/dom-1/health/check" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"spf":   map[string]any{"status": "pass", "details": "v=spf1 include:..."},
				"dkim":  map[string]any{"status": "pass"},
				"dmarc": map[string]any{"status": "pass"},
			},
		})
	})

	health, err := client.Domains.CheckHealth(context.Background(), "dom-1")
	if err != nil {
		t.Fatal(err)
	}
	if health.SPF.Status != "pass" {
		t.Errorf("expected SPF pass, got %q", health.SPF.Status)
	}
	if health.DKIM.Status != "pass" {
		t.Errorf("expected DKIM pass, got %q", health.DKIM.Status)
	}
}

func TestDomainsListAlerts(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"domain_id": "dom-1", "domain": "mail.example.com", "type": "dkim_expiring", "message": "DKIM key expires soon"},
			},
		})
	})

	alerts, err := client.Domains.ListAlerts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 {
		t.Errorf("expected 1 alert, got %d", len(alerts))
	}
}
