package fantasypros

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Sentinel errors surfaced to callers. Use errors.Is to match.
var (
	// ErrNotFound is returned when FantasyPros responds 404.
	ErrNotFound = errors.New("fantasypros: not found")

	// ErrUnauthorized is returned when FantasyPros responds 401 or 403.
	// Typically means the API key is missing, invalid, or not scoped
	// into the requested endpoint's tier.
	ErrUnauthorized = errors.New("fantasypros: unauthorized")

	// ErrBadRequest is returned when FantasyPros responds 400. The
	// APIError body typically names the offending parameter (e.g.
	// "Invalid Position" with valid_format listing the enum).
	ErrBadRequest = errors.New("fantasypros: bad request")

	// ErrRateLimited is returned when FantasyPros responds 429 after
	// retry exhaustion. Callers should back off further before retrying.
	ErrRateLimited = errors.New("fantasypros: rate limited")
)

// APIError is FantasyPros' 4xx error envelope. Shape observed during
// Phase 4b (issue #43): a flat object naming the offending parameter
// and an enum of accepted values.
//
//	{"message":"Invalid Position","parameter":"position","valid_format":"QB, RB, WR, ..."}
type APIError struct {
	StatusCode  int    `json:"-"`
	Message     string `json:"message"`
	Parameter   string `json:"parameter,omitempty"`
	ValidFormat string `json:"valid_format,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Parameter != "" {
		return fmt.Sprintf("fantasypros: %d %s (parameter=%s)", e.StatusCode, e.Message, e.Parameter)
	}
	return fmt.Sprintf("fantasypros: %d %s", e.StatusCode, e.Message)
}

// Unwrap maps HTTP status to the sentinel errors above so callers can
// match with errors.Is.
func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	case http.StatusBadRequest:
		return ErrBadRequest
	case http.StatusTooManyRequests:
		return ErrRateLimited
	}
	return nil
}

// parseError reads a non-2xx response body and returns an APIError.
// Falls back to a generic APIError with the raw body text (truncated to
// 512 bytes) if the body is not JSON-shaped.
func parseError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var e APIError
	if err := json.Unmarshal(body, &e); err == nil && e.Message != "" {
		e.StatusCode = resp.StatusCode
		return &e
	}

	desc := string(body)
	if len(desc) > 512 {
		desc = desc[:512] + "…"
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    desc,
	}
}
