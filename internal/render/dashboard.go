package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	headerRight    = cosmicWidth - cosmicPad // right edge of the header block
	headerGap      = 24                      // min gap between left text and right block
	headerLabelMax = 360                     // max width of the UPDATED label

	ledSmallPitch = 5
	ledSmallR     = 1.9
	ledSmallChars = 5
	ledWeekPitch  = 6
	ledWeekR      = 2.3
	ledHeroPitch  = 9
	ledHeroR      = 3.4
	ledHeroChars  = 6

	rowAY = 96
	rowAH = 196

	heroX     = cosmicPad
	heroW     = 378
	weekX     = 414
	weekW     = 195
	thisWeekX = 621
	thisWeekW = 195

	rowBY     = 304
	rowBH     = 92
	smallW    = 189
	smallStep = 201

	rowCY     = 408
	rowCBaseH = 76
	rowCStep  = 24

	specsX          = cosmicPad
	specsW          = 290
	specKeyMaxRunes = 10
	specValX        = 124
	specValMaxW     = 170

	langsX           = 326
	langsW           = 490
	langNameMaxRunes = 14
	langDotsCount    = 26
	langDotsX        = 465
	langDotsStep     = 11
	langDotsR        = 3
)

var (
	headerNameStyle = cText{size: 15, weight: 700, spacing: 1.2}
	headerSubStyle  = cText{size: 11}
	liveStyle       = cText{size: 11, spacing: 0.8}
	captionStyle    = cText{size: 9, spacing: 1}
	weekDenomStyle  = cText{size: 12}
	weekNoteStyle   = cText{size: 12, sans: true}
	weekDayStyle    = cText{size: 9, spacing: 0.6, anchor: "middle"}
	sansBodyStyle   = cText{size: 13, sans: true}
	langPctStyle    = cText{size: 11, anchor: "end"}
)

// Dashboard renders assets/dashboard.svg: cosmic frame, wireframe globe
// (under everything, fixed position), header row and all seven bento cards
// (Row A: hero/week/this week, Row B: small LED stats, Row C: specs and
// languages). s may be nil (zero stats, no days, no FetchedAt).
func Dashboard(cfg *config.ProfileConfig, s *github.GitHubStats) string {
	if s == nil {
		s = &github.GitHubStats{}
	}
	rows := max(len(cfg.Specs), len(s.TopLanguages), 1)
	rowCH := rowCBaseH + (rows-1)*rowCStep
	height := rowCY + rowCH + cosmicPad

	var b strings.Builder
	b.WriteString(cosmicOpen(height, cfg.Username+" dashboard"))
	b.WriteString(globe(globeCX, globeCY, globeR, globeTilt))
	b.WriteString(dashboardHeader(cfg, s))
	b.WriteString(heroCard(s))
	b.WriteString(weekCard(s))
	b.WriteString(thisWeekCard(s))
	b.WriteString(smallCards(s))
	b.WriteString(specsCard(cfg, rowCH))
	b.WriteString(languagesCard(s, rowCH))
	b.WriteString(cosmicClose(height))
	return b.String()
}

// WriteDashboard renders the dashboard and writes it atomically to path.
func WriteDashboard(path string, cfg *config.ProfileConfig, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Dashboard(cfg, s)))
}

// dashboardHeader renders the name, subtitle, LED date and UPDATED label.
func dashboardHeader(cfg *config.ProfileConfig, s *github.GitHubStats) string {
	date := "--.--"
	loc := strings.ToUpper(strings.TrimSpace(cfg.Header.Location))
	label := loc
	if !s.FetchedAt.IsZero() {
		at := s.FetchedAt.UTC()
		date = at.Format("02.01")
		label = "UPDATED " + strings.ToUpper(at.Format("Mon")) + " / " + at.Format("02.01.2006")
		if loc != "" {
			label += " · " + loc
		}
	}
	label = truncate(label, cLabelStyle.fit(headerLabelMax))

	ledW := ledWidth(date, ledSmallPitch)
	rightLeft := min(float64(headerRight)-ledW, float64(headerRight)-cLabelStyle.width(label))
	avail := rightLeft - headerGap - cosmicPad

	name := strings.ToUpper(strings.TrimSpace(cfg.Header.Name))
	if name == "" {
		name = strings.ToUpper(cfg.Username)
	}
	name = truncate(name, headerNameStyle.fit(avail))

	var parts []string
	for _, p := range []string{cfg.Header.Role, cfg.Header.Tagline} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	sub := truncate(strings.Join(parts, " · "), headerSubStyle.fit(avail))

	var b strings.Builder
	b.WriteString(ctext(cosmicPad, 46, cFG, headerNameStyle, name))
	if sub != "" {
		b.WriteString(ctext(cosmicPad, 68, cMute, headerSubStyle, sub))
	}
	b.WriteString(led(float64(headerRight)-ledW, 22, date, ledSmallPitch, ledSmallR, cFG, ""))
	if label != "" {
		b.WriteString(clabel(headerRight, 76, label, "end"))
	}
	b.WriteString("\n")
	return b.String()
}

// liveState is the hero live line: dot token, motion and message.
type liveState struct {
	tok    cosmicToken
	motion string // "blink" or ""
	msg    string
}

// heroLive picks the live-line state from the streak and today's count.
func heroLive(s *github.GitHubStats, todayCount int) liveState {
	switch {
	case s.CurrentStreak > 0 && todayCount > 0:
		return liveState{cAcc, "blink", fmt.Sprintf("STREAK %dD · %d ACTIVE DAYS", s.CurrentStreak, s.ActiveDays)}
	case s.CurrentStreak > 0:
		return liveState{cEmber, "blink", fmt.Sprintf("STREAK %dD · AT RISK TODAY", s.CurrentStreak)}
	default:
		return liveState{cDim, "", fmt.Sprintf("NO ACTIVE STREAK · %d ACTIVE DAYS", s.ActiveDays)}
	}
}

// lastDays returns the counts of the n days ending at the last Days date
// (oldest first); missing dates count 0. ok is false when Days is empty.
func lastDays(days []github.Day, n int) (counts []int, ok bool) {
	counts = make([]int, n)
	if len(days) == 0 {
		return counts, false
	}
	byDate := make(map[string]int, len(days))
	for _, d := range days {
		byDate[d.Date.UTC().Format(time.DateOnly)] += d.Count
	}
	last := days[len(days)-1].Date.UTC()
	for i := range counts {
		counts[i] = byDate[last.AddDate(0, 0, i-(n-1)).Format(time.DateOnly)]
	}
	return counts, true
}

// statusDot renders a live/today dot: ice/ember dots blink with glow, the
// dim state is static.
func statusDot(cx, cy, r float64, st liveState) string {
	if st.motion == "" {
		return dotCircle(cx, cy, r, st.tok, "", 0)
	}
	return glowWrap(dotCircle(cx, cy, r, st.tok, st.motion, 0))
}

// heroCard renders Row A's hero COMMITS card (SPEC §4 Row A Hero).
func heroCard(s *github.GitHubStats) string {
	right := float64(heroX + heroW - cardPad)
	counts, hasDays := lastDays(s.Days, 30)
	st := heroLive(s, counts[29])

	var b strings.Builder
	b.WriteString(card(heroX, rowAY, heroW, rowAH))
	b.WriteString(clabel(44, 122, "COMMITS", ""))
	b.WriteString(clabel(right, 122, "LAST 12 MONTHS", "end"))
	b.WriteString(led(44, 140, ledCompact(s.TotalCommits, ledHeroChars), ledHeroPitch, ledHeroR, cFG, "halo"))
	b.WriteString("\n")

	b.WriteString(statusDot(48, 228, 3.5, st))
	b.WriteString(ctext(60, 232, cFG, liveStyle, st.msg))
	b.WriteString("\n")

	for i, n := range counts {
		cx := 47 + float64(i)*11.2
		switch {
		case i == 29 && hasDays:
			b.WriteString(statusDot(cx, 258, 3, st))
		case n > 0:
			b.WriteString(dotCircle(cx, 258, 3, cFG, "lit", 300+25*i))
		default:
			b.WriteString(dotCircle(cx, 258, 3, cDim, "lit", 300+25*i))
		}
	}
	b.WriteString("\n")
	b.WriteString(ctext(44, 280, cMute, captionStyle, "30D AGO"))
	b.WriteString(ctext(right, 280, cMute, captionStyle.at("end"), "TODAY"))
	b.WriteString("\n")
	return b.String()
}

// weekOfYear returns the 1-based week number capped at 52 (UTC).
func weekOfYear(t time.Time) int {
	return min(52, (t.UTC().YearDay()-1)/7+1)
}

// weekSentence returns the remaining-weeks caption for the WEEK card.
func weekSentence(week, year int) string {
	left := 52 - week
	switch left {
	case 0:
		return fmt.Sprintf("Last week of %d", year)
	case 1:
		return fmt.Sprintf("1 week left in %d", year)
	default:
		return fmt.Sprintf("%d weeks left in %d", left, year)
	}
}

// weekCard renders Row A's WEEK card (SPEC §4 Row A WEEK).
func weekCard(s *github.GitHubStats) string {
	ws := "--"
	week, year := 0, 0
	var b strings.Builder
	b.WriteString(card(weekX, rowAY, weekW, rowAH))
	b.WriteString(clabel(434, 122, "WEEK", ""))
	if !s.FetchedAt.IsZero() {
		at := s.FetchedAt.UTC()
		year = at.Year()
		week = weekOfYear(at)
		ws = fmt.Sprintf("%02d", week)
		b.WriteString(clabel(589, 122, strconv.Itoa(year), "end"))
	}
	b.WriteString(led(434, 138, ws, ledWeekPitch, ledWeekR, cFG, ""))
	b.WriteString(ctext(434+ledWidth(ws, ledWeekPitch)+8, 180, cMute, weekDenomStyle, "/52"))
	b.WriteString("\n")

	for k := 0; k < 52; k++ {
		cx := 437.5 + float64(k%13)*11.5
		cy := 208 + float64(k/13)*11.5
		switch {
		case week > 0 && k+1 < week:
			b.WriteString(dotCircle(cx, cy, 3.2, cFG, "lit", 200+15*k))
		case week > 0 && k+1 == week:
			b.WriteString(glowWrap(dotCircle(cx, cy, 3.2, cAcc, "blink", 0)))
		default:
			b.WriteString(dotCircle(cx, cy, 3.2, cDim, "", 0))
		}
	}
	b.WriteString("\n")
	if week > 0 {
		b.WriteString(ctext(434, 272, cMute, weekNoteStyle, weekSentence(week, year)))
		b.WriteString("\n")
	}
	return b.String()
}

// thisWeekCounts returns Monday-first daily counts for the week containing
// the last Days date. Future days after today stay zero. When Days is empty,
// todayIdx is -1 and total is 0.
func thisWeekCounts(days []github.Day) (counts [7]int, todayIdx int, total int) {
	if len(days) == 0 {
		return counts, -1, 0
	}
	byDate := make(map[string]int, len(days))
	for _, d := range days {
		byDate[d.Date.UTC().Format(time.DateOnly)] += d.Count
	}
	last := days[len(days)-1].Date.UTC()
	today := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
	todayIdx = (int(today.Weekday()) + 6) % 7
	monday := today.AddDate(0, 0, -todayIdx)
	for i := 0; i <= todayIdx; i++ {
		n := byDate[monday.AddDate(0, 0, i).Format(time.DateOnly)]
		if n > 0 {
			counts[i] = n
			total += n
		}
	}
	return counts, todayIdx, total
}

// thisWeekCard renders Row A's THIS WEEK card (SPEC §4 Row A THIS WEEK).
func thisWeekCard(s *github.GitHubStats) string {
	counts, todayIdx, total := thisWeekCounts(s.Days)
	mx := 1
	for _, n := range counts {
		if n > mx {
			mx = n
		}
	}

	var b strings.Builder
	b.WriteString(card(thisWeekX, rowAY, thisWeekW, rowAH))
	b.WriteString(clabel(641, 122, "THIS WEEK", ""))
	b.WriteString(clabel(796, 122, fmt.Sprintf("%d TOTAL", total), "end"))
	b.WriteString("\n")

	colW := float64(thisWeekW-2*cardPad) / 7.0
	dayNames := [7]string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	for i := 0; i < 7; i++ {
		cx := float64(thisWeekX+cardPad) + colW*float64(i) + colW/2
		isToday := i == todayIdx
		lit := 0
		if counts[i] > 0 {
			lit = max(1, min(10, int(math.Ceil(float64(counts[i])/float64(mx)*10))))
		}
		for j := 0; j < 10; j++ {
			cy := float64(rowAY + 52 + (9-j)*10)
			if j < lit {
				tok := cFG
				if isToday {
					tok = cAcc
				}
				b.WriteString(dotCircle(cx, cy, 2.8, tok, "lit", 300+60*i+22*j))
			} else {
				b.WriteString(dotCircle(cx, cy, 2.8, cDim, "", 0))
			}
		}
		tok := cMute
		if isToday {
			tok = cAcc
		}
		b.WriteString(ctext(cx, 266, tok, weekDayStyle, dayNames[i]))
	}
	b.WriteString("\n")
	return b.String()
}

// smallCards renders Row B's four compact LED stat cards (SPEC §4 Row B).
func smallCards(s *github.GitHubStats) string {
	items := []struct {
		label string
		val   int
		unit  string
	}{
		{"STARS", s.TotalStars, "TOTAL"},
		{"REPOS", s.TotalRepos, "OWNED"},
		{"FOLLOWERS", s.Followers, ""},
		{"LONGEST", s.LongestStreak, "DAYS"},
	}
	var b strings.Builder
	for i, it := range items {
		x := float64(cosmicPad + i*smallStep)
		b.WriteString(card(x, rowBY, smallW, rowBH))
		b.WriteString(clabel(x+cardPad, rowBY+26, it.label, ""))
		if it.unit != "" {
			b.WriteString(clabel(x+smallW-cardPad, rowBY+26, it.unit, "end"))
		}
		b.WriteString(led(x+cardPad, rowBY+40, ledCompact(it.val, ledSmallChars), ledSmallPitch, ledSmallR, cFG, ""))
		b.WriteString("\n")
	}
	return b.String()
}

// specsCard renders Row C's SPECS card (SPEC §4 Row C).
func specsCard(cfg *config.ProfileConfig, h int) string {
	var b strings.Builder
	b.WriteString(card(specsX, rowCY, specsW, float64(h)))
	b.WriteString(clabel(44, 434, "SPECS", ""))
	if len(cfg.Specs) == 0 {
		b.WriteString(ctext(44, 462, cMute, sansBodyStyle, "no specs"))
		b.WriteString("\n")
		return b.String()
	}
	valMax := sansBodyStyle.fit(specValMaxW)
	for i, sp := range cfg.Specs {
		by := float64(462 + 24*i)
		key := truncate(strings.ToUpper(strings.TrimSpace(sp.Key)), specKeyMaxRunes)
		val := truncate(strings.TrimSpace(sp.Value), valMax)
		b.WriteString(ctext(44, by, cMute, cLabelStyle, key))
		b.WriteString(ctext(specValX, by, cFG, sansBodyStyle, val))
	}
	b.WriteString("\n")
	return b.String()
}

// langLitDots maps a percentage to 0..26 lit dots (SPEC §4 Row C).
func langLitDots(pct float64) int {
	if pct <= 0 {
		return 0
	}
	return max(1, min(langDotsCount, int(math.Round(pct/100*langDotsCount))))
}

// languagesCard renders Row C's LANGUAGES card (SPEC §4 Row C).
func languagesCard(s *github.GitHubStats, h int) string {
	var b strings.Builder
	b.WriteString(card(langsX, rowCY, langsW, float64(h)))
	b.WriteString(clabel(346, 434, "LANGUAGES", ""))
	if len(s.TopLanguages) == 0 {
		b.WriteString(ctext(346, 462, cMute, sansBodyStyle, "no data"))
		b.WriteString("\n")
		return b.String()
	}
	b.WriteString(clabel(796, 434, fmt.Sprintf("TOP %d", len(s.TopLanguages)), "end"))
	for i, l := range s.TopLanguages {
		by := float64(462 + 24*i)
		name := truncate(strings.TrimSpace(l.Name), langNameMaxRunes)
		b.WriteString(ctext(346, by, cFG, sansBodyStyle, name))
		lit := langLitDots(l.Percent)
		cy := by - 4.5
		tok := cFG
		if i == 0 {
			tok = cAcc
		}
		for k := 0; k < langDotsCount; k++ {
			cx := float64(langDotsX + k*langDotsStep)
			if k < lit {
				b.WriteString(dotCircle(cx, cy, langDotsR, tok, "lit", 400+80*i+14*k))
			} else {
				b.WriteString(dotCircle(cx, cy, langDotsR, cDim, "", 0))
			}
		}
		b.WriteString(ctext(796, by, cFG, langPctStyle, fmt.Sprintf("%.1f%%", l.Percent)))
	}
	b.WriteString("\n")
	return b.String()
}
