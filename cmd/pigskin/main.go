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
	"log/slog"
	"os"
	"time"

	"github.com/mentaurolabs/go-app"
	"github.com/mentaurolabs/go-config"
	"github.com/mentaurolabs/go-data/postgres"
	"github.com/mentaurolabs/go-telemetry"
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
		// Enabled defaults to false so local dev doesn't hang on missing
		// collector. Production sets PIGSKIN_OTLP_ENABLED=true and points
		// Endpoint at a real collector.
		Enabled bool `config:"default:false"`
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

	// Closers run in reverse registration order during shutdown. pg closes
	// before the telemetry provider so DB spans can still be flushed while
	// the tracer/logger providers remain live.
	mgr := app.New(log).
		WithStartupTimeout(conf.App.StartupTimeout).
		WithShutdownTimeout(conf.App.ShutdownTimeout).
		AddCloser(pg).
		AddCloser(provider).
		OnReady(func(_ context.Context) error {
			log.Info("pigskin ready")
			return nil
		})

	if err := mgr.Run(); err != nil {
		log.Error("pigskin exited with error", "err", err)
		os.Exit(1)
	}
}
