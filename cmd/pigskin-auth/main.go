// Package main is the pigskin-auth CLI — a one-shot bootstrap tool that
// runs interactive OAuth 2.0 authorization flows and writes token files
// consumed by the pigskin service.
//
// Usage:
//
//	pigskin-auth yahoo   # bootstrap or refresh Yahoo Fantasy token
//
// pigskin-auth loads the same PIGSKIN_YAHOO_* environment variables as the
// pigskin service, so a single .env file drives both binaries.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/mentaurolabs/go-config"
)

const name = "pigskin-auth"

// Populated at build time via -ldflags.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// CLIConfig loads a subset of pigskin's config — only what's needed to run
// interactive OAuth flows. Uses the same "pigskin" prefix so PIGSKIN_YAHOO_*
// env vars work identically for both binaries.
type CLIConfig struct {
	Yahoo struct {
		ClientID     string `config:"required,mask"`
		ClientSecret string `config:"required,mask"`
		TokenPath    string `config:"default:./secrets/yahoo-token.json"`
		RedirectURI  string `config:"default:https://localhost:8443/callback"`
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s {yahoo}\n\n", name)
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  yahoo    Run interactive OAuth 2.0 flow to bootstrap Yahoo token")
	fmt.Fprintln(os.Stderr, "  -h       Show this help")
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	conf := &CLIConfig{}
	if err := config.Load(conf, "pigskin"); err != nil {
		fmt.Fprintf(os.Stderr, "%s: load config: %v\n", name, err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	switch os.Args[1] {
	case "yahoo":
		if err := runYahoo(ctx, log, conf); err != nil {
			log.Error("yahoo auth failed", "err", err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "%s: unknown command %q\n\n", name, os.Args[1])
		usage()
	}
}
