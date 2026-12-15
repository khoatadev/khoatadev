package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validJSON = `{
  "header": {"role": "dev", "location": "VN", "tagline": "t"},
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
	if cfg.Header.Name != "KHOATADEV" {
		t.Errorf("header.name default = %q, want upper(username)", cfg.Header.Name)
	}
	if cfg.Header.Role != "dev" || cfg.Header.Location != "VN" || cfg.Header.Tagline != "t" {
		t.Errorf("header not decoded: %+v", cfg.Header)
	}
}

func TestParseHeaderNameKept(t *testing.T) {
	cfg, err := Parse([]byte(`{"username":"someone","header":{"name":"Custom"},"neofetch":{"asciiLines":["b"]}}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Header.Name != "Custom" {
		t.Errorf("header.name = %q, want Custom", cfg.Header.Name)
	}
	cfg, err = Parse([]byte(`{"username":"someone","neofetch":{"asciiLines":["b"]}}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Header.Name != "SOMEONE" {
		t.Errorf("header.name default = %q, want SOMEONE", cfg.Header.Name)
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name, json, want string
	}{
		{"malformed", `{`, "decode config"},
		{"unknown field", `{"bogus": 1}`, "decode config"},
		{"old banner key rejected", `{"banner":{"asciiLines":["x"]},"neofetch":{"asciiLines":["x"]}}`, "decode config"},
		{"unknown header field", `{"header":{"motd":"x"},"neofetch":{"asciiLines":["x"]}}`, "decode config"},
		{"empty neofetch", `{"neofetch":{"asciiLines":[]}}`, "neofetch.asciiLines"},
		{"limit too high", `{"neofetch":{"asciiLines":["x"]},"stats":{"topLanguagesLimit":9}}`, "topLanguagesLimit"},
		{"limit negative", `{"neofetch":{"asciiLines":["x"]},"stats":{"topLanguagesLimit":-1}}`, "topLanguagesLimit"},
		{"blank field key", `{"neofetch":{"asciiLines":["x"],"fields":[{"key":" ","value":"v"}]}}`, "fields[0].key"},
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
