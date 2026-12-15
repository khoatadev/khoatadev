package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validJSON = `{
  "header": {"role": "dev", "location": "VN", "tagline": "t"},
  "specs": [{"key": "OS", "value": "x"}]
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
	if len(cfg.Specs) != 1 || cfg.Specs[0].Key != "OS" || cfg.Specs[0].Value != "x" {
		t.Errorf("specs not decoded: %+v", cfg.Specs)
	}
	if cfg.Header.Role != "dev" || cfg.Header.Location != "VN" || cfg.Header.Tagline != "t" {
		t.Errorf("header not decoded: %+v", cfg.Header)
	}
}

func TestParseHeaderNameKept(t *testing.T) {
	cfg, err := Parse([]byte(`{"username":"someone","header":{"name":"Custom"}}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Header.Name != "Custom" {
		t.Errorf("header.name = %q, want Custom", cfg.Header.Name)
	}
	cfg, err = Parse([]byte(`{"username":"someone"}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Header.Name != "SOMEONE" {
		t.Errorf("header.name default = %q, want SOMEONE", cfg.Header.Name)
	}
}

func TestParseInvalid(t *testing.T) {
	nine := strings.TrimSuffix(strings.Repeat(`{"key":"k","value":"v"},`, 9), ",")
	eight := strings.TrimSuffix(strings.Repeat(`{"key":"k","value":"v"},`, 8), ",")
	tests := []struct {
		name, json, want string
	}{
		{"malformed", `{`, "decode config"},
		{"unknown field", `{"bogus": 1}`, "decode config"},
		{"old banner key rejected", `{"banner":{"asciiLines":["x"]}}`, "decode config"},
		{"old neofetch key rejected", `{"neofetch":{"asciiLines":["x"]}}`, "decode config"},
		{"unknown header field", `{"header":{"motd":"x"}}`, "decode config"},
		{"unknown spec field", `{"specs":[{"key":"k","value":"v","x":1}]}`, "decode config"},
		{"too many specs", `{"specs":[` + nine + `]}`, "at most 8"},
		{"limit too high", `{"stats":{"topLanguagesLimit":9}}`, "topLanguagesLimit"},
		{"limit negative", `{"stats":{"topLanguagesLimit":-1}}`, "topLanguagesLimit"},
		{"blank spec key", `{"specs":[{"key":" ","value":"v"}]}`, "specs[0].key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
	if _, err := Parse([]byte(`{"specs":[` + eight + `]}`)); err != nil {
		t.Errorf("8 specs must be valid: %v", err)
	}
	if cfg, err := Parse([]byte(`{}`)); err != nil || len(cfg.Specs) != 0 {
		t.Errorf("0 specs must be valid: cfg=%+v err=%v", cfg, err)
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
