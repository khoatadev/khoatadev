// Command gen-profile generates the CRT-styled GitHub profile README assets.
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

	bannerPath := filepath.Join(*outDir, "assets", "banner.svg")
	if err := render.WriteBanner(bannerPath, cfg); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	neofetchPath := filepath.Join(*outDir, "assets", "neofetch.svg")
	if err := render.WriteNeofetch(neofetchPath, cfg, stats); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	snakePath := filepath.Join(*outDir, "assets", "snake.svg")
	if _, err := render.EnsureSnakePlaceholder(snakePath); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	readmePath := filepath.Join(*outDir, "README.md")
	if err := render.WriteREADME(readmePath, cfg); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "generated %s\ngenerated %s\ngenerated %s\n", bannerPath, neofetchPath, readmePath)
	return 0
}
