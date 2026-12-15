package render

import (
	"fmt"
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	sheetStatsColW   = 154                                      // width of one numeral cell
	sheetStatsX      = panelWidth - panelPad - 3*sheetStatsColW // left edge of the stats grid
	sheetColGap      = 24                                       // gap between spec and stats columns
	sheetKeyMaxRunes = 11
	sheetKeyColW     = 104 // spec key column width (key + gap)
	sheetRowStep     = 24  // spec row pitch
	sheetStatsStep   = 72  // stats grid row pitch
	sheetBlockGap    = 24  // spacing around the hairline

	sheetLangRowStep   = 26
	sheetLangNameRunes = 14
	sheetLangTrackX    = panelPad + 136
	sheetLangTrackW    = 588
	sheetLangBarH      = 8
)

type statCell struct {
	value, label string
}

func statCells(s *github.GitHubStats) []statCell {
	return []statCell{
		{formatInt(s.TotalCommits), "COMMITS"},
		{formatInt(s.TotalStars), "STARS"},
		{formatInt(s.TotalRepos), "REPOS"},
		{formatInt(s.Followers), "FOLLOWERS"},
		{formatInt(s.CurrentStreak) + "d", "STREAK"},
		{formatInt(s.LongestStreak) + "d", "LONGEST"},
	}
}

// Sheet renders assets/sheet.svg: a key/value spec list, a 3x2 grid of stat
// numerals, and proportional language bars.
func Sheet(cfg *config.ProfileConfig, s *github.GitHubStats) string {
	if s == nil {
		s = &github.GitHubStats{}
	}
	var body strings.Builder

	// Row 1, left: 01 SPEC.
	labelY := panelPad + sizeLabel
	body.WriteString(sectionLabel(panelPad, labelY, "01", "SPEC") + "\n")
	valueX := panelPad + sheetKeyColW
	valueMax := fitRunes(float64(sheetStatsX-sheetColGap-valueX), styleBody)
	y := labelY + 30
	specsBottom := labelY
	for _, sp := range cfg.Specs {
		key := truncate(strings.ToUpper(strings.TrimSpace(sp.Key)), sheetKeyMaxRunes)
		body.WriteString(svgText(panelPad, y, tokMute, styleLabel, key) + "\n")
		body.WriteString(svgText(valueX, y, tokFG, styleBody, truncate(strings.TrimSpace(sp.Value), valueMax)) + "\n")
		specsBottom = y
		y += sheetRowStep
	}

	// Row 1, right: 02 STATS (3x2 grid).
	body.WriteString(sectionLabel(sheetStatsX, labelY, "02", "STATS") + "\n")
	statsBottom := labelY
	for i, c := range statCells(s) {
		x := sheetStatsX + (i%3)*sheetStatsColW
		num := labelY + 36 + (i/3)*sheetStatsStep
		body.WriteString(svgText(x, num, tokFG, styleNumeral, c.value) + "\n")
		body.WriteString(svgText(x, num+20, tokMute, styleLabel, c.label) + "\n")
		statsBottom = num + 20
	}

	// Hairline, then 03 LANGUAGES.
	ruleY := max(specsBottom, statsBottom) + sheetBlockGap
	body.WriteString(hairline(ruleY) + "\n")
	langLabelY := ruleY + sheetBlockGap + sizeLabel
	body.WriteString(sectionLabel(panelPad, langLabelY, "03", "LANGUAGES") + "\n")

	y = langLabelY + 30
	bottom := y
	if len(s.TopLanguages) == 0 {
		body.WriteString(svgText(panelPad, y, tokMute, styleBody, "no data") + "\n")
	}
	for i, l := range s.TopLanguages {
		fill := tokFG
		if i == 0 {
			fill = tokAcc
		}
		body.WriteString(svgText(panelPad, y, tokFG, styleBody, truncate(l.Name, sheetLangNameRunes)) + "\n")
		body.WriteString(rectBar(sheetLangTrackX, y-sheetLangBarH-1, sheetLangTrackW, sheetLangBarH, l.Percent, fill) + "\n")
		body.WriteString(svgText(panelWidth-panelPad, y, tokFG, styleBody.anchored("end"), fmt.Sprintf("%.1f", l.Percent)) + "\n")
		bottom = y
		y += sheetLangRowStep
	}
	height := bottom + panelPad

	return panelOpen(height, fmt.Sprintf("%s spec sheet", cfg.Username)) + body.String() + panelClose()
}

// WriteSheet renders the sheet and writes it atomically to path.
func WriteSheet(path string, cfg *config.ProfileConfig, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Sheet(cfg, s)))
}
