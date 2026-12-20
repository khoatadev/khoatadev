package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("dashboard missing %q", want)
		}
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
		if strings.Contains(svg, ` blink"`) {
			t.Errorf("%s: nothing should blink", name)
		}
		if strings.Contains(svg, `class="acc `) || strings.Contains(svg, `class="ember `) || strings.Contains(svg, "NaN") {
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
	for _, bad := range []string{"private", "repo", "github.com/"} {
		if strings.Contains(svg, bad) {
			t.Errorf("dashboard must not contain %q", bad)
		}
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
