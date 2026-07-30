// Package main is the pigskin service entrypoint.
//
// Boot sequence:
//   - init() loads config and initializes telemetry; log and provider land
//     at package level so main() and any future helpers can use them freely.
//   - main() connects postgres (service-owned, per go-app README so downstream
//     wiring in Phase 3+ can use pg.DB() at construction), runs migrations,
//     then hands lifecycle to go-app.Manager.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jessemolina/pigskin/internal/api/admin"
	apiv1 "github.com/jessemolina/pigskin/internal/api/v1"
	"github.com/jessemolina/pigskin/internal/biz"
	fpdata "github.com/jessemolina/pigskin/internal/data/fantasypros"
	filedata "github.com/jessemolina/pigskin/internal/data/file"
	postgresdata "github.com/jessemolina/pigskin/internal/data/postgres"
	"github.com/jessemolina/pigskin/internal/domain/draft"
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerlisting"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
	"github.com/jessemolina/pigskin/internal/domain/season"
	"github.com/jessemolina/pigskin/pkg/fantasypros"
	"github.com/jessemolina/pigskin/pkg/yahoo"
	"github.com/mentaurolabs/go-app"
	"github.com/mentaurolabs/go-config"
	"github.com/mentaurolabs/go-data/postgres"
	"github.com/mentaurolabs/go-telemetry"
	webconnect "github.com/mentaurolabs/go-web/connect"
	webrest "github.com/mentaurolabs/go-web/rest"
)

const name = "pigskin"

// Populated at build time via -ldflags. See Taskfile.yml `build` target.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// Package-level state populated by init() and consumed by main() (and any
// helpers added later in this package).
var (
	conf     = &Config{}
	log      *slog.Logger
	provider *telemetry.Provider
)

// Config is loaded from environment via go-config with the "pigskin" prefix.
// Env var pattern: PIGSKIN_{STRUCT}_{FIELD} in SCREAMING_SNAKE_CASE.
// See .env.example for the full list of overrides.
type Config struct {
	App struct {
		StartupTimeout  time.Duration `config:"default:10s"`
		ShutdownTimeout time.Duration `config:"default:30s"`
	}
	Database struct {
		Host     string        `config:"default:localhost"`
		Port     int           `config:"default:5432"`
		Name     string        `config:"default:pigskin"`
		User     string        `config:"default:pigskin"`
		Password string        `config:"default:pigskin,mask"`
		SSLMode  string        `config:"default:disable"`
		MaxConns int           `config:"default:10"`
		Timeout  time.Duration `config:"default:5s"`
	}
	OTLP struct {
		Endpoint string `config:"default:localhost:4317"`
		Protocol string `config:"default:grpc"`
		Insecure bool   `config:"default:true"`
		Enabled  bool   `config:"default:false"`
	}
	Yahoo struct {
		ClientID     string `config:"required,mask"`
		ClientSecret string `config:"required,mask"`
		TokenPath    string `config:"default:./secrets/yahoo-token.json"`
		RedirectURI  string `config:"default:https://localhost:8443/callback"`
		BaseURL      string `config:"default:https://fantasysports.yahooapis.com/fantasy/v2"`
		// LeagueID is the numeric league identifier shown in Yahoo's
		// league URL (https://football.fantasysports.yahoo.com/f1/{id}).
		// pkg/yahoo.LeagueKey composes the API-facing key from it. Set
		// via PIGSKIN_YAHOO_LEAGUE_ID=310077. Read by Phase 4's
		// sync.Service; not required by Phase 3.
		LeagueID string `config:"default:"`
	}
	FantasyPros struct {
		// APIKey is the FantasyPros Premium API key. Sent as x-api-key
		// on every request. Set via PIGSKIN_FANTASYPROS_API_KEY.
		APIKey  string `config:"required,mask"`
		BaseURL string `config:"default:https://api.fantasypros.com/public/v2/json/nfl"`
	}
	Files struct {
		// ScoringDir is the directory scanned by the file-backed
		// league Upstream (internal/data/file) for scoring configs.
		// One YAML per league. See configs/scoring/{tacos,fratasy}.yaml.
		ScoringDir string `config:"default:configs/scoring"`
	}
	Sync struct {
		// Season is the NFL season pigskin syncs from FantasyPros.
		// v0.1.0 is single-active-season; Phase 5+ may loop over seasons.
		Season int `config:"default:2026"`
		// Week is the FantasyPros week to sync at. 0 = preseason snapshot
		// (draft prep); 1..22 = in-season.
		Week int `config:"default:0"`
		// Format is the FantasyPros scoring format enum used for the
		// consensus-rankings and projections calls. `PPR` | `HALF` | `STD`.
		Format string `config:"default:PPR"`
	}
	REST struct {
		// Port for the REST server that hosts admin/* (operator triggers
		// + printable board CSV). Unversioned by design per ADR-004.
		Port int `config:"default:8080"`
	}
	Connect struct {
		// Port for the ConnectRPC server that hosts /pigskin.v1.*
		// (public read-side JSON+gRPC surface). Consumers use typed
		// Connect clients (connect-go, connect-swift, etc.).
		Port int `config:"default:8081"`
	}
}

func init() {
	ctx := context.Background()

	if err := config.Load(conf, name); err != nil {
		panic("failed to load configuration: " + err.Error())
	}

	provider = telemetry.New(name).
		WithVersion(Version).
		WithEndpoint(conf.OTLP.Endpoint).
		WithProtocol(conf.OTLP.Protocol).
		WithInsecure(conf.OTLP.Insecure).
		WithEnabled(conf.OTLP.Enabled)

	if err := provider.Init(ctx); err != nil {
		panic("failed to initialize telemetry: " + err.Error())
	}

	log = provider.Logger()
	if log == nil {
		panic("failed to create logger from telemetry provider")
	}

	log.Info("pigskin starting", "version", Version, "commit", Commit, "build_time", BuildTime)
}

func main() {
	ctx := context.Background()

	pg := postgres.New(log).
		WithHost(conf.Database.Host).
		WithPort(conf.Database.Port).
		WithDatabase(conf.Database.Name).
		WithUser(conf.Database.User).
		WithPassword(conf.Database.Password).
		WithSSLMode(conf.Database.SSLMode).
		WithMaxConns(conf.Database.MaxConns).
		WithTimeout(conf.Database.Timeout)

	if err := pg.Connect(ctx); err != nil {
		panic("postgres connect: " + err.Error())
	}
	if err := pg.Migrate(ctx, "migrations/"); err != nil {
		panic("postgres migrate: " + err.Error())
	}
	log.Info("postgres connected and migrated", "target", pg.Target())

	// Compose the biz Registry from postgres ReadWriters wrapped in
	// aggregate Services. Phase 4's SyncService and Phase 5's draft-prep
	// operations take the Registry as their handle to persistent state.
	// Blank-assigned for v0.1.0 since no consumer wires up yet; the
	// construction itself validates the composition seam.
	db, err := pg.DB()
	if err != nil {
		panic("postgres DB: " + err.Error())
	}
	registry := biz.NewRegistry(
		season.NewService(postgresdata.NewSeasonRepository(db, log)),
		player.NewService(postgresdata.NewPlayerRepository(db, log)),
		league.NewService(postgresdata.NewLeagueRepository(db, log)),
		playerlisting.NewService(postgresdata.NewPlayerListingRepository(db, log)),
		draft.NewService(postgresdata.NewDraftRepository(db, log)),
		playerweekview.NewService(postgresdata.NewPlayerWeekViewRepository(db, log)),
		playerweekstat.NewService(postgresdata.NewPlayerWeekStatRepository(db, log)),
		projectedplayerweek.NewService(postgresdata.NewProjectedPlayerWeekRepository(db, log)),
	)
	log.Info("biz registry composed", "aggregates", 8)

	// Yahoo client construction is pure — no I/O. Connect fires during the
	// go-app startup phase and verifies the token file at conf.Yahoo.TokenPath;
	// missing/invalid tokens fail-fast with a message pointing at pigskin-auth.
	yahooClient := yahoo.NewClient(log, yahoo.Config{
		ClientID:     conf.Yahoo.ClientID,
		ClientSecret: conf.Yahoo.ClientSecret,
		TokenPath:    conf.Yahoo.TokenPath,
		RedirectURI:  conf.Yahoo.RedirectURI,
		BaseURL:      conf.Yahoo.BaseURL,
	})

	// FantasyPros client — static x-api-key auth (ADR-012 §2). Connect
	// during startup validates config and builds the transport chain;
	// no live probe (an invalid key surfaces on the first real call).
	fpClient := fantasypros.NewClient(log, fantasypros.Config{
		APIKey:  conf.FantasyPros.APIKey,
		BaseURL: conf.FantasyPros.BaseURL,
	})

	// Ensure the target Season row exists — Season is canonical (asserted
	// by pigskin, not synced) per the ontology. Idempotent via Save's
	// UPSERT. Uses the config-driven Sync.Season so a season bump only
	// touches env.
	seed := &season.Season{
		ID:            conf.Sync.Season,
		YahooGameKey:  fmt.Sprintf("nfl.%d", conf.Sync.Season),
		IsCurrent:     true,
		RegularWeeks:  18,
		PlayoffStart:  15,
	}
	if err := registry.Season.Save(ctx, seed); err != nil {
		panic("seed season: " + err.Error())
	}
	log.Info("season seeded", "season", conf.Sync.Season)

	// FantasyPros source adapters — Player and PlayerWeekView Upstreams
	// per ADR-013. The Resolver owns player_source_ids interaction so
	// the adapters stay unaware of postgres details.
	fpResolver := fpdata.NewResolver(db, log)
	fpFormat := fantasypros.ScoringFormat(conf.Sync.Format)
	fpPlayerUp := fpdata.NewPlayerReader(fpClient, fpResolver, conf.Sync.Season, fpFormat)
	fpViewUp := fpdata.NewPlayerWeekViewReader(fpClient, fpResolver, conf.Sync.Season, fpFormat)
	fpProjUp := fpdata.NewProjectedPlayerWeekReader(fpClient, fpResolver, conf.Sync.Season, fpFormat)

	// File-backed League Upstream — seed scoring/roster configs from
	// configs/scoring/*.yaml. When Yahoo access is unblocked (ADR-008)
	// wire a second Upstream here; SyncService merges via ADR-007 §5.
	fileLeagueUp := filedata.NewLeagueUpstream(conf.Files.ScoringDir)

	// Biz SyncService — orchestrates fetch → merge → save. Phase 4e/f.
	syncSvc := biz.NewSyncService(registry, fileLeagueUp, fpPlayerUp, fpViewUp, fpProjUp)

	// Two servers, two ports — operator-only REST admin on 8080,
	// public read-side ConnectRPC v1 on 8081. Two-server topology
	// matches ../go-web/examples/connect and ../service-cookbook;
	// admin's port can be firewalled independently of v1 in
	// deployment. See docs/api/README.md for the rationale.
	restServer := webrest.NewServer(log).
		WithName("rest").
		WithPort(conf.REST.Port).
		Register(admin.NewService(syncSvc, registry, log, conf.Sync.Season, conf.Sync.Week))

	connectServer := webconnect.NewServer(log).
		WithName("connect").
		WithPort(conf.Connect.Port).
		Register(apiv1.NewApi(registry, log, conf.Sync.Season, conf.Sync.Week).Service())

	// Closers run in reverse registration order during shutdown. pg closes
	// before the telemetry provider so DB spans can still be flushed while
	// the tracer/logger providers remain live. yahooClient is added via
	// AddClient (not AddCloser) so the Manager owns both Connect (startup)
	// and Close (shutdown); registering a struct under both kinds panics.
	err = app.New(log).
		WithStartupTimeout(conf.App.StartupTimeout).
		WithShutdownTimeout(conf.App.ShutdownTimeout).
		AddClient(yahooClient).
		AddClient(fpClient).
		AddServer(restServer).
		AddServer(connectServer).
		AddCloser(pg).
		AddCloser(provider).
		Run()

	if err != nil {
		log.Error("pigskin exited", "err", err)
		os.Exit(1)
	}
}
