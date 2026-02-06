package notifica

import (
	"context"
	"net/http"
	"testing"
)

func TestParseError(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 422, map[string]any{
			"error": map[string]any{
				"code":    "validation_error",
				"message": "Invalid email format",
				"details": map[string]any{
					"email": []string{"is not a valid email"},
				},
			},
		})
	})

	err := client.get(context.Background(), "/test", nil, &map[string]any{})
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if apiErr.StatusCode != 422 {
		t.Errorf("expected status 422, got %d", apiErr.StatusCode)
	}
	if apiErr.Code != "validation_error" {
		t.Errorf("expected code 'validation_error', got %q", apiErr.Code)
	}
	if apiErr.Message != "Invalid email format" {
		t.Errorf("unexpected message: %q", apiErr.Message)
	}
}

func TestErrorHelpers(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{"not found", 404, IsNotFound},
		{"validation", 422, IsValidationError},
		{"rate limited", 429, IsRateLimited},
		{"conflict", 409, IsConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
				respondJSON(w, tt.status, map[string]any{
					"error": map[string]any{"code": "test", "message": "test"},
				})
			})

			err := client.get(context.Background(), "/test", nil, &map[string]any{})
			if err == nil {
				t.Fatal("expected error")
			}
			if !tt.check(err) {
				t.Errorf("expected %s check to pass for status %d", tt.name, tt.status)
			}
		})
	}
}

func TestErrorString(t *testing.T) {
	err := &Error{StatusCode: 422, Code: "validation_error", Message: "bad input"}
	expected := "notifica: 422 validation_error: bad input"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}

	err2 := &Error{StatusCode: 500, Message: "internal"}
	expected2 := "notifica: 500 internal"
	if err2.Error() != expected2 {
		t.Errorf("expected %q, got %q", expected2, err2.Error())
	}
}

func TestParseErrorNonJSON(t *testing.T) {
	client, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
		w.Write([]byte("Bad Gateway"))
	})

	err := client.get(context.Background(), "/test", nil, &map[string]any{})
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr := err.(*Error)
	if apiErr.StatusCode != 502 {
		t.Errorf("expected status 502, got %d", apiErr.StatusCode)
	}
	if apiErr.Message != "Bad Gateway" {
		t.Errorf("expected raw body as message, got %q", apiErr.Message)
	}
}
