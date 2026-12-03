// Package render builds self-contained CRT-styled SVG assets and README.md.
package render

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CRT palette (see SPEC §3).
const (
	colorBackground = "#0b0f0c"
	colorBorder     = "#1f9d55"
	colorPhosphor   = "#33ff33"
	colorAmber      = "#ffb000"
	fontStack       = "'JetBrains Mono', 'Fira Code', 'SFMono-Regular', Consolas, monospace"

	charWidth  = 9.6 // approx advance width at font-size 16
	lineHeight = 20
	padding    = 24
)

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

func maxRunes(lines []string) int {
	m := 0
	for _, l := range lines {
		if n := len([]rune(l)); n > m {
			m = n
		}
	}
	return m
}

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
