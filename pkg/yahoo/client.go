package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/mentaurolabs/go-auth/oauth2"
	webhttp "github.com/mentaurolabs/go-web/http"
	xoauth2 "golang.org/x/oauth2"
)

const (
	// Yahoo OAuth 2.0 endpoints (RFC 6749).
	AuthURL       = "https://api.login.yahoo.com/oauth2/request_auth"
	TokenURL      = "https://api.login.yahoo.com/oauth2/get_token"
	RevocationURL = "https://api.login.yahoo.com/oauth2/revoke"

	// TokenStoreKey is the key under which the Yahoo token is persisted in
	// the go-auth FileStore. Both the service and the pigskin-auth CLI use
	// this same key so the file layout is stable.
	TokenStoreKey = "yahoo"

	// userAgent identifies pigskin in outbound requests.
	userAgent = "pigskin"

	// Outbound client policy — mirrors the pigskin canonical example in
	// go-web/http/doc.go. Yahoo's public documented cap is 100k
	// requests/day; 1000/hour is a conservative ceiling.
	rateLimitCount  = 1000
	rateLimitWindow = time.Hour
	retryAttempts   = 3
	retryBaseDelay  = 100 * time.Millisecond
	requestTimeout  = 30 * time.Second
)

// Endpoint returns Yahoo's OAuth 2.0 endpoint config for xoauth2.Config.
// Exported so cmd/pigskin-auth can construct the same xoauth2.Config the
// service uses without duplicating URL constants.
func Endpoint() xoauth2.Endpoint {
	return xoauth2.Endpoint{
		AuthURL:   AuthURL,
		TokenURL:  TokenURL,
		AuthStyle: xoauth2.AuthStyleInHeader,
	}
}

// Scopes is Yahoo's OAuth 2.0 scope set for Fantasy Sports. The value
// must match the Yahoo Developer App's registered API permission —
// "Fantasy Sports - Read/Write" grants fspt-w; "Read Only" grants fspt-r.
// Yahoo returns invalid_scope if the requested value doesn't match.
// Pigskin remains mirror-only per ADR-006 by never issuing writes,
// regardless of scope held.
var Scopes = []string{"fspt-w"}

// Client is a Yahoo Fantasy Sports API v2 client bound to a single tenant
// (one OAuth 2.0 credential set, one token file). It satisfies go-app's
// Client contract structurally — register via app.Manager.AddClient(c).
type Client struct {
	log   *slog.Logger
	cfg   Config
	oauth *oauth2.Client
	web   *webhttp.Client

	httpClient *nethttp.Client // set at Connect
	ready      atomic.Bool
}

// NewClient constructs a Yahoo Client from cfg. It does NOT perform I/O;
// call Connect(ctx) to establish credentials and readiness.
func NewClient(log *slog.Logger, cfg Config) *Client {
	xcfg := &xoauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURI,
		Endpoint:     Endpoint(),
		Scopes:       Scopes,
	}

	store := oauth2.NewFileStore(cfg.TokenPath)
	oc := oauth2.NewClient(xcfg, TokenStoreKey,
		oauth2.WithTokenStore(store),
		oauth2.WithLogger(log),
		oauth2.WithRevocationURL(RevocationURL),
	)

	wc := webhttp.NewClient(log).
		WithName("yahoo").
		WithTarget(cfg.BaseURL).
		WithUserAgent(userAgent).
		WithOAuth2(oc).
		WithRateLimit(rateLimitCount, rateLimitWindow).
		WithRetry(retryAttempts, webhttp.Exponential(retryBaseDelay)).
		WithTimeout(requestTimeout)

	return &Client{
		log:   log,
		cfg:   cfg,
		oauth: oc,
		web:   wc,
	}
}

// Name satisfies go-app.Client.
func (c *Client) Name() string { return "yahoo" }

// Ready satisfies go-app.Client. True after Connect succeeds; false after
// Close or if Connect has not been called.
func (c *Client) Ready() bool { return c.ready.Load() }

// Target satisfies go-app.Client. Informational — returns the Yahoo base URL.
func (c *Client) Target() string { return c.cfg.BaseURL }

// Connect satisfies go-app.Client. Builds the underlying transport chain
// and verifies that a valid token is available at Config.TokenPath.
//
// Returns an error if the token file is missing or invalid. Operators must
// run `pigskin-auth yahoo` to bootstrap the token before starting the
// service (strict readiness — see doc.go).
func (c *Client) Connect(ctx context.Context) error {
	if err := c.web.Connect(ctx); err != nil {
		return fmt.Errorf("yahoo: web client connect: %w", err)
	}
	hc, err := c.web.HTTPClient()
	if err != nil {
		return fmt.Errorf("yahoo: web client http client: %w", err)
	}
	c.httpClient = hc

	if _, err := c.oauth.Token(); err != nil {
		return fmt.Errorf("yahoo: no valid token at %s — run `pigskin-auth yahoo` to bootstrap: %w", c.cfg.TokenPath, err)
	}

	c.ready.Store(true)
	c.log.Info("yahoo client ready", "base_url", c.cfg.BaseURL, "token_path", c.cfg.TokenPath)
	return nil
}

// Close satisfies go-app.Client. Cascades to the underlying web client.
func (c *Client) Close(ctx context.Context) error {
	c.ready.Store(false)
	return c.web.Close(ctx)
}

// get performs an authenticated GET to a Yahoo API path (relative to
// BaseURL), appends ?format=json, and returns the inner fantasy_content
// payload as raw JSON. Callers unmarshal into per-endpoint types.
func (c *Client) get(ctx context.Context, path string) (json.RawMessage, error) {
	if !c.ready.Load() {
		return nil, fmt.Errorf("yahoo: client not ready — Connect not called or Close was")
	}

	u, err := url.Parse(c.cfg.BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("yahoo: build url: %w", err)
	}
	q := u.Query()
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := nethttp.NewRequestWithContext(ctx, nethttp.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("yahoo: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yahoo: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("yahoo: read body: %w", err)
	}
	return unwrapEnvelope(body)
}
