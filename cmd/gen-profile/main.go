// Command gen-profile generates the CRT-styled GitHub profile README assets.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/khoatadev/khoatadev/internal/config"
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
	_ = offline // consumed by live GitHub stats in a later task

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	if u := os.Getenv("GITHUB_USERNAME"); u != "" {
		cfg.Username = u
	}

	bannerPath := filepath.Join(*outDir, "assets", "banner.svg")
	if err := render.WriteBanner(bannerPath, cfg); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	readmePath := filepath.Join(*outDir, "README.md")
	if err := render.WriteREADME(readmePath, cfg); err != nil {
		fmt.Fprintf(stderr, "gen-profile: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "generated %s\ngenerated %s\n", bannerPath, readmePath)
	return 0
}
