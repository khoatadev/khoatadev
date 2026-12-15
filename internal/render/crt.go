package render

import (
	"fmt"
	"strings"
)

// CRT palette (see SPEC §3).
const (
	colorBackground = "#0b0f0c"
	colorBorder     = "#1f9d55"
	colorPhosphor   = "#33ff33"
	colorAmber      = "#ffb000"

	charWidth  = 9.6 // approx advance width at font-size 16
	lineHeight = 20
	padding    = 24
)

// textLine renders one preserved-whitespace <text> element at (x, y).
func textLine(x, y int, fill, content string) string {
	return fmt.Sprintf(`<text x="%d" y="%d" fill="%s" xml:space="preserve">%s</text>`,
		x, y, fill, escapeXML(content))
}

// svgOpen returns the common CRT frame: background, scanlines, border, and
// the opening of the text group. Callers append text and call svgClose.
func svgOpen(width, height int, title string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n",
		width, height, width, height, escapeXML(title))
	fmt.Fprintf(&b, `<title>%s</title>`+"\n", escapeXML(title))
	b.WriteString(`<defs><pattern id="scanlines" width="4" height="4" patternUnits="userSpaceOnUse">` +
		`<rect width="4" height="2" fill="#000000" fill-opacity="0.25"/></pattern></defs>` + "\n")
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="8" fill="%s"/>`+"\n", width, height, colorBackground)
	fmt.Fprintf(&b, `<rect x="1" y="1" width="%d" height="%d" rx="8" fill="none" stroke="%s" stroke-width="2"/>`+"\n",
		width-2, height-2, colorBorder)
	fmt.Fprintf(&b, `<g font-family="%s" font-size="16">`+"\n", strings.ReplaceAll(fontStack, "'", "&apos;"))
	return b.String()
}

// svgClose closes the text group and overlays scanlines on top.
func svgClose(width, height int) string {
	return fmt.Sprintf("</g>\n"+`<rect width="%d" height="%d" rx="8" fill="url(#scanlines)" pointer-events="none"/>`+"\n</svg>\n",
		width, height)
}
