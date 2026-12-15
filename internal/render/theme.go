// Package render builds self-contained SVG assets and README.md.
package render

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	fontStack = "'JetBrains Mono', 'Fira Code', 'SFMono-Regular', Consolas, monospace"

	panelWidth = 840 // fixed width shared by every spec-sheet panel
	panelPad   = 32  // inner padding of a panel

	// Type scale (SPEC §4 Type).
	sizeDisplay = 44
	sizeNumeral = 28
	sizeBody    = 14
	sizeLabel   = 11

	spacingDisplay = 4.0
	spacingLabel   = 1.5
)

// token is a palette entry. Elements carry the dark value as a presentation
// attribute (fallback for renderers that ignore <style>) and the class that
// the <style> block overrides in light mode.
type token struct {
	class, dark, light string
}

// Mono palette with a single signal-orange accent (SPEC §4 Palette).
var (
	tokBG   = token{"bg", "#0d0d0d", "#f2f0eb"}
	tokRule = token{"rule", "#2a2a2a", "#d4d1ca"}
	tokFG   = token{"fg", "#e8e6e1", "#111111"}
	tokMute = token{"mute", "#6b6b6b", "#75716a"}
	tokAcc  = token{"acc", "#ff5f1f", "#ff5f1f"}

	// Heatmap ramp L0..L4 (SPEC §4 Palette ramp).
	tokL0 = token{"l0", "#1a1a1a", "#e4e1da"}
	tokL1 = token{"l1", "#3a3a3a", "#c4c0b8"}
	tokL2 = token{"l2", "#6b6b6b", "#8f8b84"}
	tokL3 = token{"l3", "#a8a6a1", "#55524d"}
	tokL4 = token{"l4", "#e8e6e1", "#111111"}

	heatRamp = [5]token{tokL0, tokL1, tokL2, tokL3, tokL4}

	paletteTokens = []token{tokBG, tokRule, tokFG, tokMute, tokAcc, tokL0, tokL1, tokL2, tokL3, tokL4}
)

// styleBlock returns the <style> element: dark defaults plus a light-mode
// override inside @media (prefers-color-scheme: light).
func styleBlock() string {
	var dark, light strings.Builder
	for _, t := range paletteTokens {
		fmt.Fprintf(&dark, ".%s{fill:%s}", t.class, t.dark)
		fmt.Fprintf(&light, ".%s{fill:%s}", t.class, t.light)
	}
	fmt.Fprintf(&dark, ".%s-line{stroke:%s}", tokRule.class, tokRule.dark)
	fmt.Fprintf(&light, ".%s-line{stroke:%s}", tokRule.class, tokRule.light)
	return "<style>" + dark.String() + "@media (prefers-color-scheme: light){" + light.String() + "}</style>"
}

// panelOpen returns the square 840px panel frame (SPEC §4 Frame): fill, 1px
// rule border and the opening of the font group. Callers append content and
// call panelClose.
func panelOpen(height int, title string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n",
		panelWidth, height, panelWidth, height, escapeXML(title))
	fmt.Fprintf(&b, "<title>%s</title>\n", escapeXML(title))
	b.WriteString(styleBlock() + "\n")
	fmt.Fprintf(&b, `<rect class="%s" fill="%s" width="%d" height="%d"/>`+"\n", tokBG.class, tokBG.dark, panelWidth, height)
	fmt.Fprintf(&b, `<rect class="%s-line" x="0.5" y="0.5" width="%d" height="%d" fill="none" stroke="%s" stroke-width="1"/>`+"\n",
		tokRule.class, panelWidth-1, height-1, tokRule.dark)
	fmt.Fprintf(&b, `<g font-family="%s">`+"\n", strings.ReplaceAll(fontStack, "'", "&apos;"))
	return b.String()
}

// panelClose closes the font group and the SVG root.
func panelClose() string {
	return "</g>\n</svg>\n"
}

// fillRect renders a square filled rectangle using a palette token.
func fillRect(x, y, w, h int, t token) string {
	return fmt.Sprintf(`<rect class="%s" x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, t.class, x, y, w, h, t.dark)
}

// textStyle describes the sized text attributes beyond color.
type textStyle struct {
	size    int
	weight  int     // 0 = default
	spacing float64 // letter-spacing in px, 0 = default
	anchor  string  // "", "start", "middle" or "end"
}

var (
	styleDisplay = textStyle{size: sizeDisplay, weight: 700, spacing: spacingDisplay}
	styleNumeral = textStyle{size: sizeNumeral, weight: 700}
	styleBody    = textStyle{size: sizeBody}
	styleLabel   = textStyle{size: sizeLabel, spacing: spacingLabel}
)

func (s textStyle) anchored(anchor string) textStyle {
	s.anchor = anchor
	return s
}

// svgText renders one preserved-whitespace <text> element at (x, y) with the
// given palette token and style. Content is XML-escaped.
func svgText(x, y int, t token, st textStyle, content string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<text class="%s" x="%d" y="%d" fill="%s" font-size="%d"`, t.class, x, y, t.dark, st.size)
	if st.weight != 0 {
		fmt.Fprintf(&b, ` font-weight="%d"`, st.weight)
	}
	if st.spacing != 0 {
		fmt.Fprintf(&b, ` letter-spacing="%s"`, strconv.FormatFloat(st.spacing, 'f', -1, 64))
	}
	if st.anchor != "" && st.anchor != "start" {
		fmt.Fprintf(&b, ` text-anchor="%s"`, st.anchor)
	}
	fmt.Fprintf(&b, ` xml:space="preserve">%s</text>`, escapeXML(content))
	return b.String()
}

// glyphAdvance is the approximate per-rune advance of a mono font.
func glyphAdvance(st textStyle) float64 {
	return 0.6*float64(st.size) + st.spacing
}

// textWidth estimates the rendered width of content in px.
func textWidth(content string, st textStyle) float64 {
	return float64(len([]rune(content))) * glyphAdvance(st)
}

// fitRunes returns how many runes of the given style fit into width px.
func fitRunes(width float64, st textStyle) int {
	n := int(width / glyphAdvance(st))
	if n < 0 {
		return 0
	}
	return n
}

// escapeXML escapes text for safe inclusion in SVG character data.
func escapeXML(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return strings.NewReplacer("&#34;", "&quot;", "&#39;", "&apos;").Replace(b.String())
}

// truncate shortens s to at most max runes, ending with "..." when cut.
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

// writeFileAtomic writes data to path via a temp file in the same directory
// followed by a rename, so failures never leave a half-written file.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create dir %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file in %q: %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		cleanup()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return fmt.Errorf("rename to %q: %w", path, err)
	}
	return nil
}

// formatInt formats n with comma thousands separators (1234 -> "1,234").
func formatInt(n int) string {
	neg := n < 0
	digits := strconv.Itoa(n)
	if neg {
		digits = digits[1:]
	}
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// barFillWidth maps percent (clamped to 0..100) onto a track of trackW px.
func barFillWidth(percent float64, trackW int) int {
	switch {
	case percent <= 0:
		return 0
	case percent >= 100:
		return trackW
	}
	return int(percent/100*float64(trackW) + 0.5)
}

// rectBar renders a geometric bar: a full-width `rule` track and a fill of
// the given token proportional to percent. Both are square <rect> elements.
func rectBar(x, y, trackW, h int, percent float64, fill token) string {
	out := fillRect(x, y, trackW, h, tokRule)
	if w := barFillWidth(percent, trackW); w > 0 {
		out += "\n" + fillRect(x, y, w, h, fill)
	}
	return out
}

// hairline renders a 1px full-inner-width `rule` divider at y.
func hairline(y int) string {
	return fillRect(panelPad, y, panelWidth-2*panelPad, 1, tokRule)
}

// sectionLabel renders a numbered section label such as "01 SPEC": the
// index in the accent color, the title in `mute`.
func sectionLabel(x, y int, index, title string) string {
	titleX := x + int(textWidth(index+" ", styleLabel)+0.5)
	return svgText(x, y, tokAcc, styleLabel, index) + "\n" +
		svgText(titleX, y, tokMute, styleLabel, title)
}
