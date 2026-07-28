package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"

	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// probeYahoo dumps every wire response pigskin's Yahoo adapter parses,
// side-by-side, so a human can eyeball shape drift. Each section is
// separated by a header banner so scrolling through the output is easy.
//
// leagueIDOrKey accepts either a numeric league_id ("310077") or a
// pre-composed key ("nfl.l.310077" / "461.l.310077"). wire.LeagueKey
// handles both forms.
//
// Order matches the sync flow that Phase 4 will orchestrate:
//   1. League metadata
//   2. League settings
//   3. Teams
//   4. Players (first page only — 25 rows is enough to eyeball fields)
//   5. Draft results
func probeYahoo(ctx context.Context, log *slog.Logger, cfg *CLIConfig, leagueIDOrKey string) error {
	leagueKey := wire.LeagueKey(leagueIDOrKey)

	yc := wire.NewClient(log, wire.Config{
		ClientID:     cfg.Yahoo.ClientID,
		ClientSecret: cfg.Yahoo.ClientSecret,
		TokenPath:    cfg.Yahoo.TokenPath,
		RedirectURI:  cfg.Yahoo.RedirectURI,
		BaseURL:      cfg.Yahoo.BaseURL,
	})
	if err := yc.Connect(ctx); err != nil {
		return fmt.Errorf("yahoo connect: %w", err)
	}
	defer yc.Close(ctx)

	fmt.Printf("# pigskin-probe yahoo %s (composed key: %s)\n", leagueIDOrKey, leagueKey)
	fmt.Printf("# base_url=%s\n\n", cfg.Yahoo.BaseURL)

	section("wire.League (GET /league/{key})")
	if lg, err := yc.GetLeague(ctx, leagueKey); err != nil {
		fmt.Fprintf(os.Stderr, "!! GetLeague failed: %v\n", err)
	} else {
		printJSON(lg)
	}

	section("wire.LeagueSettings (GET /league/{key}/settings)")
	if settings, err := yc.GetLeagueSettings(ctx, leagueKey); err != nil {
		fmt.Fprintf(os.Stderr, "!! GetLeagueSettings failed: %v\n", err)
	} else {
		printJSON(settings)
	}

	section("wire.Teams (GET /league/{key}/teams)")
	if teams, err := yc.GetTeams(ctx, leagueKey); err != nil {
		fmt.Fprintf(os.Stderr, "!! GetTeams failed: %v\n", err)
	} else {
		printJSON(teams)
	}

	section("wire.Players — first page, 25 rows (GET /league/{key}/players;start=0;count=25;out=ranks,draft_analysis)")
	if players, err := yc.GetPlayers(ctx, leagueKey, wire.PlayerFilter{}, wire.Page{Start: 0, Count: 25}); err != nil {
		fmt.Fprintf(os.Stderr, "!! GetPlayers failed: %v\n", err)
	} else {
		fmt.Printf("# received %d players in first page\n", len(players))
		printJSON(players)
	}

	section("wire.DraftResults (GET /league/{key}/draftresults)")
	if picks, err := yc.GetDraftResults(ctx, leagueKey); err != nil {
		fmt.Fprintf(os.Stderr, "!! GetDraftResults failed: %v\n", err)
	} else {
		fmt.Printf("# received %d draft picks\n", len(picks))
		printJSON(picks)
	}

	fmt.Println()
	fmt.Println("# probe complete. Any '!!' lines above are endpoints that returned errors.")
	fmt.Println("# 403 'not authorized' typically means the authenticated user is not a")
	fmt.Println("# member of this league — try `task probe:yahoo LEAGUE=leagues` to list")
	fmt.Println("# which leagues your token can actually see.")
	return nil
}

// probeYahooLeagues lists the leagues the authenticated user belongs to,
// scoped to NFL. Useful when the specific-league probe hits 403s and you
// need to figure out which leagues your token can actually see.
func probeYahooLeagues(ctx context.Context, log *slog.Logger, cfg *CLIConfig) error {
	yc := wire.NewClient(log, wire.Config{
		ClientID:     cfg.Yahoo.ClientID,
		ClientSecret: cfg.Yahoo.ClientSecret,
		TokenPath:    cfg.Yahoo.TokenPath,
		RedirectURI:  cfg.Yahoo.RedirectURI,
		BaseURL:      cfg.Yahoo.BaseURL,
	})
	if err := yc.Connect(ctx); err != nil {
		return fmt.Errorf("yahoo connect: %w", err)
	}
	defer yc.Close(ctx)

	fmt.Println("# pigskin-probe yahoo leagues — leagues the authenticated user belongs to")
	fmt.Printf("# base_url=%s\n", cfg.Yahoo.BaseURL)

	section("GET /users;use_login=1/games;game_keys=nfl/leagues")
	raw, err := yc.GetUserLeaguesRaw(ctx)
	if err != nil {
		return fmt.Errorf("get user leagues: %w", err)
	}

	// Print as pretty JSON so the user can grep for "league_key" and
	// "league_id" fields to find the values that will actually resolve.
	var pretty any
	if err := json.Unmarshal(raw, &pretty); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	printJSON(pretty)

	fmt.Println()
	fmt.Println("# Look for `league_key` values in the output — those are what to")
	fmt.Println("# set as PIGSKIN_YAHOO_LEAGUE_ID (the numeric part after `nfl.l.`).")
	return nil
}

func section(title string) {
	sep := strings.Repeat("─", 72)
	fmt.Printf("\n%s\n# %s\n%s\n", sep, title, sep)
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "!! json encode: %v\n", err)
	}
}
