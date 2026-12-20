package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Cosmic dot-matrix theme layer (SPEC §4 Tokens/Type/Frame/Card/LED/Motion).

const (
	cosmicWidth = 840 // fixed width of every cosmic panel
	cosmicPad   = 24  // outer padding of the frame
	cardPad     = 20  // inner padding of a card

	monoStack = "'Space Mono', 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace"
	sansStack = "'Be Vietnam Pro', 'Inter', system-ui, -apple-system, 'Segoe UI', sans-serif"
)

// cosmicToken is a palette entry with alpha. Elements carry the dark color
// and opacity as presentation attributes plus the class that the <style>
// block overrides in light mode.
type cosmicToken struct {
	class  string
	dark   string
	darkA  float64
	light  string
	lightA float64
}

var (
	cBG    = cosmicToken{"bg", "#020306", 1, "#eef1f6", 1}
	cPanel = cosmicToken{"panel", "#0e121c", 0.42, "#ffffff", 0.40}
	cLine  = cosmicToken{"line", "#c8dcff", 0.09, "#0a1e46", 0.10}
	cFG    = cosmicToken{"fg", "#eef3fb", 1, "#0a0f1a", 1}
	cMute  = cosmicToken{"mute", "#8b94a8", 1, "#5d6678", 1}
	cDim   = cosmicToken{"dim", "#c8dcff", 0.14, "#0a1e46", 0.13}
	cAcc   = cosmicToken{"acc", "#8ec5ff", 1, "#1f63d1", 1}
	cEmber = cosmicToken{"ember", "#ff7a45", 1, "#c9461a", 1}
	cGrid  = cosmicToken{"grid", "#d7e4ff", 0.16, "#1e283c", 0.20}
	cGF    = cosmicToken{"gf", "#8ec5ff", 0.30, "#1f63d1", 0.30}
	cOrb   = cosmicToken{"orb", "#8ec5ff", 0.50, "#1f63d1", 0.45}
	cGB    = cosmicToken{"gb", "#8ec5ff", 0.09, "#1f63d1", 0.10}
	cL1    = cosmicToken{"l1", "#eef3fb", 0.28, "#0a0f1a", 0.25}
	cL2    = cosmicToken{"l2", "#eef3fb", 0.50, "#0a0f1a", 0.45}
	cL3    = cosmicToken{"l3", "#eef3fb", 0.75, "#0a0f1a", 0.70}
	cL4    = cosmicToken{"l4", "#eef3fb", 1, "#0a0f1a", 1}

	cosmicTokens = []cosmicToken{cBG, cPanel, cLine, cFG, cMute, cDim, cAcc, cEmber, cGrid, cGF, cOrb, cGB, cL1, cL2, cL3, cL4}
)

// fnum formats a coordinate or size tersely (at most 2 decimals, no
// trailing zeros).
func fnum(f float64) string {
	return strconv.FormatFloat(math.Round(f*100)/100, 'f', -1, 64)
}

// fillAttr returns the class plus dark fill presentation attributes. extra
// classes (e.g. "lit", "halo") are appended to the class attribute.
func (t cosmicToken) fillAttr(extra string) string {
	cls := t.class
	if extra != "" {
		cls += " " + extra
	}
	s := fmt.Sprintf(`class="%s" fill="%s"`, cls, t.dark)
	if t.darkA != 1 {
		s += fmt.Sprintf(` fill-opacity="%s"`, fnum(t.darkA))
	}
	return s
}

// strokeAttr returns the "-s" stroke class plus dark stroke attributes.
func (t cosmicToken) strokeAttr(extra string) string {
	cls := t.class + "-s"
	if extra != "" {
		cls += " " + extra
	}
	s := fmt.Sprintf(`class="%s" stroke="%s"`, cls, t.dark)
	if t.darkA != 1 {
		s += fmt.Sprintf(` stroke-opacity="%s"`, fnum(t.darkA))
	}
	return s
}

func paletteCSS(light bool) string {
	var b strings.Builder
	for _, t := range cosmicTokens {
		col, a := t.dark, t.darkA
		if light {
			col, a = t.light, t.lightA
		}
		fmt.Fprintf(&b, ".%s{fill:%s;fill-opacity:%s}.%s-s{stroke:%s;stroke-opacity:%s}",
			t.class, col, fnum(a), t.class, col, fnum(a))
	}
	return b.String()
}

// cosmicStyle returns the <style> element: dark palette, motion CSS, the
// light-mode override (palette, no halo glow, light globe halo gradient) and
// the reduced-motion block.
// The halo rule precedes the light block so the light override wins.
func cosmicStyle() string {
	return "<style>" + paletteCSS(false) +
		"@keyframes blink{50%{opacity:.25}}" +
		"@keyframes lit{from{opacity:.15}}" +
		"@keyframes flow{to{stroke-dashoffset:-360}}" +
		".blink{animation:blink 1.6s steps(1) infinite}" +
		".lit{animation:lit .3s steps(1) backwards}" +
		".flow{animation:flow 48s linear infinite}" +
		".halo{filter:url(#glow)}" +
		"@media (prefers-color-scheme: light){" + paletteCSS(true) + ".halo{filter:none}#halo stop{stop-color:" + cAcc.light + "}}" +
		"@media (prefers-reduced-motion: reduce){.blink,.lit,.flow{animation:none}}" +
		"</style>"
}

// cosmicOpen returns the 840px rounded frame: root, style, defs (glow
// filter, dot-grid pattern, frame clip), and the opening of the clipped
// content group with the background and grid. Close with cosmicClose.
func cosmicOpen(h int, title string) string {
	var b strings.Builder
	t := escapeXML(title)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`,
		cosmicWidth, h, cosmicWidth, h, t)
	fmt.Fprintf(&b, "<title>%s</title>\n%s\n", t, cosmicStyle())
	b.WriteString(`<defs><filter id="glow" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="2.2" result="b"/>` +
		`<feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>`)
	fmt.Fprintf(&b, `<pattern id="grid" width="24" height="24" patternUnits="userSpaceOnUse"><circle cx="12" cy="12" r="1" %s/></pattern>`, cGrid.fillAttr(""))
	fmt.Fprintf(&b, `<clipPath id="frame"><rect width="%d" height="%d" rx="24"/></clipPath></defs>`+"\n", cosmicWidth, h)
	fmt.Fprintf(&b, `<g clip-path="url(#frame)"><rect width="%d" height="%d" %s/><rect width="%d" height="%d" fill="url(#grid)"/>`+"\n",
		cosmicWidth, h, cBG.fillAttr(""), cosmicWidth, h)
	return b.String()
}

// cosmicClose closes the clipped group, draws the 1px frame border and
// closes the SVG root.
func cosmicClose(h int) string {
	return fmt.Sprintf(`</g><rect x="0.5" y="0.5" width="%d" height="%d" rx="23.5" fill="none" %s/></svg>`+"\n",
		cosmicWidth-1, h-1, cLine.strokeAttr(""))
}

// card renders a translucent rounded card with a 1px inset border.
func card(x, y, w, h float64) string {
	return fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" rx="20" %s/>`+
		`<rect x="%s" y="%s" width="%s" height="%s" rx="19.5" fill="none" %s/>`+"\n",
		fnum(x), fnum(y), fnum(w), fnum(h), cPanel.fillAttr(""),
		fnum(x+0.5), fnum(y+0.5), fnum(w-1), fnum(h-1), cLine.strokeAttr(""))
}

// cText describes a cosmic text style beyond color.
type cText struct {
	size    float64
	sans    bool
	weight  int     // 0 = default
	spacing float64 // letter-spacing px, 0 = default
	anchor  string  // "", "middle" or "end"
}

var cLabelStyle = cText{size: 10, spacing: 1.2}

func (s cText) at(anchor string) cText {
	s.anchor = anchor
	return s
}

// advance is the estimated per-rune advance of the style in px.
func (s cText) advance() float64 {
	if s.sans {
		return 0.55*s.size + s.spacing
	}
	return 0.6*s.size + s.spacing
}

// width estimates the rendered width of content in px.
func (s cText) width(content string) float64 {
	return float64(len([]rune(content))) * s.advance()
}

// fit returns how many runes of the style fit into w px.
func (s cText) fit(w float64) int {
	if w <= 0 {
		return 0
	}
	return int(w / s.advance())
}

// ctext renders a <text> element; content is XML-escaped.
func ctext(x, y float64, tok cosmicToken, st cText, content string) string {
	fam := monoStack
	if st.sans {
		fam = sansStack
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<text x="%s" y="%s" %s font-family="%s" font-size="%s"`,
		fnum(x), fnum(y), tok.fillAttr(""), strings.ReplaceAll(fam, "'", "&apos;"), fnum(st.size))
	if st.weight != 0 {
		fmt.Fprintf(&b, ` font-weight="%d"`, st.weight)
	}
	if st.anchor != "" && st.anchor != "start" {
		fmt.Fprintf(&b, ` text-anchor="%s"`, st.anchor)
	}
	if st.spacing != 0 {
		fmt.Fprintf(&b, ` letter-spacing="%s"`, fnum(st.spacing))
	}
	fmt.Fprintf(&b, ">%s</text>", escapeXML(content))
	return b.String()
}

// clabel renders an uppercase mono 10 `mute` label.
func clabel(x, y float64, content, anchor string) string {
	return ctext(x, y, cMute, cLabelStyle.at(anchor), strings.ToUpper(content))
}

// dotCircle renders a dot. motion is "", "lit" or "blink"; delayMs is
// emitted as animation-delay only for "lit".
func dotCircle(cx, cy, r float64, tok cosmicToken, motion string, delayMs int) string {
	s := fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" %s`, fnum(cx), fnum(cy), fnum(r), tok.fillAttr(motion))
	if motion == "lit" {
		s += fmt.Sprintf(` style="animation-delay:%dms"`, delayMs)
	}
	return s + "/>"
}

// glowWrap wraps content in a group with the glow filter (both modes).
func glowWrap(content string) string {
	return `<g filter="url(#glow)">` + content + "</g>"
}

// glyphs is the 5x7 LED dot-matrix table ("1" = lit); narrow glyphs have
// fewer columns (SPEC §4 LED glyphs, mockup.py GLYPHS).
var glyphs = map[rune][7]string{
	'0': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11111", "00010", "00100", "00010", "00001", "10001", "01110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'/': {"00001", "00010", "00010", "00100", "01000", "01000", "10000"},
	'-': {"000", "000", "000", "111", "000", "000", "000"},
	'.': {"0", "0", "0", "0", "0", "0", "1"},
	':': {"0", "0", "1", "0", "1", "0", "0"},
	' ': {"00", "00", "00", "00", "00", "00", "00"},
}

// ledRunes keeps only runes that have a glyph.
func ledRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if _, ok := glyphs[r]; ok {
			out = append(out, r)
		}
	}
	return out
}

// ledWidth returns the width of s at the given pitch:
// (sum of glyph columns + gaps between glyphs) * pitch.
func ledWidth(s string, pitch float64) float64 {
	rs := ledRunes(s)
	if len(rs) == 0 {
		return 0
	}
	cols := len(rs) - 1
	for _, r := range rs {
		cols += len(glyphs[r][0])
	}
	return float64(cols) * pitch
}

// led renders s as a dot-matrix group; (x, y) is the top-left of the 7-row
// box. Only lit dots are drawn. extra classes (e.g. "halo") go on the group.
func led(x, y float64, s string, pitch, r float64, tok cosmicToken, extra string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<g %s>", tok.fillAttr(extra))
	cx0 := x
	for _, ch := range ledRunes(s) {
		g := glyphs[ch]
		for row, bits := range g {
			for col, bit := range bits {
				if bit == '1' {
					fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s"/>`,
						fnum(cx0+float64(col)*pitch+pitch/2), fnum(y+float64(row)*pitch+pitch/2), fnum(r))
				}
			}
		}
		cx0 += float64(len(g[0])+1) * pitch
	}
	b.WriteString("</g>")
	return b.String()
}

// ledCompact formats n for an LED with at most maxChars glyphs: plain digits
// when they fit, else K/M with one decimal only when the value is < 10
// (e.g. 1.2M, 12M, 123K). Values are truncated, never rounded up.
func ledCompact(n, maxChars int) string {
	if n < 0 {
		n = 0
	}
	s := strconv.Itoa(n)
	if len(s) <= maxChars {
		return s
	}
	unit, div := "K", 1_000
	if n >= 1_000_000 {
		unit, div = "M", 1_000_000
	}
	whole := n / div
	if whole < 10 {
		tenth := (n % div) / (div / 10)
		return fmt.Sprintf("%d.%d%s", whole, tenth, unit)
	}
	return strconv.Itoa(whole) + unit
}
