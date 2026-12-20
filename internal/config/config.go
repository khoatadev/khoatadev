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
	maxSpecs                 = 8
)

// Spec is a single key/value row in the spec sheet.
type Spec struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Header configures the header row of assets/dashboard.svg.
type Header struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	Location string `json:"location"`
	Tagline  string `json:"tagline"`
}

// Stats configures GitHub stats aggregation.
type Stats struct {
	TopLanguagesLimit int      `json:"topLanguagesLimit"`
	ExcludeLanguages  []string `json:"excludeLanguages"`
}

// ProfileConfig is the root of profile.config.json.
type ProfileConfig struct {
	Username string `json:"username"`
	Header   Header `json:"header"`
	Specs    []Spec `json:"specs"`
	Stats    Stats  `json:"stats"`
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
	if strings.TrimSpace(c.Header.Name) == "" {
		c.Header.Name = strings.ToUpper(c.Username)
	}
	if c.Stats.TopLanguagesLimit == 0 {
		c.Stats.TopLanguagesLimit = defaultTopLanguagesLimit
	}
}

// Validate checks required fields and ranges.
func (c *ProfileConfig) Validate() error {
	var errs []error
	if len(c.Specs) > maxSpecs {
		errs = append(errs, fmt.Errorf("specs must have at most %d entries, got %d", maxSpecs, len(c.Specs)))
	}
	for i, sp := range c.Specs {
		if strings.TrimSpace(sp.Key) == "" {
			errs = append(errs, fmt.Errorf("specs[%d].key must be non-empty", i))
		}
	}
	if l := c.Stats.TopLanguagesLimit; l < 1 || l > maxTopLanguagesLimit {
		errs = append(errs, fmt.Errorf("stats.topLanguagesLimit must be within 1..%d, got %d", maxTopLanguagesLimit, l))
	}
	return errors.Join(errs...)
}
