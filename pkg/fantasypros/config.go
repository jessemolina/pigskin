package fantasypros

import "errors"

// Config configures a FantasyPros API [Client]. Passed to [NewClient] by
// the service's main.go, which typically loads values from environment
// variables via go-config.
type Config struct {
	// APIKey is the FantasyPros Premium API key, sent as the
	// `x-api-key` header on every request. Obtain via account settings
	// at https://www.fantasypros.com/.
	APIKey string

	// BaseURL is the FantasyPros API base URL. Callers should not
	// override this unless FantasyPros introduces a new major version.
	// Default: https://api.fantasypros.com/public/v2/json/nfl
	BaseURL string
}

// ErrMissingAPIKey is returned by [Config.Validate] when APIKey is empty.
var ErrMissingAPIKey = errors.New("fantasypros: config: APIKey is required")

// Validate reports the first missing required field, or nil if the Config
// is complete enough to construct a Client.
func (c Config) Validate() error {
	if c.APIKey == "" {
		return ErrMissingAPIKey
	}
	return nil
}
