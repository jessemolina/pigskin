package fantasypros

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

	webhttp "github.com/mentaurolabs/go-web/http"
)

const (
	// DefaultBaseURL is the FantasyPros Premium API base for the NFL
	// vertical. Callers can override via [Config.BaseURL].
	DefaultBaseURL = "https://api.fantasypros.com/public/v2/json/nfl"

	// userAgent identifies pigskin in outbound requests.
	userAgent = "pigskin"

	// authHeader is the FantasyPros static-key auth header (ADR-012 §2).
	authHeader = "x-api-key"

	// Outbound client policy — sensible defaults. Rate-limit tuning waits
	// until a real 429 surfaces (Phase 4b did not observe any
	// x-ratelimit-* headers on the sweep). Cache-Control on the FantasyPros
	// side is aggressive already (20 min on consensus-rankings).
	rateLimitCount  = 100
	rateLimitWindow = time.Minute
	retryAttempts   = 3
	retryBaseDelay  = 200 * time.Millisecond
	requestTimeout  = 30 * time.Second
)

// Client is a FantasyPros API client bound to a single API key. It
// satisfies go-app's Client contract structurally — register via
// app.Manager.AddClient(c).
type Client struct {
	log *slog.Logger
	cfg Config
	web *webhttp.Client

	httpClient *nethttp.Client
	ready      atomic.Bool
}

// NewClient constructs a FantasyPros Client from cfg. It does NOT
// perform I/O; call Connect(ctx) to build the transport chain.
func NewClient(log *slog.Logger, cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}

	wc := webhttp.NewClient(log).
		WithName("fantasypros").
		WithTarget(cfg.BaseURL).
		WithUserAgent(userAgent).
		WithRateLimit(rateLimitCount, rateLimitWindow).
		WithRetry(retryAttempts, webhttp.Exponential(retryBaseDelay)).
		WithTimeout(requestTimeout)

	return &Client{
		log: log,
		cfg: cfg,
		web: wc,
	}
}

// Name satisfies go-app.Client.
func (c *Client) Name() string { return "fantasypros" }

// Ready satisfies go-app.Client. True after Connect succeeds; false
// after Close or if Connect has not been called.
func (c *Client) Ready() bool { return c.ready.Load() }

// Target satisfies go-app.Client. Informational — returns the base URL.
func (c *Client) Target() string { return c.cfg.BaseURL }

// Connect satisfies go-app.Client. Builds the underlying transport
// chain and validates the config.
//
// Unlike Yahoo, no live probe is issued — FantasyPros' auth is a static
// header, not a refresh-based OAuth token. An invalid key surfaces on
// the first real call.
func (c *Client) Connect(ctx context.Context) error {
	if err := c.cfg.Validate(); err != nil {
		return fmt.Errorf("fantasypros: %w", err)
	}

	if err := c.web.Connect(ctx); err != nil {
		return fmt.Errorf("fantasypros: web client connect: %w", err)
	}
	hc, err := c.web.HTTPClient()
	if err != nil {
		return fmt.Errorf("fantasypros: web client http client: %w", err)
	}
	c.httpClient = hc

	c.ready.Store(true)
	c.log.Info("fantasypros client ready", "base_url", c.cfg.BaseURL)
	return nil
}

// Close satisfies go-app.Client. Cascades to the underlying web client.
func (c *Client) Close(ctx context.Context) error {
	c.ready.Store(false)
	return c.web.Close(ctx)
}

// get performs an authenticated GET to a FantasyPros API path (relative
// to BaseURL) with the supplied query parameters, and unmarshals the
// response body into out.
//
// The x-api-key header is attached per-request. go-web/http v0.4.0-alpha.4
// does not currently expose a WithHeader(...) builder — an RFC candidate
// against go-web (per the framework-stack stress-test discipline in
// CLAUDE.md) — so pigskin attaches the header locally for now.
func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	if !c.ready.Load() {
		return fmt.Errorf("fantasypros: client not ready — Connect not called or Close was")
	}

	u, err := url.Parse(c.cfg.BaseURL + path)
	if err != nil {
		return fmt.Errorf("fantasypros: build url: %w", err)
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	req, err := nethttp.NewRequestWithContext(ctx, nethttp.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("fantasypros: build request: %w", err)
	}
	req.Header.Set(authHeader, c.cfg.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("fantasypros: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("fantasypros: read body: %w", err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("fantasypros: parse %s response: %w", path, err)
	}
	return nil
}
