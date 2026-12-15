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
	"time"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

func testConfig() *config.ProfileConfig {
	return &config.ProfileConfig{
		Username: "khoatadev",
		Header: config.Header{
			Name:     "KHOATADEV",
			Role:     `Tom & "Jerry" <b>'x'`,
			Location: "VN",
			Tagline:  "go, typescript <&> gentoo",
		},
		Specs: []config.Spec{
			{Key: "OS", Value: "Gentoo Linux"},
			{Key: "Stack", Value: "Go, TypeScript"},
		},
		Stats: config.Stats{TopLanguagesLimit: 5},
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

func forbiddenMarkup() []string {
	return []string{"<script", "http://fonts", "https://fonts", "<image", "@import", "@font-face", "scanline", "#33ff33", "#0b0f0c", "#ffb000", "#1f9d55"}
}

func TestStyleBlockHasPaletteAndLightMedia(t *testing.T) {
	style := styleBlock()
	for _, want := range []string{"@media (prefers-color-scheme: light)"} {
		if !strings.Contains(style, want) {
			t.Errorf("style block missing %q", want)
		}
	}
	for _, tok := range paletteTokens {
		if !strings.Contains(style, "."+tok.class+"{fill:"+tok.dark+"}") {
			t.Errorf("style block missing dark %s %s", tok.class, tok.dark)
		}
		if !strings.Contains(style, "."+tok.class+"{fill:"+tok.light+"}") {
			t.Errorf("style block missing light %s %s", tok.class, tok.light)
		}
	}
	if !strings.Contains(style, ".rule-line{stroke:#2a2a2a}") || !strings.Contains(style, ".rule-line{stroke:#d4d1ca}") {
		t.Errorf("style block missing rule stroke classes: %s", style)
	}
	assertValidXML(t, []byte("<root>"+style+"</root>"))
}

func TestPanelFrame(t *testing.T) {
	svg := panelOpen(120, "t") + panelClose()
	assertValidXML(t, []byte(svg))
	for _, want := range []string{`width="840"`, `height="120"`, `viewBox="0 0 840 120"`, `class="rule-line"`, `fill="#0d0d0d"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("panel missing %q", want)
		}
	}
	if strings.Contains(svg, "rx=") {
		t.Error("panel corners must be square (no rx)")
	}
}

func TestSvgTextAttributes(t *testing.T) {
	got := svgText(10, 20, tokAcc, textStyle{size: 11, weight: 700, spacing: 1.5, anchor: "end"}, `a<&>"`)
	for _, want := range []string{`class="acc"`, `fill="#ff5f1f"`, `font-size="11"`, `font-weight="700"`, `letter-spacing="1.5"`, `text-anchor="end"`, "a&lt;&amp;&gt;&quot;"} {
		if !strings.Contains(got, want) {
			t.Errorf("svgText missing %q in %s", want, got)
		}
	}
	plain := svgText(0, 0, tokFG, styleBody, "x")
	for _, bad := range []string{"font-weight", "letter-spacing", "text-anchor"} {
		if strings.Contains(plain, bad) {
			t.Errorf("plain text should not carry %q: %s", bad, plain)
		}
	}
}

func TestAdvanceHelpers(t *testing.T) {
	if got := textWidth("abcd", styleBody); got != 4*0.6*14 {
		t.Errorf("textWidth = %v", got)
	}
	if got := fitRunes(textWidth("abcd", styleLabel), styleLabel); got < 3 || got > 4 {
		t.Errorf("fitRunes = %d", got)
	}
	if fitRunes(-5, styleBody) != 0 {
		t.Error("fitRunes must clamp negative widths to 0")
	}
}

func TestHeaderValidXMLAndContent(t *testing.T) {
	svg := Header(testConfig(), github.OfflineFixture())
	assertValidXML(t, []byte(svg))
	for _, want := range []string{
		`width="840"`, "KHOATADEV", "VN / 2026", "UPDATED 2026-01-01", `text-anchor="end"`,
		`width="48" height="4"`, tokAcc.dark, tokBG.dark, tokFG.dark, tokMute.dark,
		"@media (prefers-color-scheme: light)", "&amp;", "&lt;b&gt;", "&lt;&amp;&gt;",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("header missing %q", want)
		}
	}
	for _, bad := range forbiddenMarkup() {
		if strings.Contains(svg, bad) {
			t.Errorf("header contains forbidden %q", bad)
		}
	}
}

func TestHeaderDefaultsNameFromUsername(t *testing.T) {
	cfg := testConfig()
	cfg.Header.Name = ""
	cfg.Username = "someone"
	if svg := Header(cfg, github.OfflineFixture()); !strings.Contains(svg, ">SOMEONE<") {
		t.Error("empty header.name should default to upper(username)")
	}
}

func TestHeaderLongTextTruncated(t *testing.T) {
	cfg := testConfig()
	cfg.Header.Name = strings.Repeat("N", 80)
	cfg.Header.Role = strings.Repeat("r", 500)
	cfg.Header.Tagline = strings.Repeat("t", 500)
	svg := Header(cfg, github.OfflineFixture())
	assertValidXML(t, []byte(svg))
	if strings.Contains(svg, strings.Repeat("r", 100)) || strings.Contains(svg, strings.Repeat("t", 100)) {
		t.Error("role/tagline were not truncated to the panel width")
	}
	if strings.Contains(svg, strings.Repeat("N", 30)) {
		t.Error("name was not truncated to leave room for the meta column")
	}
	if strings.Count(svg, "...") < 3 {
		t.Error("truncated text should end with ...")
	}
}

func TestHeaderEmptyRoleAndTaglineShrinksHeight(t *testing.T) {
	full := testConfig()
	empty := testConfig()
	empty.Header.Role, empty.Header.Tagline = "", ""
	fs, es := Header(full, github.OfflineFixture()), Header(empty, github.OfflineFixture())
	assertValidXML(t, []byte(es))
	if h1, h2 := svgHeight(t, fs), svgHeight(t, es); h2 >= h1 {
		t.Errorf("empty role+tagline height %d should be below %d", h2, h1)
	}
	if strings.Contains(es, `fill="#6b6b6b" font-size="14"`) {
		t.Error("tagline line should be omitted")
	}
}

func TestHeaderNilStatsAndLocation(t *testing.T) {
	cfg := testConfig()
	cfg.Header.Location = ""
	svg := Header(cfg, nil)
	assertValidXML(t, []byte(svg))
	if strings.Contains(svg, "UPDATED") {
		t.Error("no stats means no updated line")
	}
	svg = Header(cfg, github.OfflineFixture())
	if !strings.Contains(svg, ">2026<") {
		t.Error("empty location should render year only")
	}
}

func svgHeight(t *testing.T, svg string) int {
	t.Helper()
	var h int
	i := strings.Index(svg, ` height="`)
	if _, err := fmt.Sscanf(svg[i:], ` height="%d"`, &h); err != nil {
		t.Fatalf("cannot read height: %v", err)
	}
	return h
}

func TestREADMEHeaderFirstLeftAligned(t *testing.T) {
	md := README(testConfig())
	if !strings.HasPrefix(md, "![khoatadev profile](assets/header.svg)") {
		t.Errorf("README must start with the header embed:\n%s", md)
	}
	if strings.Contains(md, "<div") || strings.Contains(md, "banner") {
		t.Errorf("README must be left-aligned without banner:\n%s", md)
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "assets", "header.svg")
	if err := WriteHeader(p, testConfig(), github.OfflineFixture()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	assertValidXML(t, data)
	// Overwrite and make sure no temp files are left behind.
	if err := WriteHeader(p, testConfig(), github.OfflineFixture()); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("expected only header.svg, got %d entries", len(entries))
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

func TestFormatInt(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "0"}, {7, "7"}, {999, "999"}, {1000, "1,000"}, {1234, "1,234"},
		{12345, "12,345"}, {1234567, "1,234,567"}, {-1234, "-1,234"},
	}
	for _, tt := range tests {
		if got := formatInt(tt.in); got != tt.want {
			t.Errorf("formatInt(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBarFillWidth(t *testing.T) {
	tests := []struct {
		pct  float64
		want int
	}{{-5, 0}, {0, 0}, {25, 100}, {50, 200}, {100, 400}, {150, 400}}
	for _, tt := range tests {
		if got := barFillWidth(tt.pct, 400); got != tt.want {
			t.Errorf("barFillWidth(%v) = %d, want %d", tt.pct, got, tt.want)
		}
	}
	if bar := rectBar(0, 0, 100, 8, 0, tokFG); strings.Count(bar, "<rect") != 1 {
		t.Errorf("0%% bar should render the track only: %s", bar)
	}
}

func TestSheetValidXMLAndContent(t *testing.T) {
	cfg := testConfig()
	cfg.Specs = []config.Spec{
		{Key: `a<b>&"c"`, Value: `v<&>'"`},
		{Key: "Long", Value: strings.Repeat("v", 200)},
	}
	stats := github.OfflineFixture()
	svg := Sheet(cfg, stats)
	assertValidXML(t, []byte(svg))
	for _, want := range []string{
		`width="840"`, "01", "SPEC", "02", "STATS", "03", "LANGUAGES",
		"COMMITS", "STARS", "REPOS", "FOLLOWERS", "STREAK", "LONGEST",
		">1,234<", ">42.1<", `text-anchor="end"`, `font-size="28"`,
		tokAcc.dark, tokBG.dark, tokRule.dark, "@media (prefers-color-scheme: light)",
		"A&lt;B&gt;&amp;&quot;C&quot;", "v&lt;&amp;&gt;&apos;&quot;",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("sheet missing %q", want)
		}
	}
	for _, stat := range []string{fmt.Sprintf(">%dd<", stats.CurrentStreak), fmt.Sprintf(">%dd<", stats.LongestStreak)} {
		if !strings.Contains(svg, stat) {
			t.Errorf("sheet missing streak %q", stat)
		}
	}
	if strings.Contains(svg, strings.Repeat("v", 40)) {
		t.Error("long spec value was not truncated")
	}
	for _, bad := range append(forbiddenMarkup(), "░", "█", "Tux", "private") {
		if strings.Contains(svg, bad) {
			t.Errorf("sheet contains forbidden %q", bad)
		}
	}
}

func TestSheetLanguageBarsProportional(t *testing.T) {
	stats := github.OfflineFixture()
	stats.TopLanguages = []github.Language{{Name: "Go", Percent: 50}, {Name: "TS", Percent: 25}, {Name: "C", Percent: 0}}
	svg := Sheet(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	half, quarter := barFillWidth(50, sheetLangTrackW), barFillWidth(25, sheetLangTrackW)
	if !strings.Contains(svg, fmt.Sprintf(`width="%d" height="8" fill="%s"`, half, tokAcc.dark)) {
		t.Errorf("top language fill must be accent with width %d", half)
	}
	if !strings.Contains(svg, fmt.Sprintf(`width="%d" height="8" fill="%s"`, quarter, tokFG.dark)) {
		t.Errorf("second language fill must be fg with width %d", quarter)
	}
	if half != 2*quarter {
		t.Errorf("fills not proportional: %d vs %d", half, quarter)
	}
	if got := strings.Count(svg, fmt.Sprintf(`width="%d" height="8"`, sheetLangTrackW)); got != 3 {
		t.Errorf("want 3 full-width tracks, got %d", got)
	}
}

func TestSheetNoLanguagesNoSpecs(t *testing.T) {
	cfg := testConfig()
	cfg.Specs = nil
	stats := github.OfflineFixture()
	stats.TopLanguages = nil
	svg := Sheet(cfg, stats)
	assertValidXML(t, []byte(svg))
	if !strings.Contains(svg, ">no data<") {
		t.Error("empty languages should show 'no data'")
	}
	if !strings.Contains(svg, ">SPEC<") || !strings.Contains(svg, ">1,234<") {
		t.Error("layout must hold with 0 specs")
	}
	if strings.Contains(Sheet(cfg, nil), "NaN") {
		t.Error("nil stats must render cleanly")
	}
}

func TestSheetLargeNumbersFitCell(t *testing.T) {
	stats := github.OfflineFixture()
	stats.TotalCommits = 1234567
	svg := Sheet(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	if !strings.Contains(svg, ">1,234,567<") {
		t.Error("million-scale numbers must use thousands separators")
	}
	if w := textWidth("1,234,567", styleNumeral); w > sheetStatsColW {
		t.Errorf("numeral width %v exceeds cell %d", w, sheetStatsColW)
	}
}

func TestSheetHeightGrowsWithSpecsAndLanguages(t *testing.T) {
	small := testConfig()
	small.Specs = nil
	big := testConfig()
	big.Specs = make([]config.Spec, 8)
	for i := range big.Specs {
		big.Specs[i] = config.Spec{Key: "k", Value: "v"}
	}
	st := github.OfflineFixture()
	if h1, h2 := svgHeight(t, Sheet(small, st)), svgHeight(t, Sheet(big, st)); h2 <= h1 {
		t.Errorf("8 specs height %d should exceed 0 specs height %d", h2, h1)
	}
}

func TestSheetPrivacy(t *testing.T) {
	svg := Sheet(testConfig(), github.OfflineFixture())
	if strings.Contains(strings.ToLower(svg), "private") {
		t.Error("sheet must not mention private repositories")
	}
}

func TestREADMEEmbedsAllAssetsInOrder(t *testing.T) {
	md := README(testConfig())
	b := strings.Index(md, "](assets/header.svg)")
	n := strings.Index(md, "](assets/sheet.svg)")
	a := strings.Index(md, "](assets/activity.svg)")
	if b < 0 || n < 0 || a < 0 || !(b < n && n < a) {
		t.Errorf("assets missing or out of order (header=%d sheet=%d activity=%d)", b, n, a)
	}
	if strings.Contains(md, "snake") {
		t.Errorf("README must not reference the snake:\n%s", md)
	}
}

func TestGeneratedAssetsExactlyThree(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "..", "assets"))
	if err != nil {
		t.Skipf("assets/ not generated: %v", err)
	}
	if len(entries) != 3 {
		t.Errorf("assets/ must contain exactly header, sheet and activity SVGs, got %d entries", len(entries))
	}
}

func TestGeneratedAssetsValid(t *testing.T) {
	for _, name := range []string{"header.svg", "sheet.svg", "activity.svg"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "assets", name))
		if err != nil {
			t.Errorf("assets/%s missing: %v", name, err)
			continue
		}
		assertValidXML(t, data)
	}
}

// day builds a github.Day from an ISO date.
func day(t *testing.T, date string, n int) github.Day {
	t.Helper()
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		t.Fatal(err)
	}
	return github.Day{Date: d, Count: n}
}

// daysFrom returns consecutive days starting at start with the given counts.
func daysFrom(t *testing.T, start string, counts ...int) []github.Day {
	t.Helper()
	first := day(t, start, 0)
	out := make([]github.Day, len(counts))
	for i, c := range counts {
		out[i] = github.Day{Date: first.Date.AddDate(0, 0, i), Count: c}
	}
	return out
}

func TestQuartilesAndLevels(t *testing.T) {
	q := quartiles([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 0})
	if q != [3]int{2, 4, 6} {
		t.Fatalf("quartiles = %v, want [2 4 6]", q)
	}
	tests := []struct{ count, want int }{{0, 0}, {-1, 0}, {1, 1}, {2, 1}, {3, 2}, {4, 2}, {5, 3}, {6, 3}, {7, 4}, {100, 4}}
	for _, tt := range tests {
		if got := heatLevel(tt.count, q); got != tt.want {
			t.Errorf("heatLevel(%d) = %d, want %d", tt.count, got, tt.want)
		}
	}
	if q := quartiles([]int{0, 0}); q != [3]int{} {
		t.Errorf("all-zero quartiles = %v", q)
	}
	if q := quartiles([]int{5, 5, 5}); heatLevel(5, q) != 1 {
		t.Errorf("uniform counts should all sit in L1, bounds %v", q)
	}
}

func TestLayoutWeekdayPlacement(t *testing.T) {
	// 2026-01-04 is a Sunday; 2026-01-10 a Saturday; 2026-01-14 a Wednesday.
	days := daysFrom(t, "2026-01-04", 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1) // Sun 4th .. Wed 14th
	g := layoutActivity(days)
	if !g.filled[heatCols-2][0] || !g.filled[heatCols-2][6] {
		t.Error("first week should fill rows Sunday..Saturday in column 51")
	}
	last := days[len(days)-1]
	if last.Date.Weekday() != time.Wednesday {
		t.Fatalf("fixture sanity: last day is %s", last.Date.Weekday())
	}
	if !g.filled[heatCols-1][3] || g.filled[heatCols-1][4] {
		t.Error("last day must land in the last column on Wednesday's row")
	}
	if g.filled[0][0] {
		t.Error("cells before the first day must stay empty")
	}
}

func TestLayoutPartialFirstWeekAndClipping(t *testing.T) {
	// Starts on a Thursday: Sun..Wed of the first week stay empty.
	g := layoutActivity(daysFrom(t, "2025-12-25", 1, 1, 1))
	col := heatCols - 1
	if g.filled[col][0] || !g.filled[col][4] {
		t.Errorf("partial first week wrong: %v", g.filled[col])
	}
	// More than 53 weeks of data must never overflow the grid.
	long := make([]int, 400)
	for i := range long {
		long[i] = 1
	}
	g = layoutActivity(daysFrom(t, "2025-01-01", long...))
	if g.total >= 400 {
		t.Errorf("old days should be dropped from the 53-column grid, total %d", g.total)
	}
	fixture := layoutActivity(github.OfflineFixture().Days)
	for c := 0; c < heatCols; c++ {
		if !fixture.filled[c][0] && c != 0 {
			t.Errorf("fixture column %d unexpectedly empty", c)
		}
	}
}

func TestLayoutPeakAndTies(t *testing.T) {
	g := layoutActivity(daysFrom(t, "2026-01-04", 3, 9, 2, 9, 1))
	if !g.hasPeak || g.peak.Count != 9 || g.peak.Date.Format("2006-01-02") != "2026-01-07" {
		t.Errorf("peak must be the latest day on ties, got %+v", g.peak)
	}
	if g.total != 24 {
		t.Errorf("total = %d, want 24", g.total)
	}
}

func TestLayoutMonthLabels(t *testing.T) {
	g := layoutActivity(github.OfflineFixture().Days)
	if len(g.months) < 10 {
		t.Fatalf("expected about a year of month labels, got %v", g.months)
	}
	for i := 1; i < len(g.months); i++ {
		if g.months[i].col-g.months[i-1].col < heatMinMonthCols {
			t.Errorf("month labels too close: %v", g.months)
		}
	}
	if g.months[len(g.months)-1].name != "DEC" {
		t.Errorf("fixture ends on 2026-01-01, last labelled month should be DEC (week of 2025-12-28): %v", g.months)
	}
}

func TestActivityValidXMLAndContent(t *testing.T) {
	stats := github.OfflineFixture()
	svg := Activity(stats)
	assertValidXML(t, []byte(svg))
	g := layoutActivity(stats.Days)
	for _, want := range []string{
		`width="840"`, "04", "ACTIVITY \u2014 LAST 52 WEEKS", formatInt(g.total) + " CONTRIBUTIONS",
		">MON<", ">WED<", ">FRI<", ">LESS<", ">MORE<",
		fmt.Sprintf("PEAK %s \u00b7 %d", g.peak.Date.Format("2006-01-02"), g.peak.Count),
		`text-anchor="end"`, "@media (prefers-color-scheme: light)",
		"#1a1a1a", "#e4e1da", "#111111", ".l0{fill:", ".l4{fill:",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("activity missing %q", want)
		}
	}
	// Exactly one accent cell, sized as a grid cell; all other cells use the ramp.
	if got := strings.Count(svg, fmt.Sprintf(`width="11" height="11" fill="%s"`, tokAcc.dark)); got != 1 {
		t.Errorf("want exactly one accent peak cell, got %d", got)
	}
	for _, bad := range append(forbiddenMarkup(), "rx=", "private") {
		if strings.Contains(svg, bad) {
			t.Errorf("activity contains forbidden %q", bad)
		}
	}
}

func TestActivityEmptyAndAllZero(t *testing.T) {
	for name, stats := range map[string]*github.GitHubStats{
		"nil":      nil,
		"empty":    {},
		"all zero": {Days: daysFrom(t, "2026-01-01", 0, 0, 0, 0)},
	} {
		svg := Activity(stats)
		assertValidXML(t, []byte(svg))
		if !strings.Contains(svg, ">0 CONTRIBUTIONS<") {
			t.Errorf("%s: total must be 0", name)
		}
		if strings.Contains(svg, "PEAK") || strings.Contains(svg, "NaN") {
			t.Errorf("%s: no peak line expected", name)
		}
		if strings.Contains(svg, fmt.Sprintf(`width="11" height="11" fill="%s"`, tokAcc.dark)) {
			t.Errorf("%s: no accent cell expected", name)
		}
	}
	if got := strings.Count(Activity(nil), `class="l0" `); got < heatCols*heatRows {
		t.Errorf("empty data should render a full L0 grid, got %d L0 rects", got)
	}
}

func TestActivityPrivacy(t *testing.T) {
	svg := strings.ToLower(Activity(github.OfflineFixture()))
	for _, bad := range []string{"private", "repo"} {
		if strings.Contains(svg, bad) {
			t.Errorf("activity SVG must not contain %q", bad)
		}
	}
}

func TestWriteActivityAtomic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "assets", "activity.svg")
	if err := WriteActivity(p, github.OfflineFixture()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	assertValidXML(t, data)
}
