package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validJSON = `{
  "banner": {"asciiLines": ["a"], "motd": "hi", "prompt": "$"},
  "neofetch": {"title": "t", "asciiLines": ["b"], "fields": [{"key": "OS", "value": "x"}]}
}`

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Username != "khoatadev" {
		t.Errorf("username default = %q", cfg.Username)
	}
	if cfg.Stats.TopLanguagesLimit != 5 {
		t.Errorf("limit default = %d", cfg.Stats.TopLanguagesLimit)
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name, json, want string
	}{
		{"malformed", `{`, "decode config"},
		{"unknown field", `{"bogus": 1}`, "decode config"},
		{"empty banner", `{"banner":{"asciiLines":[]},"neofetch":{"asciiLines":["x"]}}`, "banner.asciiLines"},
		{"empty neofetch", `{"banner":{"asciiLines":["x"]},"neofetch":{"asciiLines":[]}}`, "neofetch.asciiLines"},
		{"limit too high", `{"banner":{"asciiLines":["x"]},"neofetch":{"asciiLines":["x"]},"stats":{"topLanguagesLimit":9}}`, "topLanguagesLimit"},
		{"limit negative", `{"banner":{"asciiLines":["x"]},"neofetch":{"asciiLines":["x"]},"stats":{"topLanguagesLimit":-1}}`, "topLanguagesLimit"},
		{"blank field key", `{"banner":{"asciiLines":["x"]},"neofetch":{"asciiLines":["x"],"fields":[{"key":" ","value":"v"}]}}`, "fields[0].key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(validJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func TestRepoConfigIsValid(t *testing.T) {
	if _, err := Load(filepath.Join("..", "..", "profile.config.json")); err != nil {
		t.Fatalf("repo profile.config.json: %v", err)
	}
}
