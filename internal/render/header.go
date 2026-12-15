package render

import (
	"fmt"
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	headerNameBaseline = panelPad + 36 // display cap height ~ 0.72 * 44
	headerBarGap       = 16            // name baseline -> accent bar
	headerBarWidth     = 48
	headerBarHeight    = 4
	headerLineGap      = 28 // bar / role / tagline baseline step
	headerMetaGap      = 24 // min gap between name and the right-hand meta
)

// Header renders assets/header.svg: display name, accent bar, role, tagline
// and right-aligned location/year plus updated date.
func Header(cfg *config.ProfileConfig, s *github.GitHubStats) string {
	name := strings.ToUpper(strings.TrimSpace(cfg.Header.Name))
	if name == "" {
		name = strings.ToUpper(cfg.Username)
	}

	var meta []string
	if s != nil && !s.FetchedAt.IsZero() {
		at := s.FetchedAt.UTC()
		year := at.Format("2006")
		if loc := strings.ToUpper(strings.TrimSpace(cfg.Header.Location)); loc != "" {
			meta = append(meta, loc+" / "+year)
		} else {
			meta = append(meta, year)
		}
		meta = append(meta, "UPDATED "+at.Format("2006-01-02"))
	} else if loc := strings.ToUpper(strings.TrimSpace(cfg.Header.Location)); loc != "" {
		meta = append(meta, loc)
	}

	metaW := 0.0
	for _, m := range meta {
		metaW = max(metaW, textWidth(m, styleLabel))
	}
	nameAvail := float64(panelWidth-2*panelPad) - metaW - headerMetaGap
	name = truncate(name, fitRunes(nameAvail, styleDisplay))

	var body strings.Builder
	body.WriteString(svgText(panelPad, headerNameBaseline, tokFG, styleDisplay, name) + "\n")

	right := panelWidth - panelPad
	for i, m := range meta {
		y := panelPad + sizeLabel + i*(sizeLabel+7)
		body.WriteString(svgText(right, y, tokMute, styleLabel.anchored("end"), m) + "\n")
	}

	barY := headerNameBaseline + headerBarGap
	body.WriteString(fillRect(panelPad, barY, headerBarWidth, headerBarHeight, tokAcc) + "\n")

	bottom := barY + headerBarHeight
	lineMax := fitRunes(float64(panelWidth-2*panelPad), styleBody)
	step := headerLineGap // bar -> first line; later lines sit closer together
	if role := strings.TrimSpace(cfg.Header.Role); role != "" {
		bottom += step
		body.WriteString(svgText(panelPad, bottom, tokFG, styleBody, truncate(role, lineMax)) + "\n")
		step = headerLineGap - 4
	}
	if tagline := strings.TrimSpace(cfg.Header.Tagline); tagline != "" {
		bottom += step
		body.WriteString(svgText(panelPad, bottom, tokMute, styleBody, truncate(tagline, lineMax)) + "\n")
	}
	height := bottom + panelPad

	return panelOpen(height, fmt.Sprintf("%s header", cfg.Username)) + body.String() + panelClose()
}

// WriteHeader renders the header and writes it atomically to path.
func WriteHeader(path string, cfg *config.ProfileConfig, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Header(cfg, s)))
}
