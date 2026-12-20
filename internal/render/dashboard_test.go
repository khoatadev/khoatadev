package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

func TestDashboardValidXMLAndContent(t *testing.T) {
	stats := github.OfflineFixture()
	if n := stats.Days[len(stats.Days)-1].Count; n != 0 {
		t.Fatalf("fixture sanity: today count = %d, want 0", n)
	}
	svg := Dashboard(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	for _, want := range []string{
		`width="840" height="604" viewBox="0 0 840 604"`, "<title>khoatadev dashboard</title>",
		"@media (prefers-color-scheme: light)", "@media (prefers-reduced-motion: reduce)",
		`<clipPath id="frame">`, `fill="url(#grid)"`,
		">KHOATADEV<", `font-size="15" font-weight="700"`,
		"Tom &amp; &quot;Jerry&quot; &lt;b&gt;&apos;x&apos; · go, typescript &lt;&amp;&gt; gentoo",
		">UPDATED THU / 01.01.2026 · VN<", `text-anchor="end"`,
		`<rect x="24" y="96" width="378" height="196" rx="20"`,
		">COMMITS<", ">LAST 12 MONTHS<", `<g class="fg halo" fill="#eef3fb">`,
		">STREAK 7D · AT RISK TODAY<", ">30D AGO<", ">TODAY<",
		">WEEK<", ">2026<", ">/52<", ">51 weeks left in 2026<",
		">THIS WEEK<", ">16 TOTAL<",
		">STARS<", ">TOTAL<", ">REPOS<", ">OWNED<", ">FOLLOWERS<", ">LONGEST<", ">DAYS<",
		">SPECS<", ">OS<", ">Gentoo Linux<",
		">LANGUAGES<", ">TOP 5<", ">Go<", ">42.1%<",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
	if len(svg) >= 120*1024 {
		t.Errorf("dashboard size %d bytes exceeds 120 KB target", len(svg))
	}
	// LED 01.01 date right-aligned to 816 at top 22 (width 125 -> x 691).
	if !strings.Contains(svg, led(691, 22, "01.01", 5, 1.9, cFG, "")) {
		t.Error("header LED date missing or misplaced")
	}
	if !strings.Contains(svg, led(44, 140, "1234", 9, 3.4, cFG, "halo")) {
		t.Error("hero LED commits missing or misplaced")
	}
	for _, bad := range []string{"<script", "<foreignObject", "<animate", "<image", "@import", "@font-face", "http://fonts", "https://"} {
		if strings.Contains(svg, bad) {
			t.Errorf("dashboard contains forbidden %q", bad)
		}
	}
}

func TestDashboardLiveLineStates(t *testing.T) {
	tests := []struct {
		name       string
		streak     int
		todayCount int
		msg        string
		dot        string
	}{
		{"live", 7, 3, "STREAK 7D · 210 ACTIVE DAYS", `<g filter="url(#glow)"><circle cx="48" cy="228" r="3.5" class="acc blink"`},
		{"at risk", 7, 0, "STREAK 7D · AT RISK TODAY", `<g filter="url(#glow)"><circle cx="48" cy="228" r="3.5" class="ember blink"`},
		{"none", 0, 0, "NO ACTIVE STREAK · 210 ACTIVE DAYS", `<circle cx="48" cy="228" r="3.5" class="dim" `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := github.OfflineFixture()
			stats.CurrentStreak = tt.streak
			stats.Days[len(stats.Days)-1].Count = tt.todayCount
			svg := Dashboard(testConfig(), stats)
			assertValidXML(t, []byte(svg))
			if !strings.Contains(svg, ">"+tt.msg+"<") {
				t.Errorf("live line missing %q", tt.msg)
			}
			if !strings.Contains(svg, tt.dot) {
				t.Errorf("live dot missing %q", tt.dot)
			}
			// Today's (index 29) dot in the 30-day row shares the live color.
			today := fmt.Sprintf(`<circle cx="%s" cy="258" r="3" class="%s`, fnum(47+29*11.2), strings.Fields(tt.dot[strings.Index(tt.dot, `class="`)+7:])[0])
			if !strings.Contains(svg, today) {
				t.Errorf("today dot missing %q", today)
			}
		})
	}
}

func TestDashboardLast30Days(t *testing.T) {
	stats := github.OfflineFixture()
	counts, ok := lastDays(stats.Days, 30)
	if !ok || len(counts) != 30 {
		t.Fatalf("lastDays = %v, %v", counts, ok)
	}
	svg := Dashboard(testConfig(), stats)
	if got := strings.Count(svg, `cy="258" r="3"`); got != 30 {
		t.Errorf("want 30 dots in the 30-day row, got %d", got)
	}
	for i, n := range counts[:29] {
		tok := cDim
		if n > 0 {
			tok = cFG
		}
		if want := dotCircle(47+float64(i)*11.2, 258, 3, tok, "lit", 300+25*i); !strings.Contains(svg, want) {
			t.Errorf("day %d: missing %s", i, want)
		}
	}
	// Missing dates count 0: a gap before the last day reads as 0.
	gap := daysFrom(t, "2026-01-01", 5)
	gap = append([]github.Day{day(t, "2025-12-25", 4)}, gap...)
	c, _ := lastDays(gap, 30)
	if c[29] != 5 || c[22] != 4 || c[28] != 0 {
		t.Errorf("lastDays with gap = %v", c)
	}
}

func TestDashboardNilAndEmpty(t *testing.T) {
	for name, stats := range map[string]*github.GitHubStats{"nil": nil, "empty": {}} {
		svg := Dashboard(testConfig(), stats)
		assertValidXML(t, []byte(svg))
		if !strings.Contains(svg, led(816-ledWidth("--.--", 5), 22, "--.--", 5, 1.9, cFG, "")) {
			t.Errorf("%s: header LED must read --.--", name)
		}
		if strings.Contains(svg, "UPDATED") || !strings.Contains(svg, ">VN<") {
			t.Errorf("%s: label must be the location only", name)
		}
		if !strings.Contains(svg, ">NO ACTIVE STREAK · 0 ACTIVE DAYS<") {
			t.Errorf("%s: live line must show no streak", name)
		}
		// The globe satellites always blink in ice; check the cards only.
		cards := withoutGlobe(t, svg)
		if strings.Contains(cards, ` blink"`) {
			t.Errorf("%s: nothing should blink", name)
		}
		if strings.Contains(cards, `class="acc `) || strings.Contains(cards, `class="ember `) || strings.Contains(svg, "NaN") {
			t.Errorf("%s: no today highlight expected", name)
		}
		if got := strings.Count(svg, `cy="258" r="3" class="dim lit"`); got != 30 {
			t.Errorf("%s: want 30 dim dots, got %d", name, got)
		}
	}
	cfg := testConfig()
	cfg.Header.Location = ""
	if svg := Dashboard(cfg, nil); strings.Contains(svg, "UPDATED") || strings.Contains(svg, `y="76"`) {
		t.Error("no stats and no location: label must be omitted")
	}
	if svg := Dashboard(cfg, github.OfflineFixture()); !strings.Contains(svg, ">UPDATED THU / 01.01.2026<") {
		t.Error("empty location must omit the location part")
	}
}

func TestDashboardEmptyDaysWithStreak(t *testing.T) {
	stats := github.OfflineFixture()
	stats.Days = nil
	svg := Dashboard(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	if got := strings.Count(svg, `cy="258" r="3" class="dim lit"`); got != 30 {
		t.Errorf("empty days: want 30 dim dots, got %d", got)
	}
}

func TestDashboardNameAndSubtitle(t *testing.T) {
	cfg := testConfig()
	cfg.Header.Name = ""
	cfg.Username = "someone"
	if svg := Dashboard(cfg, github.OfflineFixture()); !strings.Contains(svg, ">SOMEONE<") {
		t.Error("empty header.name should default to upper(username)")
	}
	cfg = testConfig()
	cfg.Header.Role = ""
	cfg.Header.Tagline = "only tagline"
	if svg := Dashboard(cfg, github.OfflineFixture()); !strings.Contains(svg, ">only tagline<") {
		t.Error("empty role must be skipped without a separator")
	}
	cfg.Header.Tagline = ""
	if svg := Dashboard(cfg, github.OfflineFixture()); strings.Contains(svg, `y="68"`) {
		t.Error("empty role and tagline must omit the subtitle")
	}
}

func TestDashboardLongTextTruncated(t *testing.T) {
	cfg := testConfig()
	cfg.Header.Name = strings.Repeat("N", 120)
	cfg.Header.Role = strings.Repeat("r", 300)
	cfg.Header.Tagline = strings.Repeat("t", 300)
	cfg.Header.Location = strings.Repeat("L", 200)
	svg := Dashboard(cfg, github.OfflineFixture())
	assertValidXML(t, []byte(svg))
	if strings.Count(svg, "...") < 3 {
		t.Error("name, subtitle and label should be truncated with ...")
	}
	label := "UPDATED THU / 01.01.2026 · " + strings.Repeat("L", 200)
	label = truncate(label, cLabelStyle.fit(headerLabelMax))
	rightLeft := 816 - cLabelStyle.width(label)
	name := truncate(strings.Repeat("N", 120), headerNameStyle.fit(rightLeft-24-24))
	if !strings.Contains(svg, ">"+name+"<") || 24+headerNameStyle.width(name) > rightLeft-24 {
		t.Errorf("name not truncated to fit before the right block")
	}
	sub := truncate(strings.Repeat("r", 300)+" · "+strings.Repeat("t", 300), headerSubStyle.fit(rightLeft-24-24))
	if !strings.Contains(svg, ">"+sub+"<") || 24+headerSubStyle.width(sub) > rightLeft-24 {
		t.Errorf("subtitle not truncated to fit before the right block")
	}
}

func TestDashboardHugeCommitsCompact(t *testing.T) {
	stats := github.OfflineFixture()
	stats.TotalCommits = 1234567
	svg := Dashboard(testConfig(), stats)
	if !strings.Contains(svg, led(44, 140, "1.2M", 9, 3.4, cFG, "halo")) {
		t.Error("million-scale commits must render compact 1.2M")
	}
	if w := ledWidth("999999", 9); 44+w > 382 {
		t.Errorf("6-char hero LED width %v overflows the card", w)
	}
}

func TestDashboardPrivacy(t *testing.T) {
	svg := strings.ToLower(Dashboard(testConfig(), github.OfflineFixture()))
	for _, bad := range []string{"private", "github.com/", "http://fonts", "https://"} {
		if strings.Contains(svg, bad) {
			t.Errorf("dashboard must not contain %q", bad)
		}
	}
}

func TestDashboardWeekCard(t *testing.T) {
	cases := []struct {
		date string
		want int
	}{
		{"2026-01-01", 1},  // yearDay 1
		{"2026-01-07", 1},  // yearDay 7
		{"2026-01-08", 2},  // yearDay 8
		{"2026-12-30", 52}, // yearDay 364
		{"2026-12-31", 52}, // yearDay 365
		{"2024-12-31", 52}, // leap yearDay 366
	}
	for _, tc := range cases {
		d, err := time.Parse(time.DateOnly, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if got := weekOfYear(d); got != tc.want {
			t.Errorf("weekOfYear(%s) = %d, want %d", tc.date, got, tc.want)
		}
	}

	sentences := []struct {
		week, year int
		want       string
	}{
		{1, 2026, "51 weeks left in 2026"},
		{51, 2026, "1 week left in 2026"},
		{52, 2026, "Last week of 2026"},
	}
	for _, tc := range sentences {
		if got := weekSentence(tc.week, tc.year); got != tc.want {
			t.Errorf("weekSentence(%d, %d) = %q, want %q", tc.week, tc.year, got, tc.want)
		}
	}

	// Render check for week 10: 9 past fg lit, 1 current acc blink+glow, 42 dim.
	stats := github.OfflineFixture()
	stats.FetchedAt = time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC) // yearDay 64 -> week 10
	svg := Dashboard(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	if !strings.Contains(svg, ">42 weeks left in 2026<") {
		t.Error("week 10 missing remaining-weeks sentence")
	}
	if !strings.Contains(svg, led(434, 138, "10", ledWeekPitch, ledWeekR, cFG, "")) {
		t.Error("week 10 LED missing")
	}
	if got := strings.Count(svg, `r="3.2" class="fg lit"`); got != 9 {
		t.Errorf("week 10 past fg lit dots = %d, want 9", got)
	}
	if got := strings.Count(svg, `r="3.2" class="acc blink"`); got != 1 {
		t.Errorf("week 10 current acc blink dot = %d, want 1", got)
	}
	if got := strings.Count(svg, `r="3.2" class="dim"`); got != 42 {
		t.Errorf("week 10 future dim dots = %d, want 42", got)
	}
	if !strings.Contains(svg, `<g filter="url(#glow)"><circle cx="`) {
		t.Error("current week dot must be wrapped in glow")
	}

	// Zero FetchedAt: -- LED, 52 dim dots, no year, no sentence.
	zero := Dashboard(testConfig(), &github.GitHubStats{})
	assertValidXML(t, []byte(zero))
	if !strings.Contains(zero, led(434, 138, "--", ledWeekPitch, ledWeekR, cFG, "")) {
		t.Error("zero FetchedAt WEEK LED must read --")
	}
	if got := strings.Count(zero, `r="3.2" class="dim"`); got != 52 {
		t.Errorf("zero FetchedAt want 52 dim dots, got %d", got)
	}
	if strings.Contains(zero, "left in") || strings.Contains(zero, "Last week of") {
		t.Error("zero FetchedAt must omit week sentence")
	}
	if strings.Contains(zero, `x="589" y="122"`) {
		t.Error("zero FetchedAt must omit year label")
	}
}

func TestDashboardThisWeekCard(t *testing.T) {
	// Fixture ends 2026-01-01 (Thursday): MO 8, TU 8, WE 0, TH 0, FR-SU future dim.
	fixture := github.OfflineFixture()
	counts, todayIdx, total := thisWeekCounts(fixture.Days)
	if counts != [7]int{8, 8, 0, 0, 0, 0, 0} || todayIdx != 3 || total != 16 {
		t.Fatalf("fixture thisWeekCounts = (%v, %d, %d), want ([8 8 0 0 0 0 0], 3, 16)", counts, todayIdx, total)
	}
	svg := Dashboard(testConfig(), fixture)
	if !strings.Contains(svg, ">16 TOTAL<") {
		t.Error("fixture THIS WEEK missing 16 TOTAL")
	}
	if got := strings.Count(svg, `r="2.8" class="fg lit"`); got != 20 {
		t.Errorf("fixture THIS WEEK fg lit dots = %d, want 20", got)
	}
	if got := strings.Count(svg, `r="2.8" class="dim"`); got != 50 {
		t.Errorf("fixture THIS WEEK dim dots = %d, want 50", got)
	}
	if !strings.Contains(svg, `class="acc" fill="#8ec5ff"`) || !strings.Contains(svg, ">TH<") {
		t.Error("fixture today label TH must be acc")
	}

	// Today > 0 lights acc dots; ceiling math: 1 of max 10 -> 1 dot, 10 of 10 -> 10 dots.
	s := github.OfflineFixture()
	s.Days = daysFrom(t, "2026-01-05", 1, 10) // Mon 1, Tue 10 (today = Tue)
	svg = Dashboard(testConfig(), s)
	if !strings.Contains(svg, ">11 TOTAL<") {
		t.Error("expected 11 TOTAL")
	}
	if got := strings.Count(svg, `r="2.8" class="fg lit"`); got != 1 {
		t.Errorf("count 1 of max 10 should light 1 fg dot, got %d", got)
	}
	if got := strings.Count(svg, `r="2.8" class="acc lit"`); got != 10 {
		t.Errorf("today count 10 of max 10 should light 10 acc dots, got %d", got)
	}

	// Future days after today must be ignored and stay dim.
	future := github.OfflineFixture()
	future.Days = daysFrom(t, "2026-01-05", 2, 0) // Mon 2, Tue 0
	fc, fi, ft := thisWeekCounts(future.Days)
	if fc != [7]int{2, 0, 0, 0, 0, 0, 0} || fi != 1 || ft != 2 {
		t.Errorf("future thisWeekCounts = (%v, %d, %d)", fc, fi, ft)
	}

	// All zero days: max >= 1, 0 lit dots, 0 TOTAL.
	zeros := github.OfflineFixture()
	zeros.Days = daysFrom(t, "2026-01-05", 0, 0, 0)
	svg = Dashboard(testConfig(), zeros)
	if !strings.Contains(svg, ">0 TOTAL<") {
		t.Error("all-zero week must show 0 TOTAL")
	}
	if got := strings.Count(svg, `r="2.8" class="dim"`); got != 70 {
		t.Errorf("all-zero week want 70 dim dots, got %d", got)
	}

	// Empty Days: 70 dim dots, 0 TOTAL, no today label highlight.
	empty := Dashboard(testConfig(), &github.GitHubStats{})
	if !strings.Contains(empty, ">0 TOTAL<") {
		t.Error("empty days must show 0 TOTAL")
	}
	if got := strings.Count(empty, `r="2.8" class="dim"`); got != 70 {
		t.Errorf("empty days want 70 dim dots, got %d", got)
	}
	if strings.Contains(empty, `class="acc"`) {
		t.Error("empty days must not highlight any day label")
	}
}

func TestDashboardSmallCardsCompact(t *testing.T) {
	stats := github.OfflineFixture()
	svg := Dashboard(testConfig(), stats)
	for i, val := range []string{"56", "21", "42", "31"} {
		x := float64(cosmicPad + i*smallStep + cardPad)
		if !strings.Contains(svg, led(x, rowBY+40, val, ledSmallPitch, ledSmallR, cFG, "")) {
			t.Errorf("small card %d missing LED %s", i, val)
		}
	}

	huge := github.OfflineFixture()
	huge.TotalStars = 123456
	huge.TotalRepos = 1234567
	huge.Followers = 99999
	huge.LongestStreak = 123456
	svg = Dashboard(testConfig(), huge)
	assertValidXML(t, []byte(svg))
	for i, val := range []string{"123K", "1.2M", "99999", "123K"} {
		x := float64(cosmicPad + i*smallStep + cardPad)
		if !strings.Contains(svg, led(x, rowBY+40, val, ledSmallPitch, ledSmallR, cFG, "")) {
			t.Errorf("huge small card %d missing compact LED %s", i, val)
		}
		if w := ledWidth(val, ledSmallPitch); cardPad+w > smallW-cardPad {
			t.Errorf("small card %d value %s width %v overflows card", i, val, w)
		}
	}
}

func TestDashboardRowCSpecsAndLanguages(t *testing.T) {
	dotCases := []struct {
		pct  float64
		want int
	}{
		{-1, 0}, {0, 0}, {0.1, 1}, {50, 13}, {100, 26}, {150, 26},
	}
	for _, tc := range dotCases {
		if got := langLitDots(tc.pct); got != tc.want {
			t.Errorf("langLitDots(%v) = %d, want %d", tc.pct, got, tc.want)
		}
	}

	// Top language dots use acc; subsequent languages use fg; unlit use dim.
	stats := github.OfflineFixture()
	stats.TopLanguages = []github.Language{
		{Name: "Go", Percent: 50},
		{Name: "Rust", Percent: 0.1},
		{Name: "C", Percent: 0},
	}
	svg := Dashboard(testConfig(), stats)
	assertValidXML(t, []byte(svg))
	langPart := svg[strings.Index(svg, ">LANGUAGES<"):]
	if got := strings.Count(langPart, `r="3" class="acc lit"`); got != 13 {
		t.Errorf("top language 50%% should have 13 acc lit dots, got %d", got)
	}
	if got := strings.Count(langPart, `r="3" class="fg lit"`); got != 1 {
		t.Errorf("second language 0.1%% should have 1 fg lit dot, got %d", got)
	}
	if got := strings.Count(langPart, `r="3" class="dim"`); got != 3*26-14 {
		t.Errorf("unlit language dots = %d, want %d", got, 3*26-14)
	}

	// Empty specs and empty languages placeholders.
	emptyCfg := testConfig()
	emptyCfg.Specs = nil
	emptyStats := &github.GitHubStats{}
	emptySVG := Dashboard(emptyCfg, emptyStats)
	assertValidXML(t, []byte(emptySVG))
	if !strings.Contains(emptySVG, ">no specs<") {
		t.Error("empty specs must show placeholder 'no specs'")
	}
	if !strings.Contains(emptySVG, ">no data<") {
		t.Error("empty languages must show placeholder 'no data'")
	}
	if strings.Contains(emptySVG, ">TOP 0<") {
		t.Error("empty languages must omit TOP count")
	}

	// Truncation and XML escaping.
	escCfg := testConfig()
	escCfg.Specs = []config.Spec{
		{Key: "VERY_LONG_KEY_12345", Value: strings.Repeat("v", 80)},
		{Key: `a<b>&"`, Value: `x<&>"'`},
	}
	escStats := github.OfflineFixture()
	escStats.TopLanguages = []github.Language{
		{Name: "VeryLongLanguageName", Percent: 10},
		{Name: `L<&>"'`, Percent: 5},
	}
	escSVG := Dashboard(escCfg, escStats)
	assertValidXML(t, []byte(escSVG))
	for _, want := range []string{
		">VERY_LO...<",
		">" + truncate(strings.Repeat("v", 80), sansBodyStyle.fit(specValMaxW)) + "<",
		">A&lt;B&gt;&amp;&quot;<",
		">x&lt;&amp;&gt;&quot;&apos;<",
		">VeryLongLan...<",
		">L&lt;&amp;&gt;&quot;&apos;<",
	} {
		if !strings.Contains(escSVG, want) {
			t.Errorf("Row C escaping/truncation missing %q", want)
		}
	}

	// Dynamic height formula: rowCY(408) + rowCH(76 + (n-1)*24) + cosmicPad(24).
	heightCases := []struct {
		name  string
		specs int
		langs int
		wantH int
	}{
		{"0 and 0", 0, 0, 508},
		{"4 and 5", 4, 5, 604},
		{"8 and 5", 8, 5, 676},
		{"2 and 8", 2, 8, 676},
	}
	for _, tc := range heightCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.Specs = make([]config.Spec, tc.specs)
			for i := range cfg.Specs {
				cfg.Specs[i] = config.Spec{Key: "K", Value: "V"}
			}
			st := github.OfflineFixture()
			st.TopLanguages = make([]github.Language, tc.langs)
			for i := range st.TopLanguages {
				st.TopLanguages[i] = github.Language{Name: "Go", Percent: 10}
			}
			got := svgHeight(t, Dashboard(cfg, st))
			if got != tc.wantH {
				t.Errorf("height = %d, want %d", got, tc.wantH)
			}
		})
	}
}

func TestWriteDashboardAtomic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "assets", "dashboard.svg")
	if err := WriteDashboard(p, testConfig(), nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	assertValidXML(t, data)
}
