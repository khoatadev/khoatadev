// Package config loads and validates profile.config.json.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	defaultUsername          = "khoatadev"
	defaultTopLanguagesLimit = 5
	maxTopLanguagesLimit     = 8
)

// Field is a single key/value row in the neofetch card.
type Field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Banner configures assets/banner.svg.
type Banner struct {
	AsciiLines []string `json:"asciiLines"`
	Motd       string   `json:"motd"`
	Prompt     string   `json:"prompt"`
}

// Neofetch configures assets/neofetch.svg.
type Neofetch struct {
	Title      string   `json:"title"`
	AsciiLines []string `json:"asciiLines"`
	Fields     []Field  `json:"fields"`
}

// Stats configures GitHub stats aggregation.
type Stats struct {
	TopLanguagesLimit int      `json:"topLanguagesLimit"`
	ExcludeLanguages  []string `json:"excludeLanguages"`
}

// ProfileConfig is the root of profile.config.json.
type ProfileConfig struct {
	Username string   `json:"username"`
	Banner   Banner   `json:"banner"`
	Neofetch Neofetch `json:"neofetch"`
	Stats    Stats    `json:"stats"`
}

// Load reads, decodes, defaults and validates the config file at path.
func Load(path string) (*ProfileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(data)
}

// Parse decodes, defaults and validates config JSON.
func Parse(data []byte) (*ProfileConfig, error) {
	var cfg ProfileConfig
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func (c *ProfileConfig) applyDefaults() {
	if strings.TrimSpace(c.Username) == "" {
		c.Username = defaultUsername
	}
	if c.Stats.TopLanguagesLimit == 0 {
		c.Stats.TopLanguagesLimit = defaultTopLanguagesLimit
	}
}

// Validate checks required fields and ranges.
func (c *ProfileConfig) Validate() error {
	var errs []error
	if len(c.Banner.AsciiLines) == 0 {
		errs = append(errs, errors.New("banner.asciiLines must be non-empty"))
	}
	if len(c.Neofetch.AsciiLines) == 0 {
		errs = append(errs, errors.New("neofetch.asciiLines must be non-empty"))
	}
	for i, f := range c.Neofetch.Fields {
		if strings.TrimSpace(f.Key) == "" {
			errs = append(errs, fmt.Errorf("neofetch.fields[%d].key must be non-empty", i))
		}
	}
	if l := c.Stats.TopLanguagesLimit; l < 1 || l > maxTopLanguagesLimit {
		errs = append(errs, fmt.Errorf("stats.topLanguagesLimit must be within 1..%d, got %d", maxTopLanguagesLimit, l))
	}
	return errors.Join(errs...)
}
