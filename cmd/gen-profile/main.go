// Command gen-profile generates the GitHub profile README assets.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
	"github.com/khoatadev/khoatadev/internal/render"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gen-profile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", "profile.config.json", "path to profile config")
	outDir := fs.String("out-dir", ".", "output directory for README.md and assets/")
	offline := fs.Bool("offline", false, "use deterministic sample data, no network")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	if u := os.Getenv("GITHUB_USERNAME"); u != "" {
		cfg.Username = u
	}

	// Fetch stats before writing anything so failures never clobber assets.
	var stats *github.GitHubStats
	if *offline {
		stats = github.OfflineFixture()
	} else {
		token, err := github.ResolveToken(os.Getenv)
		if err != nil {
			fmt.Fprintf(stderr, "gen-profile: %v\n", err)
			return 1
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		stats, err = github.NewClient(token).Fetch(ctx, github.Options{
			Username:         cfg.Username,
			TopLanguages:     cfg.Stats.TopLanguagesLimit,
			ExcludeLanguages: cfg.Stats.ExcludeLanguages,
		})
		if err != nil {
			fmt.Fprintf(stderr, "gen-profile: %v\n", err)
			return 1
		}
	}

	dashboardPath := filepath.Join(*outDir, "assets", "dashboard.svg")
	if err := render.WriteDashboard(dashboardPath, cfg, stats); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	sheetPath := filepath.Join(*outDir, "assets", "sheet.svg")
	if err := render.WriteSheet(sheetPath, cfg, stats); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	activityPath := filepath.Join(*outDir, "assets", "activity.svg")
	if err := render.WriteActivity(activityPath, stats); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	readmePath := filepath.Join(*outDir, "README.md")
	if err := render.WriteREADME(readmePath, cfg); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "generated %s\ngenerated %s\ngenerated %s\ngenerated %s\n",
		dashboardPath, sheetPath, activityPath, readmePath)
	return 0
}
