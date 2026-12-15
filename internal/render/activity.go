package render

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	heatCols = 53 // week columns
	heatRows = 7  // weekday rows (Sunday first, matching GitHub)
	heatCell = 11
	heatGap  = 3
	heatStep = heatCell + heatGap

	heatGridX   = panelPad + 32 // room for the MON/WED/FRI labels
	heatLabelY  = panelPad + sizeLabel
	heatMonthY  = heatLabelY + 22
	heatGridY   = heatMonthY + 9
	heatFootGap = 28 // grid bottom -> footer baseline

	heatMinMonthCols = 3 // minimum columns between two month labels
	heatLegendGap    = 8
)

// activityGrid is the laid-out calendar: one level (0..4) per cell, with the
// peak day tracked separately because it is drawn with the accent token.
type activityGrid struct {
	level   [heatCols][heatRows]int
	filled  [heatCols][heatRows]bool
	peakCol int
	peakRow int
	hasPeak bool
	peak    github.Day
	total   int
	months  []monthLabel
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
// all-L0 grid with no month labels and no peak.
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

	lastWeek := weekStart(days[len(days)-1].Date)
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

// Activity renders assets/activity.svg: a 53-week contribution heatmap with
// weekday and month labels, an accent peak day, total and legend.
func Activity(s *github.GitHubStats) string {
	var days []github.Day
	if s != nil {
		days = s.Days
	}
	g := layoutActivity(days)

	var body strings.Builder
	body.WriteString(sectionLabel(panelPad, heatLabelY, "04", "ACTIVITY — LAST 52 WEEKS") + "\n")
	body.WriteString(svgText(panelWidth-panelPad, heatLabelY, tokMute, styleLabel.anchored("end"),
		formatInt(g.total)+" CONTRIBUTIONS") + "\n")

	for _, m := range g.months {
		body.WriteString(svgText(heatGridX+m.col*heatStep, heatMonthY, tokMute, styleLabel, m.name) + "\n")
	}
	for _, r := range []struct {
		row  int
		name string
	}{{1, "MON"}, {3, "WED"}, {5, "FRI"}} {
		body.WriteString(svgText(panelPad, heatGridY+r.row*heatStep+heatCell-1, tokMute, styleLabel, r.name) + "\n")
	}

	for c := 0; c < heatCols; c++ {
		for r := 0; r < heatRows; r++ {
			if !g.filled[c][r] {
				continue
			}
			tok := heatRamp[g.level[c][r]]
			if g.hasPeak && c == g.peakCol && r == g.peakRow {
				tok = tokAcc
			}
			body.WriteString(fillRect(heatGridX+c*heatStep, heatGridY+r*heatStep, heatCell, heatCell, tok) + "\n")
		}
	}

	footY := heatGridY + heatRows*heatStep - heatGap + heatFootGap
	if g.hasPeak {
		body.WriteString(svgText(panelPad, footY, tokMute, styleLabel,
			fmt.Sprintf("PEAK %s · %d", g.peak.Date.Format("2006-01-02"), g.peak.Count)) + "\n")
	}

	// Legend, built right to left: MORE, five ramp squares, LESS.
	right := panelWidth - panelPad
	body.WriteString(svgText(right, footY, tokMute, styleLabel.anchored("end"), "MORE") + "\n")
	sqEnd := right - int(textWidth("MORE", styleLabel)+0.5) - heatLegendGap
	sqStart := sqEnd - (len(heatRamp)*heatCell + (len(heatRamp)-1)*heatGap)
	for i, tok := range heatRamp {
		body.WriteString(fillRect(sqStart+i*heatStep, footY-heatCell+1, heatCell, heatCell, tok) + "\n")
	}
	body.WriteString(svgText(sqStart-heatLegendGap, footY, tokMute, styleLabel.anchored("end"), "LESS") + "\n")

	height := footY + panelPad
	return panelOpen(height, "contribution activity") + body.String() + panelClose()
}

// WriteActivity renders the heatmap and writes it atomically to path.
func WriteActivity(path string, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Activity(s)))
}
