package render

import (
	"fmt"
	"strings"
	"testing"
)

func TestCosmicStyleTokensAndMedia(t *testing.T) {
	style := cosmicStyle()
	assertValidXML(t, []byte("<root>"+style+"</root>"))
	lightAt := strings.Index(style, "@media (prefers-color-scheme: light){")
	if lightAt < 0 {
		t.Fatal("style block missing light media block")
	}
	dark, light := style[:lightAt], style[lightAt:]
	for _, tok := range cosmicTokens {
		d := fmt.Sprintf(".%s{fill:%s;fill-opacity:%s}.%s-s{stroke:%s;stroke-opacity:%s}", tok.class, tok.dark, fnum(tok.darkA), tok.class, tok.dark, fnum(tok.darkA))
		l := fmt.Sprintf(".%s{fill:%s;fill-opacity:%s}.%s-s{stroke:%s;stroke-opacity:%s}", tok.class, tok.light, fnum(tok.lightA), tok.class, tok.light, fnum(tok.lightA))
		if !strings.Contains(dark, d) {
			t.Errorf("dark palette missing %s", d)
		}
		if !strings.Contains(light, l) {
			t.Errorf("light palette missing %s", l)
		}
	}
	for _, want := range []string{
		"@keyframes blink{50%{opacity:.25}}", "@keyframes lit{from{opacity:.15}}", "@keyframes flow{to{stroke-dashoffset:-360}}",
		".blink{animation:blink 1.6s steps(1) infinite}", ".lit{animation:lit .3s steps(1) backwards}", ".flow{animation:flow 48s linear infinite}",
		"@media (prefers-reduced-motion: reduce){.blink,.lit,.flow{animation:none}}",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("style block missing %q", want)
		}
	}
	if !strings.Contains(dark, ".halo{filter:url(#glow)}") || !strings.Contains(light, ".halo{filter:none}") {
		t.Error("halo must glow in dark mode only (light override after the dark rule)")
	}
	for _, spot := range []struct {
		tok         cosmicToken
		dark, light string
	}{
		{cBG, "#020306", "#eef1f6"}, {cAcc, "#8ec5ff", "#1f63d1"}, {cEmber, "#ff7a45", "#c9461a"},
	} {
		if spot.tok.dark != spot.dark || spot.tok.light != spot.light {
			t.Errorf("token %s = %s/%s, want %s/%s", spot.tok.class, spot.tok.dark, spot.tok.light, spot.dark, spot.light)
		}
	}
}

func TestTokenAttrs(t *testing.T) {
	if got := cFG.fillAttr(""); got != `class="fg" fill="#eef3fb"` {
		t.Errorf("opaque fill attr = %s", got)
	}
	if got := cPanel.fillAttr(""); got != `class="panel" fill="#0e121c" fill-opacity="0.42"` {
		t.Errorf("alpha fill attr = %s", got)
	}
	if got := cDim.fillAttr("lit"); got != `class="dim lit" fill="#c8dcff" fill-opacity="0.14"` {
		t.Errorf("motion fill attr = %s", got)
	}
	if got := cLine.strokeAttr(""); got != `class="line-s" stroke="#c8dcff" stroke-opacity="0.09"` {
		t.Errorf("stroke attr = %s", got)
	}
}

func TestCosmicFrame(t *testing.T) {
	svg := cosmicOpen(120, `a<b>&"c"`) + cosmicClose(120)
	assertValidXML(t, []byte(svg))
	for _, want := range []string{
		`width="840" height="120" viewBox="0 0 840 120"`, `aria-label="a&lt;b&gt;&amp;&quot;c&quot;"`,
		`<filter id="glow" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="2.2"`,
		`<pattern id="grid" width="24" height="24" patternUnits="userSpaceOnUse"><circle cx="12" cy="12" r="1" class="grid"`,
		`<clipPath id="frame"><rect width="840" height="120" rx="24"/>`, `<g clip-path="url(#frame)">`,
		`class="bg" fill="#020306"`, `fill="url(#grid)"`,
		`<rect x="0.5" y="0.5" width="839" height="119" rx="23.5" fill="none" class="line-s"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("frame missing %q", want)
		}
	}
	for _, bad := range []string{"<script", "<foreignObject", "<animate", "@import", "@font-face", "http://fonts", "https://"} {
		if strings.Contains(svg, bad) {
			t.Errorf("frame contains forbidden %q", bad)
		}
	}
}

func TestCard(t *testing.T) {
	c := card(24, 96, 378, 196)
	assertValidXML(t, []byte("<g>"+c+"</g>"))
	for _, want := range []string{
		`<rect x="24" y="96" width="378" height="196" rx="20" class="panel"`,
		`<rect x="24.5" y="96.5" width="377" height="195" rx="19.5" fill="none" class="line-s"`,
	} {
		if !strings.Contains(c, want) {
			t.Errorf("card missing %q in %s", want, c)
		}
	}
}

func TestCtextAndLabel(t *testing.T) {
	got := ctext(10, 20.5, cAcc, cText{size: 15, weight: 700, spacing: 1.2, anchor: "end"}, `a<&>"`)
	for _, want := range []string{`x="10" y="20.5"`, `class="acc" fill="#8ec5ff"`, `font-size="15"`, `font-weight="700"`,
		`letter-spacing="1.2"`, `text-anchor="end"`, "&apos;Space Mono&apos;", "a&lt;&amp;&gt;&quot;"} {
		if !strings.Contains(got, want) {
			t.Errorf("ctext missing %q in %s", want, got)
		}
	}
	sans := ctext(0, 0, cFG, cText{size: 13, sans: true}, "x")
	if !strings.Contains(sans, "&apos;Be Vietnam Pro&apos;") {
		t.Errorf("sans text must use the sans stack: %s", sans)
	}
	for _, bad := range []string{"font-weight", "letter-spacing", "text-anchor"} {
		if strings.Contains(sans, bad) {
			t.Errorf("plain text should not carry %q", bad)
		}
	}
	l := clabel(1, 2, "commits", "")
	if !strings.Contains(l, ">COMMITS<") || !strings.Contains(l, `class="mute"`) || !strings.Contains(l, `font-size="10"`) || !strings.Contains(l, `letter-spacing="1.2"`) {
		t.Errorf("label style wrong: %s", l)
	}
}

func TestTextWidthEstimates(t *testing.T) {
	if got := (cText{size: 10, spacing: 1.2}).width("abcd"); got != 4*7.2 {
		t.Errorf("mono width = %v", got)
	}
	if got := (cText{size: 20, sans: true}).width("ab"); got != 2*11 {
		t.Errorf("sans width = %v", got)
	}
	if (cText{size: 10}).fit(-1) != 0 || (cText{size: 10}).fit(60) != 10 {
		t.Error("fit wrong")
	}
}

func TestDotCircle(t *testing.T) {
	lit := dotCircle(47, 258, 3, cFG, "lit", 325)
	if lit != `<circle cx="47" cy="258" r="3" class="fg lit" fill="#eef3fb" style="animation-delay:325ms"/>` {
		t.Errorf("lit dot = %s", lit)
	}
	blink := dotCircle(1.25, 2, 3.5, cEmber, "blink", 99)
	if !strings.Contains(blink, `class="ember blink"`) || strings.Contains(blink, "animation-delay") {
		t.Errorf("blink dot = %s", blink)
	}
	if plain := dotCircle(1, 2, 3, cDim, "", 0); strings.Contains(plain, "style=") || !strings.Contains(plain, `class="dim"`) {
		t.Errorf("plain dot = %s", plain)
	}
	if g := glowWrap("x"); g != `<g filter="url(#glow)">x</g>` {
		t.Errorf("glowWrap = %s", g)
	}
}

func TestGlyphTableShape(t *testing.T) {
	widths := map[rune]int{'.': 1, ':': 1, '-': 3, ' ': 2}
	for r, g := range glyphs {
		want := 5
		if w, ok := widths[r]; ok {
			want = w
		}
		for row, bits := range g {
			if len(bits) != want {
				t.Errorf("glyph %q row %d has %d cols, want %d", r, row, len(bits), want)
			}
		}
	}
	for _, r := range "0123456789KM/-.: " {
		if _, ok := glyphs[r]; !ok {
			t.Errorf("missing glyph %q", r)
		}
	}
}

func TestLedWidthAndDots(t *testing.T) {
	tests := []struct {
		s     string
		pitch float64
		width float64
		dots  int
	}{
		{"1", 9, 45, 10},
		{"0", 5, 25, 16},
		{"01.01", 5, 125, 16 + 10 + 1 + 16 + 10},
		{"--.--", 5, (3 + 3 + 1 + 3 + 3 + 4) * 5, 3*4 + 1},
		{"1234", 9, (20 + 3) * 9, 10 + 14 + 14 + 14},
		{"", 9, 0, 0},
	}
	for _, tt := range tests {
		if got := ledWidth(tt.s, tt.pitch); got != tt.width {
			t.Errorf("ledWidth(%q) = %v, want %v", tt.s, got, tt.width)
		}
		g := led(0, 0, tt.s, tt.pitch, 1, cFG, "")
		if got := strings.Count(g, "<circle"); got != tt.dots {
			t.Errorf("led(%q) has %d dots, want %d", tt.s, got, tt.dots)
		}
	}
}

func TestLedPlacement(t *testing.T) {
	g := led(44, 140, "1", 9, 3.4, cFG, "halo")
	assertValidXML(t, []byte(g))
	if !strings.HasPrefix(g, `<g class="fg halo" fill="#eef3fb">`) {
		t.Errorf("led group attrs wrong: %s", g)
	}
	// "1" row 0 = 00100: lit dot at col 2 -> cx 44+2*9+4.5, cy 140+4.5.
	if !strings.Contains(g, `<circle cx="66.5" cy="144.5" r="3.4"/>`) {
		t.Errorf("first dot misplaced: %s", g)
	}
	// Second glyph starts after 5 cols + 1 gap.
	g2 := led(0, 0, "11", 10, 1, cFG, "")
	if !strings.Contains(g2, `cx="85" cy="5"`) {
		t.Errorf("second glyph misplaced: %s", g2)
	}
}

func TestLedCompact(t *testing.T) {
	tests := []struct {
		n, max int
		want   string
	}{
		{0, 6, "0"}, {-5, 6, "0"}, {1234, 6, "1234"}, {999999, 6, "999999"},
		{1000000, 6, "1.0M"}, {1234567, 6, "1.2M"}, {12345678, 6, "12M"}, {123456789, 6, "123M"},
		{99999, 5, "99999"}, {123456, 5, "123K"}, {999999, 5, "999K"}, {1234567, 5, "1.2M"},
	}
	for _, tt := range tests {
		got := ledCompact(tt.n, tt.max)
		if got != tt.want {
			t.Errorf("ledCompact(%d, %d) = %q, want %q", tt.n, tt.max, got, tt.want)
		}
		if len(got) > tt.max {
			t.Errorf("ledCompact(%d, %d) = %q exceeds capacity", tt.n, tt.max, got)
		}
	}
}
