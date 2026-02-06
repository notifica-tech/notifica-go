package notifica

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestTemplatesCreate(t *testing.T) {
	var gotBody map[string]any

	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/templates" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		respondJSON(w, 201, map[string]any{
			"data": map[string]any{
				"id":          "tmpl-1",
				"channel":     "email",
				"slug":        "welcome",
				"content":     "Hello {{name}}",
				"status":      "published",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	tmpl, err := client.Templates.Create(context.Background(), &CreateTemplateParams{
		Channel: ChannelEmail,
		Slug:    "welcome",
		Content: "Hello {{name}}",
		Status:  TemplateStatusPublished,
	})
	if err != nil {
		t.Fatal(err)
	}

	if gotBody["slug"] != "welcome" {
		t.Errorf("expected slug 'welcome', got %v", gotBody["slug"])
	}
	if tmpl.ID != "tmpl-1" {
		t.Errorf("expected id 'tmpl-1', got %q", tmpl.ID)
	}
	if tmpl.Status != TemplateStatusPublished {
		t.Errorf("expected published status, got %q", tmpl.Status)
	}
}

func TestTemplatesList(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("channel") != "email" {
			t.Errorf("expected channel query 'email', got %q", r.URL.Query().Get("channel"))
		}
		respondJSON(w, 200, map[string]any{
			"data": []map[string]any{
				{"id": "t1", "channel": "email", "slug": "welcome", "content": "hi", "status": "published", "inserted_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
			},
		})
	})

	templates, err := client.Templates.List(context.Background(), &ListTemplatesParams{
		Channel: ChannelEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 1 {
		t.Errorf("expected 1 template, got %d", len(templates))
	}
}

func TestTemplatesUpdate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/v1/templates/tmpl-1" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"data": map[string]any{
				"id":          "tmpl-1",
				"channel":     "email",
				"slug":        "welcome",
				"content":     "Updated content",
				"status":      "published",
				"inserted_at": "2025-01-01T00:00:00Z",
				"updated_at":  "2025-01-01T00:00:00Z",
			},
		})
	})

	tmpl, err := client.Templates.Update(context.Background(), "tmpl-1", &UpdateTemplateParams{
		Content: String("Updated content"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if tmpl.Content != "Updated content" {
		t.Errorf("expected updated content, got %q", tmpl.Content)
	}
}

func TestTemplatesDelete(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/templates/tmpl-1" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := client.Templates.Delete(context.Background(), "tmpl-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTemplatesPreview(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/templates/tmpl-1/preview" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"output":    "Hello Maria",
			"valid":     true,
			"variables": []string{"name"},
		})
	})

	result, err := client.Templates.Preview(context.Background(), "tmpl-1", &PreviewParams{
		Variables: map[string]any{"name": "Maria"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "Hello Maria" {
		t.Errorf("expected 'Hello Maria', got %q", result.Output)
	}
	if !result.Valid {
		t.Error("expected valid")
	}
}

func TestTemplatesValidate(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]any{
			"valid":     true,
			"variables": []string{"name"},
		})
	})

	result, err := client.Templates.Validate(context.Background(), "tmpl-1")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Error("expected valid")
	}
}

func TestTemplatesPreviewContent(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/templates/preview" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, 200, map[string]any{
			"output": "Hi Maria",
			"valid":  true,
		})
	})

	result, err := client.Templates.PreviewContent(context.Background(), &PreviewContentParams{
		Content:   "Hi {{name}}",
		Channel:   ChannelEmail,
		Variables: map[string]any{"name": "Maria"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "Hi Maria" {
		t.Errorf("expected 'Hi Maria', got %q", result.Output)
	}
}
