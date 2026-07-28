package yahoo

// Config configures a Yahoo Fantasy Sports API Client. It is passed to
// NewClient by the service's main.go, which typically loads values from
// environment variables via go-config.
type Config struct {
	// ClientID is the Yahoo Developer App client ID.
	// Obtain at https://developer.yahoo.com/apps/.
	ClientID string

	// ClientSecret is the Yahoo Developer App client secret.
	ClientSecret string

	// TokenPath is the filesystem path to the token file written by
	// cmd/pigskin-auth and read by the service. The file holds
	// access + refresh tokens as JSON, mode 0600.
	TokenPath string

	// RedirectURI is the OAuth 2.0 authorization callback URL. Must match
	// exactly what is registered in the Yahoo Developer App. Yahoo requires
	// HTTPS even for localhost.
	RedirectURI string

	// BaseURL is the Yahoo Fantasy Sports API v2 base URL. Callers should
	// not override this unless Yahoo introduces a new major version.
	BaseURL string
}
