package render

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

func testConfig() *config.ProfileConfig {
	return &config.ProfileConfig{
		Username: "khoatadev",
		Banner: config.Banner{
			AsciiLines: []string{`<_>&"'\/`, "| |"},
			Motd:       `Tom & "Jerry" <b>'x'`,
			Prompt:     "$",
		},
		Neofetch: config.Neofetch{AsciiLines: []string{"x"}},
		Stats:    config.Stats{TopLanguagesLimit: 5},
	}
}

func assertValidXML(t *testing.T, data []byte) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("invalid XML: %v", err)
		}
	}
}

func TestEscapeXML(t *testing.T) {
	got := escapeXML(`<>&"'`)
	want := "&lt;&gt;&amp;&quot;&apos;"
	if got != want {
		t.Fatalf("escapeXML = %q, want %q", got, want)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		max  int
		want string
	}{
		{"short", 10, "short"},
		{"exactly10!", 10, "exactly10!"},
		{"this is too long", 10, "this is..."},
		{"abcdef", 3, "abc"},
		{"ăâêôơư-xyz", 8, "ăâêôơ..."},
	}
	for _, tt := range tests {
		if got := truncate(tt.in, tt.max); got != tt.want {
			t.Errorf("truncate(%q,%d) = %q, want %q", tt.in, tt.max, got, tt.want)
		}
	}
}

func TestBannerValidXMLAndContent(t *testing.T) {
	svg := Banner(testConfig())
	assertValidXML(t, []byte(svg))
	for _, want := range []string{colorBackground, colorPhosphor, colorAmber, "scanlines", "&amp;", "&lt;b&gt;"} {
		if !strings.Contains(svg, want) {
			t.Errorf("banner missing %q", want)
		}
	}
	for _, bad := range []string{"<script", "http://fonts", "https://fonts", "<image", "@import"} {
		if strings.Contains(svg, bad) {
			t.Errorf("banner contains forbidden %q", bad)
		}
	}
}

func TestBannerLongMotdTruncated(t *testing.T) {
	cfg := testConfig()
	cfg.Banner.Motd = strings.Repeat("x", 500)
	svg := Banner(cfg)
	assertValidXML(t, []byte(svg))
	if strings.Contains(svg, strings.Repeat("x", 101)) {
		t.Error("motd was not truncated")
	}
	if !strings.Contains(svg, "...") {
		t.Error("truncated motd should end with ...")
	}
}

func TestBannerNoPrompt(t *testing.T) {
	cfg := testConfig()
	cfg.Banner.Prompt = ""
	assertValidXML(t, []byte(Banner(cfg)))
}

func TestREADMEEmbedsBanner(t *testing.T) {
	md := README(testConfig())
	if !strings.Contains(md, "](assets/banner.svg)") {
		t.Errorf("README missing banner embed:\n%s", md)
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "assets", "banner.svg")
	if err := WriteBanner(p, testConfig()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	assertValidXML(t, data)
	// Overwrite and make sure no temp files are left behind.
	if err := WriteBanner(p, testConfig()); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("expected only banner.svg, got %d entries", len(entries))
	}
}

func TestWriteAtomicFailureKeepsExisting(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "README.md")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755) //nolint:errcheck
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	if err := WriteREADME(p, testConfig()); err == nil {
		t.Fatal("expected write error")
	}
	got, _ := os.ReadFile(p)
	if string(got) != "old" {
		t.Errorf("existing file clobbered: %q", got)
	}
}

func TestGeneratedBannerAssetValid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "assets", "banner.svg"))
	if err != nil {
		t.Skipf("assets/banner.svg not generated: %v", err)
	}
	assertValidXML(t, data)
}

func TestTextBar(t *testing.T) {
	tests := []struct {
		pct  float64
		want string
	}{
		{0, "[░░░░░░░░░░]"},
		{42.1, "[████░░░░░░]"},
		{100, "[██████████]"},
		{150, "[██████████]"},
		{-5, "[░░░░░░░░░░]"},
	}
	for _, tt := range tests {
		if got := textBar(tt.pct, 10); got != tt.want {
			t.Errorf("textBar(%v) = %q, want %q", tt.pct, got, tt.want)
		}
	}
}

func TestNeofetchValidXMLAndContent(t *testing.T) {
	cfg := testConfig()
	cfg.Neofetch.Title = `a<b>&"c"`
	cfg.Neofetch.Fields = []config.Field{{Key: "OS", Value: strings.Repeat("v", 200)}}
	stats := github.OfflineFixture()
	svg := Neofetch(cfg, stats)
	assertValidXML(t, []byte(svg))
	for _, want := range []string{colorBackground, colorPhosphor, colorAmber, "scanlines", "[████", "42.1%", "&lt;b&gt;", "1234", "Streak"} {
		if !strings.Contains(svg, want) {
			t.Errorf("neofetch missing %q", want)
		}
	}
	if strings.Contains(svg, strings.Repeat("v", 60)) {
		t.Error("long field value was not truncated")
	}
	for _, bad := range []string{"<script", "<image", "@import", "http://fonts", "https://fonts"} {
		if strings.Contains(svg, bad) {
			t.Errorf("neofetch contains forbidden %q", bad)
		}
	}
}

func TestNeofetchNoLanguages(t *testing.T) {
	stats := github.OfflineFixture()
	stats.TopLanguages = nil
	svg := Neofetch(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	if strings.Contains(svg, "Top Languages") {
		t.Error("language section should be omitted when there are none")
	}
}

func TestNeofetchPrivacyAndLayout(t *testing.T) {
	svg := Neofetch(testConfig(), github.OfflineFixture())
	var w int
	if _, err := fmt.Sscanf(svg[strings.Index(svg, `width="`):], `width="%d"`, &w); err != nil || w <= 0 {
		t.Fatalf("cannot read width: %v", err)
	}
	if strings.Contains(svg, "private") {
		t.Error("neofetch must not mention private repositories")
	}
}

func TestREADMEEmbedsNeofetch(t *testing.T) {
	md := README(testConfig())
	if strings.Index(md, "](assets/banner.svg)") > strings.Index(md, "](assets/neofetch.svg)") || !strings.Contains(md, "](assets/neofetch.svg)") {
		t.Errorf("README must embed banner then neofetch:\n%s", md)
	}
}

func TestREADMEEmbedsAllAssetsInOrder(t *testing.T) {
	md := README(testConfig())
	b := strings.Index(md, "](assets/banner.svg)")
	n := strings.Index(md, "](assets/neofetch.svg)")
	s := strings.Index(md, "](assets/snake.svg)")
	if b < 0 || n < 0 || s < 0 || !(b < n && n < s) {
		t.Errorf("assets missing or out of order (banner=%d neofetch=%d snake=%d)", b, n, s)
	}
}

func TestSnakePlaceholderValidAndSelfContained(t *testing.T) {
	svg := SnakePlaceholder()
	assertValidXML(t, []byte(svg))
	for _, bad := range []string{"<script", "http://fonts", "<image", "@import"} {
		if strings.Contains(svg, bad) {
			t.Errorf("placeholder contains %q", bad)
		}
	}
}

func TestEnsureSnakePlaceholderDoesNotOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "assets", "snake.svg")
	created, err := EnsureSnakePlaceholder(p)
	if err != nil || !created {
		t.Fatalf("first call: created=%v err=%v", created, err)
	}
	if err := os.WriteFile(p, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	created, err = EnsureSnakePlaceholder(p)
	if err != nil || created {
		t.Fatalf("second call: created=%v err=%v", created, err)
	}
	if got, _ := os.ReadFile(p); string(got) != "<svg/>" {
		t.Errorf("existing snake overwritten: %q", got)
	}
}

func TestGeneratedAssetsValid(t *testing.T) {
	for _, name := range []string{"banner.svg", "neofetch.svg", "snake.svg"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "assets", name))
		if err != nil {
			t.Errorf("assets/%s missing: %v", name, err)
			continue
		}
		assertValidXML(t, data)
	}
}
