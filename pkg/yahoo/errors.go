package yahoo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Sentinel errors surfaced to callers. Use errors.Is to match.
var (
	// ErrNotFound is returned when Yahoo responds 404 for a requested
	// resource (unknown league key, unknown player key, etc.).
	ErrNotFound = errors.New("yahoo: not found")

	// ErrUnauthorized is returned when Yahoo responds 401. Typically means
	// the token is invalid or has been revoked; operator should re-run
	// pigskin-auth yahoo.
	ErrUnauthorized = errors.New("yahoo: unauthorized")

	// ErrRateLimited is returned when Yahoo responds 429 after retry
	// exhaustion. Callers should back off further before retrying.
	ErrRateLimited = errors.New("yahoo: rate limited")
)

// APIError is Yahoo's error envelope. Yahoo returns errors in a structured
// JSON body that this type parses.
//
//	{"error": {"description": "...", "detail": "...", "lang": "en-US"}}
type APIError struct {
	StatusCode  int    `json:"-"`
	Description string `json:"description"`
	Detail      string `json:"detail,omitempty"`
	Lang        string `json:"lang,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("yahoo: %d %s: %s", e.StatusCode, e.Description, e.Detail)
	}
	return fmt.Sprintf("yahoo: %d %s", e.StatusCode, e.Description)
}

// Unwrap makes APIError match the sentinel errors above via errors.Is.
func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusTooManyRequests:
		return ErrRateLimited
	}
	return nil
}

// parseError reads a non-2xx response body and returns an APIError.
// If the body is not JSON-shaped, returns a generic APIError with the raw
// body text as the description (truncated to 512 bytes).
func parseError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var envelope struct {
		Error *APIError `json:"error,omitempty"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error != nil {
		envelope.Error.StatusCode = resp.StatusCode
		return envelope.Error
	}

	desc := string(body)
	if len(desc) > 512 {
		desc = desc[:512] + "…"
	}
	return &APIError{
		StatusCode:  resp.StatusCode,
		Description: desc,
	}
}
