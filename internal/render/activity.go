package render

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	heatCols         = 53 // week columns
	heatRows         = 7  // weekday rows (Sunday first, matching GitHub)
	heatMinMonthCols = 3  // minimum columns between two month labels

	heatHeight      = 256
	heatGridX       = 76.0
	heatGridY       = 88.0
	heatPitch       = 13.2
	heatMonthY      = 78.0
	heatMaxMonthCol = 51 // columns >= 51 are skipped when rendering labels
	heatDotR        = 4.6
	heatRingR       = 4.0
	heatFootY       = 214.0
	heatLegendDotR  = 4.2
	heatLegendStep  = 13.0
)

var (
	heatAxisStyle  = cText{size: 9, spacing: 1}
	cosmicHeatRamp = [5]cosmicToken{cDim, cL1, cL2, cL3, cL4}
)

// activityGrid is the laid-out calendar: one level (0..4) per cell, with the
// peak day and today tracked separately for ember/ice highlighting.
type activityGrid struct {
	level      [heatCols][heatRows]int
	filled     [heatCols][heatRows]bool
	peakCol    int
	peakRow    int
	hasPeak    bool
	peak       github.Day
	hasToday   bool
	todayCol   int
	todayRow   int
	todayCount int
	total      int
	months     []monthLabel
}

type monthLabel struct {
	col  int
	name string
}

// weekStart returns the Sunday (UTC midnight) of the week containing d.
func weekStart(d time.Time) time.Time {
	d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, -int(d.Weekday()))
}

// quartiles returns the upper bounds of levels L1..L3 computed from the
// non-zero counts; anything above the third bound is L4. Deterministic.
func quartiles(counts []int) [3]int {
	var nz []int
	for _, c := range counts {
		if c > 0 {
			nz = append(nz, c)
		}
	}
	var q [3]int
	if len(nz) == 0 {
		return q
	}
	sort.Ints(nz)
	for k := 1; k <= 3; k++ {
		idx := (k*len(nz)+3)/4 - 1 // ceil(k*n/4) - 1
		q[k-1] = nz[idx]
	}
	return q
}

// heatLevel maps a count onto L0..L4 using quartile bounds q.
func heatLevel(count int, q [3]int) int {
	switch {
	case count <= 0:
		return 0
	case count <= q[0]:
		return 1
	case count <= q[1]:
		return 2
	case count <= q[2]:
		return 3
	}
	return 4
}

// layoutActivity places days by date: the column is the week relative to the
// newest day's week (the last column), the row is the weekday. Days older than
// 53 weeks are dropped so the grid never overflows. Empty input yields a full
// all-L0 grid with no month labels, no peak, and no today marker.
func layoutActivity(days []github.Day) activityGrid {
	var g activityGrid
	if len(days) == 0 {
		for c := range g.filled {
			for r := range g.filled[c] {
				g.filled[c][r] = true
			}
		}
		return g
	}

	last := days[len(days)-1]
	g.hasToday = true
	g.todayCol = heatCols - 1
	g.todayRow = int(last.Date.Weekday())
	g.todayCount = last.Count

	lastWeek := weekStart(last.Date)
	type placed struct {
		col, row int
		day      github.Day
	}
	var cells []placed
	var counts []int
	for _, d := range days {
		col := heatCols - 1 - int(lastWeek.Sub(weekStart(d.Date))/(7*24*time.Hour))
		if col < 0 || col >= heatCols {
			continue
		}
		cells = append(cells, placed{col, int(d.Date.Weekday()), d})
		counts = append(counts, d.Count)
		g.total += d.Count
	}

	q := quartiles(counts)
	for _, c := range cells {
		g.level[c.col][c.row] = heatLevel(c.day.Count, q)
		g.filled[c.col][c.row] = true
		if c.day.Count > 0 && (!g.hasPeak || c.day.Count >= g.peak.Count) {
			g.hasPeak, g.peak, g.peakCol, g.peakRow = true, c.day, c.col, c.row
		}
	}

	// Month labels sit above the first column (Sunday) of each month. A label
	// that would crowd the next one is dropped, preferring the later month.
	prevMonth := time.Month(0)
	for col := 0; col < heatCols; col++ {
		sunday := lastWeek.AddDate(0, 0, -7*(heatCols-1-col))
		if sunday.Month() == prevMonth {
			continue
		}
		prevMonth = sunday.Month()
		if n := len(g.months); n > 0 && col-g.months[n-1].col < heatMinMonthCols {
			g.months = g.months[:n-1]
		}
		g.months = append(g.months, monthLabel{col, strings.ToUpper(sunday.Month().String()[:3])})
	}
	return g
}

// Activity renders assets/activity.svg: a 53-week dot-matrix contribution
// heatmap inside the cosmic frame with weekday and month labels, ember peak
// day, blinking ice today marker, total and legend.
func Activity(s *github.GitHubStats) string {
	var days []github.Day
	if s != nil {
		days = s.Days
	}
	g := layoutActivity(days)

	var body strings.Builder
	body.WriteString(cosmicOpen(heatHeight, "contribution activity"))
	body.WriteString(card(cosmicPad, cosmicPad, cosmicWidth-2*cosmicPad, heatHeight-2*cosmicPad))
	body.WriteString(clabel(44, 50, "ACTIVITY · LAST 52 WEEKS", "") + "\n")
	body.WriteString(clabel(cosmicWidth-44, 50, formatInt(g.total)+" CONTRIBUTIONS", "end") + "\n")

	for _, m := range g.months {
		if m.col >= heatMaxMonthCol {
			continue
		}
		body.WriteString(ctext(heatGridX+float64(m.col)*heatPitch, heatMonthY, cMute, heatAxisStyle, m.name) + "\n")
	}
	for _, r := range []struct {
		row  int
		name string
	}{{1, "MON"}, {3, "WED"}, {5, "FRI"}} {
		body.WriteString(ctext(44, heatGridY+float64(r.row)*heatPitch+heatPitch/2+3, cMute, heatAxisStyle, r.name) + "\n")
	}

	for c := 0; c < heatCols; c++ {
		for r := 0; r < heatRows; r++ {
			if !g.filled[c][r] {
				continue
			}
			cx := heatGridX + float64(c)*heatPitch + heatPitch/2
			cy := heatGridY + float64(r)*heatPitch + heatPitch/2
			delay := 200 + c*18 + r*4
			switch {
			case g.hasPeak && c == g.peakCol && r == g.peakRow:
				body.WriteString(glowWrap(dotCircle(cx, cy, heatDotR, cEmber, "lit", delay)) + "\n")
			case g.hasToday && c == g.todayCol && r == g.todayRow:
				if g.todayCount > 0 {
					body.WriteString(glowWrap(dotCircle(cx, cy, heatDotR, cAcc, "blink", 0)) + "\n")
				} else {
					fmt.Fprintf(&body, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke-width="1.2" %s/>`+"\n",
						fnum(cx), fnum(cy), fnum(heatRingR), cAcc.strokeAttr("blink"))
				}
			case g.level[c][r] == 0:
				body.WriteString(dotCircle(cx, cy, heatDotR, cDim, "", 0) + "\n")
			default:
				body.WriteString(dotCircle(cx, cy, heatDotR, cosmicHeatRamp[g.level[c][r]], "lit", delay) + "\n")
			}
		}
	}

	if g.hasPeak {
		body.WriteString(glowWrap(dotCircle(48, heatFootY-4, 3.5, cEmber, "", 0)) + "\n")
		body.WriteString(clabel(58, heatFootY,
			fmt.Sprintf("PEAK %s · %d", g.peak.Date.Format("2006-01-02"), g.peak.Count), "") + "\n")
	}

	// Legend, built right to left: MORE, five ramp dots, LESS.
	lx := float64(cosmicWidth - 44 - 30)
	body.WriteString(clabel(lx, heatFootY, "MORE", "") + "\n")
	for i := 0; i < len(cosmicHeatRamp); i++ {
		tok := cosmicHeatRamp[len(cosmicHeatRamp)-1-i]
		body.WriteString(dotCircle(lx-10-float64(i)*heatLegendStep, heatFootY-4, heatLegendDotR, tok, "", 0) + "\n")
	}
	body.WriteString(clabel(lx-10-4*heatLegendStep-10, heatFootY, "LESS", "end") + "\n")

	body.WriteString(cosmicClose(heatHeight))
	return body.String()
}

// WriteActivity renders the heatmap and writes it atomically to path.
func WriteActivity(path string, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Activity(s)))
}
