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
	return []string{"<script", "<foreignObject", "<animate", "http://fonts", "https://fonts", "<image", "@import", "@font-face", "scanline", "#33ff33", "#0b0f0c", "#ffb000", "#1f9d55"}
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

func TestREADMEDashboardFirstLeftAligned(t *testing.T) {
	md := README(testConfig())
	if !strings.HasPrefix(md, "![khoatadev dashboard](assets/dashboard.svg)") {
		t.Errorf("README must start with the dashboard embed:\n%s", md)
	}
	if strings.Contains(md, "<div") || strings.Contains(md, "banner") || strings.Contains(md, "header.svg") || strings.Contains(md, "sheet.svg") {
		t.Errorf("README must be left-aligned without banner, header or sheet:\n%s", md)
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "assets", "dashboard.svg")
	if err := WriteDashboard(p, testConfig(), github.OfflineFixture()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	assertValidXML(t, data)
	// Overwrite and make sure no temp files are left behind.
	if err := WriteDashboard(p, testConfig(), github.OfflineFixture()); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("expected only dashboard.svg, got %d entries", len(entries))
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

func TestREADMEEmbedsAllAssetsInOrder(t *testing.T) {
	md := README(testConfig())
	want := "![khoatadev dashboard](assets/dashboard.svg)\n\n![khoatadev activity](assets/activity.svg)\n"
	if md != want {
		t.Errorf("README = %q, want %q", md, want)
	}
	d := strings.Index(md, "](assets/dashboard.svg)")
	a := strings.Index(md, "](assets/activity.svg)")
	if d < 0 || a < 0 || !(d < a) {
		t.Errorf("assets missing or out of order (dashboard=%d activity=%d)", d, a)
	}
	if got := strings.Count(md, "!["); got != 2 {
		t.Errorf("README must embed exactly 2 images, got %d", got)
	}
	for _, bad := range []string{"sheet.svg", "header.svg", "snake"} {
		if strings.Contains(md, bad) {
			t.Errorf("README must not reference %s:\n%s", bad, md)
		}
	}
}

func TestGeneratedAssetsExactlyTwo(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "..", "assets"))
	if err != nil {
		t.Skipf("assets/ not generated: %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != "activity.svg,dashboard.svg" {
		t.Errorf("assets/ must contain exactly dashboard and activity SVGs, got %v", names)
	}
}

func TestGeneratedAssetsValid(t *testing.T) {
	for _, name := range []string{"dashboard.svg", "activity.svg"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "assets", name))
		if err != nil {
			t.Errorf("assets/%s missing: %v", name, err)
			continue
		}
		assertValidXML(t, data)
		svg := string(data)
		for _, want := range []string{"@media (prefers-color-scheme: light)", "@media (prefers-reduced-motion: reduce)"} {
			if !strings.Contains(svg, want) {
				t.Errorf("assets/%s missing %q", name, want)
			}
		}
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
	if n := stats.Days[len(stats.Days)-1].Count; n != 0 {
		t.Fatalf("fixture sanity: today count = %d, want 0", n)
	}
	svg := Activity(stats)
	assertValidXML(t, []byte(svg))
	g := layoutActivity(stats.Days)
	peakDot := fmt.Sprintf(`<g filter="url(#glow)"><circle cx="%s" cy="%s" r="4.6" class="ember lit"`,
		fnum(heatGridX+float64(g.peakCol)*heatPitch+heatPitch/2),
		fnum(heatGridY+float64(g.peakRow)*heatPitch+heatPitch/2))
	todayRing := fmt.Sprintf(`<circle cx="%s" cy="%s" r="4" fill="none" stroke-width="1.2" class="acc-s blink" stroke="%s"/>`,
		fnum(heatGridX+float64(g.todayCol)*heatPitch+heatPitch/2),
		fnum(heatGridY+float64(g.todayRow)*heatPitch+heatPitch/2),
		cAcc.dark)
	for _, want := range []string{
		`width="840" height="256" viewBox="0 0 840 256"`, "<title>contribution activity</title>",
		"@media (prefers-color-scheme: light)", "@media (prefers-reduced-motion: reduce)",
		`<clipPath id="frame">`, `fill="url(#grid)"`,
		`<rect x="24" y="24" width="792" height="208" rx="20"`,
		">ACTIVITY · LAST 52 WEEKS<", ">" + formatInt(g.total) + " CONTRIBUTIONS<",
		">MON<", ">WED<", ">FRI<", ">LESS<", ">MORE<",
		`<g filter="url(#glow)"><circle cx="48" cy="210" r="3.5" class="ember"`,
		fmt.Sprintf("PEAK %s · %d", g.peak.Date.Format("2006-01-02"), g.peak.Count),
		`text-anchor="end"`,
		peakDot,
		todayRing,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("activity missing %q", want)
		}
	}
	if got := strings.Count(svg, `r="4.6" class="ember lit"`); got != 1 {
		t.Errorf("want exactly one ember peak dot, got %d", got)
	}
	// Columns >= 51 must be omitted from rendered month labels.
	// Ending on Sunday 2026-02-01 puts FEB 2026 at col 52 in g.months, skipped in SVG.
	febDays := daysFrom(t, "2026-02-01", 1)
	if febG := layoutActivity(febDays); len(febG.months) == 0 || febG.months[len(febG.months)-1].col != 52 || febG.months[len(febG.months)-1].name != "FEB" {
		t.Fatalf("sanity: expected FEB at col 52, got %v", febG.months)
	}
	febSVG := Activity(&github.GitHubStats{Days: febDays})
	for _, col := range []int{51, 52} {
		if bad := fmt.Sprintf(`<text x="%s" y="%s"`, fnum(heatGridX+float64(col)*heatPitch), fnum(heatMonthY)); strings.Contains(febSVG, bad) {
			t.Errorf("month label at col %d must be skipped (found %s)", col, bad)
		}
	}
	for _, tok := range cosmicHeatRamp {
		want := fmt.Sprintf(`r="4.2" class="%s"`, tok.class)
		if !strings.Contains(svg, want) {
			t.Errorf("activity legend missing %q", want)
		}
	}
	if len(svg) >= 80*1024 {
		t.Errorf("activity size %d bytes exceeds 80 KB target", len(svg))
	}
	for _, bad := range append(forbiddenMarkup(), "private") {
		if strings.Contains(svg, bad) {
			t.Errorf("activity contains forbidden %q", bad)
		}
	}
}

func TestActivityTodayAndPeakPrecedence(t *testing.T) {
	tests := []struct {
		name     string
		counts   []int
		wantSub  []string
		forbid   []string
		wantPeak string
	}{
		{
			name:   "today count positive non-peak",
			counts: []int{2, 9, 3}, // Sun 2, Mon 9 (peak), Tue 3 (today)
			wantSub: []string{
				`r="4.6" class="acc blink"`,
				`r="4.6" class="ember lit"`,
			},
			forbid:   []string{`class="acc-s blink"`},
			wantPeak: "PEAK 2026-01-05 · 9",
		},
		{
			name:   "today count zero non-peak",
			counts: []int{2, 9, 0},
			wantSub: []string{
				`r="4" fill="none" stroke-width="1.2" class="acc-s blink"`,
				`r="4.6" class="ember lit"`,
			},
			forbid:   []string{`class="acc blink"`},
			wantPeak: "PEAK 2026-01-05 · 9",
		},
		{
			name:   "today ties peak wins over today",
			counts: []int{9, 2, 9},
			wantSub: []string{
				`r="4.6" class="ember lit"`,
			},
			forbid:   []string{`class="acc blink"`, `class="acc-s blink"`},
			wantPeak: "PEAK 2026-01-06 · 9",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svg := Activity(&github.GitHubStats{Days: daysFrom(t, "2026-01-04", tt.counts...)})
			assertValidXML(t, []byte(svg))
			if !strings.Contains(svg, tt.wantPeak) {
				t.Errorf("missing %q", tt.wantPeak)
			}
			for _, sub := range tt.wantSub {
				if !strings.Contains(svg, sub) {
					t.Errorf("missing %q", sub)
				}
			}
			for _, bad := range tt.forbid {
				if strings.Contains(svg, bad) {
					t.Errorf("unexpected %q", bad)
				}
			}
			if !strings.Contains(svg, `<g filter="url(#glow)"><circle`) {
				t.Error("expected glow wrapper on peak/today dot")
			}
		})
	}
}

func TestActivityEmptyAndAllZero(t *testing.T) {
	for name, stats := range map[string]*github.GitHubStats{
		"nil":   nil,
		"empty": {},
	} {
		svg := Activity(stats)
		assertValidXML(t, []byte(svg))
		if !strings.Contains(svg, ">0 CONTRIBUTIONS<") {
			t.Errorf("%s: total must be 0", name)
		}
		for _, bad := range []string{"PEAK", "NaN", `class="ember`, `class="acc`, `class="acc-s`} {
			if strings.Contains(svg, bad) {
				t.Errorf("%s: unexpected %q", name, bad)
			}
		}
		if got := strings.Count(svg, `r="4.6" class="dim"`); got < heatCols*heatRows {
			t.Errorf("%s: expected full dim grid (%d), got %d", name, heatCols*heatRows, got)
		}
	}

	allZero := Activity(&github.GitHubStats{Days: daysFrom(t, "2026-01-01", 0, 0, 0, 0)})
	assertValidXML(t, []byte(allZero))
	if !strings.Contains(allZero, ">0 CONTRIBUTIONS<") {
		t.Error("all zero: total must be 0")
	}
	for _, bad := range []string{"PEAK", "NaN", `class="ember`} {
		if strings.Contains(allZero, bad) {
			t.Errorf("all zero: unexpected %q", bad)
		}
	}
	if got := strings.Count(allZero, `r="4.6" class="dim"`); got != 3 {
		t.Errorf("all zero: expected 3 dim dots, got %d", got)
	}
	if got := strings.Count(allZero, `r="4" fill="none" stroke-width="1.2" class="acc-s blink"`); got != 1 {
		t.Errorf("all zero: expected 1 today ice ring, got %d", got)
	}
}

func TestActivityPrivacy(t *testing.T) {
	svg := strings.ToLower(Activity(github.OfflineFixture()))
	for _, bad := range []string{"private", "repo", "github.com/", "https://"} {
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
