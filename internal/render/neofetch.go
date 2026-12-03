package render

import (
	"fmt"
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

const (
	barWidth      = 10
	maxFieldRunes = 44
	columnGap     = 3 // characters between ASCII art and info column
)

// textBar renders a mini terminal bar such as [████████░░].
func textBar(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	filled := int(percent/100*float64(width) + 0.5)
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

type infoLine struct {
	key, value string // key is amber, value is phosphor; key may be empty
}

func infoLines(cfg *config.ProfileConfig, s *github.GitHubStats) []infoLine {
	title := cfg.Neofetch.Title
	if title == "" {
		title = cfg.Username + "@github"
	}
	lines := []infoLine{{value: truncate(title, maxFieldRunes)}, {value: strings.Repeat("-", min(len([]rune(title)), maxFieldRunes))}}
	for _, f := range cfg.Neofetch.Fields {
		lines = append(lines, infoLine{key: f.Key + ": ", value: truncate(f.Value, maxFieldRunes)})
	}
	lines = append(lines, infoLine{})
	lines = append(lines,
		infoLine{key: "Commits: ", value: fmt.Sprint(s.TotalCommits)},
		infoLine{key: "Stars: ", value: fmt.Sprint(s.TotalStars)},
		infoLine{key: "Repos: ", value: fmt.Sprint(s.TotalRepos)},
		infoLine{key: "Followers: ", value: fmt.Sprint(s.Followers)},
		infoLine{key: "Streak: ", value: fmt.Sprintf("%d days (longest %d)", s.CurrentStreak, s.LongestStreak)},
	)
	if len(s.TopLanguages) > 0 {
		lines = append(lines, infoLine{}, infoLine{key: "Top Languages"})
		nameW := 0
		for _, l := range s.TopLanguages {
			nameW = max(nameW, len([]rune(truncate(l.Name, 14))))
		}
		for _, l := range s.TopLanguages {
			name := truncate(l.Name, 14)
			pad := strings.Repeat(" ", nameW-len([]rune(name)))
			lines = append(lines, infoLine{key: name + pad + " ", value: fmt.Sprintf("%s %.1f%%", textBar(l.Percent, barWidth), l.Percent)})
		}
	}
	return lines
}

// Neofetch renders the two-column CRT neofetch card (ASCII art left, specs
// and live stats right).
func Neofetch(cfg *config.ProfileConfig, s *github.GitHubStats) string {
	art := cfg.Neofetch.AsciiLines
	info := infoLines(cfg, s)

	artW := maxRunes(art)
	infoX := padding + int(float64(artW+columnGap)*charWidth)
	infoW := 0
	for _, l := range info {
		infoW = max(infoW, len([]rune(l.key))+len([]rune(l.value)))
	}
	width := infoX + int(float64(infoW)*charWidth) + padding

	rows := max(len(art), len(info))
	var body strings.Builder
	y := padding + lineHeight/2
	for i := 0; i < rows; i++ {
		if i < len(art) {
			body.WriteString(textLine(padding, y, colorPhosphor, art[i]) + "\n")
		}
		if i < len(info) {
			l := info[i]
			x := infoX
			if l.key != "" {
				body.WriteString(textLine(x, y, colorAmber, l.key) + "\n")
				x += int(float64(len([]rune(l.key))) * charWidth)
			}
			if l.value != "" {
				body.WriteString(textLine(x, y, colorPhosphor, l.value) + "\n")
			}
		}
		y += lineHeight
	}
	height := y + padding - lineHeight/2

	return svgOpen(width, height, cfg.Username+" neofetch") + body.String() + svgClose(width, height)
}

// WriteNeofetch renders the card and writes it atomically to path.
func WriteNeofetch(path string, cfg *config.ProfileConfig, s *github.GitHubStats) error {
	return writeFileAtomic(path, []byte(Neofetch(cfg, s)))
}
