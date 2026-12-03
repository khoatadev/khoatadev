package render

import (
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
)

const (
	minBannerWidth = 480
	maxMotdRunes   = 100
)

// Banner renders assets/banner.svg: FIGlet art, prompt and static MOTD inside a CRT frame.
func Banner(cfg *config.ProfileConfig) string {
	art := cfg.Banner.AsciiLines
	motd := truncate(cfg.Banner.Motd, maxMotdRunes)
	prompt := truncate(cfg.Banner.Prompt, maxMotdRunes)

	widest := maxRunes(art)
	if n := len([]rune(prompt)) + 1 + len([]rune(motd)); n > widest {
		widest = n
	}
	width := int(float64(widest)*charWidth) + 2*padding
	if width < minBannerWidth {
		width = minBannerWidth
	}

	y := padding + lineHeight
	var body strings.Builder
	for _, l := range art {
		body.WriteString(textLine(padding, y, colorPhosphor, l) + "\n")
		y += lineHeight
	}
	y += lineHeight / 2
	if motd != "" || prompt != "" {
		line := strings.TrimSpace(prompt + " " + motd)
		if prompt != "" {
			body.WriteString(textLine(padding, y, colorPhosphor, prompt) + "\n")
			if motd != "" {
				x := padding + int(float64(len([]rune(prompt))+1)*charWidth)
				body.WriteString(textLine(x, y, colorAmber, motd) + "\n")
			}
		} else {
			body.WriteString(textLine(padding, y, colorAmber, line) + "\n")
		}
		y += lineHeight
	}
	height := y + padding - lineHeight/2

	return svgOpen(width, height, cfg.Username+" banner") + body.String() + svgClose(width, height)
}

// WriteBanner renders the banner and writes it atomically to path.
func WriteBanner(path string, cfg *config.ProfileConfig) error {
	return writeFileAtomic(path, []byte(Banner(cfg)))
}
