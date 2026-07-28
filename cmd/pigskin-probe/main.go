// Package main is the pigskin-probe CLI — a small diagnostic tool that
// dumps raw responses from source-platform endpoints so contributors can
// visually validate wire shapes against what pkg/yahoo (and future
// pkg/espn) parses.
//
// The probe is not part of the runtime service. It reuses the same
// PIGSKIN_YAHOO_* environment variables and the same token file the
// service consumes, so no separate configuration is needed.
//
// Usage:
//
//	pigskin-probe yahoo <league_key>
//
// Prerequisites:
//   - Run `pigskin-auth yahoo` first to bootstrap the Yahoo token file.
//   - Compose stack does not need to be running (probe is postgres-agnostic).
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

const name = "pigskin-probe"

// Populated at build time via -ldflags.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// CLIConfig loads a subset of pigskin's config — only what's needed to
// construct a source-platform client.
type CLIConfig struct {
	Yahoo struct {
		ClientID     string `config:"required,mask"`
		ClientSecret string `config:"required,mask"`
		TokenPath    string `config:"default:./secrets/yahoo-token.json"`
		RedirectURI  string `config:"default:https://localhost:8443/callback"`
		BaseURL      string `config:"default:https://fantasysports.yahooapis.com/fantasy/v2"`
		// LeagueID is the fallback when no CLI arg is passed to the
		// `yahoo` subcommand.
		LeagueID string `config:"default:"`
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s yahoo [league_id | leagues]\n\n", name)
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  yahoo [league_id]   Dump wire responses for a league (defaults to $PIGSKIN_YAHOO_LEAGUE_ID)")
	fmt.Fprintln(os.Stderr, "  yahoo leagues       List leagues the authenticated user belongs to (helps diagnose 403s)")
	fmt.Fprintln(os.Stderr, "  -h                  Show this help")
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	conf := &CLIConfig{}
	if err := config.Load(conf, "pigskin"); err != nil {
		fmt.Fprintf(os.Stderr, "%s: load config: %v\n", name, err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	switch os.Args[1] {
	case "yahoo":
		// Resolve arg2: if "leagues", route to user-leagues probe; else
		// treat as league_id (with env fallback).
		var arg string
		if len(os.Args) >= 3 {
			arg = os.Args[2]
		}
		if arg == "leagues" {
			if err := probeYahooLeagues(ctx, log, conf); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
				os.Exit(1)
			}
			return
		}
		leagueID := arg
		if leagueID == "" {
			leagueID = conf.Yahoo.LeagueID
		}
		if leagueID == "" {
			fmt.Fprintln(os.Stderr, "yahoo: league_id required (pass as arg or set PIGSKIN_YAHOO_LEAGUE_ID)")
			os.Exit(1)
		}
		if err := probeYahoo(ctx, log, conf, leagueID); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "%s: unknown command %q\n\n", name, os.Args[1])
		usage()
	}
}
