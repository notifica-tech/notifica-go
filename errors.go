package notifica

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Error represents an API error returned by Notifica.
type Error struct {
	StatusCode int               `json:"-"`
	Code       string            `json:"code"`
	Message    string            `json:"message"`
	DocURL     string            `json:"doc_url,omitempty"`
	Details    map[string][]string `json:"details,omitempty"`
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("notifica: %d %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("notifica: %d %s", e.StatusCode, e.Message)
}

// IsNotFound returns true if the error is a 404.
func IsNotFound(err error) bool {
	e, ok := err.(*Error)
	return ok && e.StatusCode == http.StatusNotFound
}

// IsValidationError returns true if the error is a 422.
func IsValidationError(err error) bool {
	e, ok := err.(*Error)
	return ok && e.StatusCode == http.StatusUnprocessableEntity
}

// IsRateLimited returns true if the error is a 429.
func IsRateLimited(err error) bool {
	e, ok := err.(*Error)
	return ok && e.StatusCode == http.StatusTooManyRequests
}

// IsConflict returns true if the error is a 409.
func IsConflict(err error) bool {
	e, ok := err.(*Error)
	return ok && e.StatusCode == http.StatusConflict
}

func parseError(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("failed to read error body: %v", err),
		}
	}

	var envelope struct {
		Error Error `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return &Error{
			StatusCode: resp.StatusCode,
			Message:    string(body),
		}
	}

	envelope.Error.StatusCode = resp.StatusCode
	return &envelope.Error
}
