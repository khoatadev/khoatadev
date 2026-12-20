package render

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/khoatadev/khoatadev/internal/config"
	"github.com/khoatadev/khoatadev/internal/github"
)

// withoutGlobe returns svg with the globe group removed (fails if absent).
func withoutGlobe(t *testing.T, svg string) string {
	t.Helper()
	g := globe(globeCX, globeCY, globeR, globeTilt)
	if !strings.Contains(svg, g) {
		t.Fatal("svg does not contain the globe group")
	}
	return strings.Replace(svg, g, "", 1)
}

// globeElements decodes the globe group and returns its start elements.
func globeElements(t *testing.T) []xml.StartElement {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader([]byte(globe(globeCX, globeCY, globeR, globeTilt))))
	var out []xml.StartElement
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatalf("invalid globe XML: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			out = append(out, se.Copy())
		}
	}
}

func attrOf(se xml.StartElement, name string) string {
	for _, a := range se.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func attrNum(t *testing.T, se xml.StartElement, name string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(attrOf(se, name), 64)
	if err != nil {
		t.Fatalf("<%s> attr %s: %v", se.Name.Local, name, err)
	}
	return v
}

func TestGlobeDeterministicAndValid(t *testing.T) {
	a := globe(globeCX, globeCY, globeR, globeTilt)
	b := globe(globeCX, globeCY, globeR, globeTilt)
	if a != b {
		t.Fatal("globe output must be deterministic")
	}
	assertValidXML(t, []byte(a))
	stats := github.OfflineFixture()
	if Dashboard(testConfig(), stats) != Dashboard(testConfig(), stats) {
		t.Fatal("dashboard output must be deterministic")
	}
	for _, bad := range []string{"NaN", "Inf", "<animate", "<script"} {
		if strings.Contains(a, bad) {
			t.Errorf("globe contains %q", bad)
		}
	}
}

func TestGlobeProjection(t *testing.T) {
	tilt := float64(globeTilt) * math.Pi / 180
	eq := globeProject(globeCX, globeCY, globeR, tilt, 0, 0)
	if eq.z <= 0 {
		t.Errorf("equator at lon 0 must be in front, z' = %v", eq.z)
	}
	np := globeProject(globeCX, globeCY, globeR, tilt, math.Pi/2, 0)
	wantY := globeCY - globeR*math.Cos(tilt)
	if math.Abs(np.x-globeCX) > 1e-9 || math.Abs(np.y-wantY) > 1e-9 {
		t.Errorf("north pole = (%v, %v), want (%v, %v)", np.x, np.y, float64(globeCX), wantY)
	}
	if np.z <= 0 {
		t.Errorf("north pole must lean toward the viewer, z' = %v", np.z)
	}
	// Every sample lies on the sphere outline disc.
	front, back := globeSegments(globeCX, globeCY, globeR, tilt)
	for _, segs := range [][][]globePoint{front, back} {
		for _, s := range segs {
			for _, p := range s {
				if d := math.Hypot(p.x-globeCX, p.y-globeCY); d > globeR+1e-6 {
					t.Fatalf("sample (%v, %v) outside the globe disc (d = %v)", p.x, p.y, d)
				}
			}
		}
	}
}

func TestSplitFrontBack(t *testing.T) {
	pts := []globePoint{{0, 0, 1}, {1, 0, 1}, {2, 0, -1}, {3, 0, -1}, {4, 0, 1}}
	front, back := splitFrontBack(pts)
	if len(front) != 2 || len(back) != 1 {
		t.Fatalf("got %d front / %d back segments, want 2 / 1", len(front), len(back))
	}
	if len(front[0]) != 3 || len(back[0]) != 3 || len(front[1]) != 1 {
		t.Errorf("segment lengths = %d,%d,%d; want 3,3,1 (flip sample shared)", len(front[0]), len(back[0]), len(front[1]))
	}
}

func TestGlobeElements(t *testing.T) {
	var paths, ellipses, sats []xml.StartElement
	var halo, outline bool
	for _, se := range globeElements(t) {
		switch se.Name.Local {
		case "path":
			paths = append(paths, se)
		case "ellipse":
			ellipses = append(ellipses, se)
		case "radialGradient":
			halo = attrOf(se, "id") == "halo"
		case "circle":
			switch {
			case attrOf(se, "fill") == "url(#halo)":
				if r := attrNum(t, se, "r"); math.Abs(r-globeR*haloScale) > 0.01 {
					t.Errorf("halo r = %v, want %v", r, globeR*haloScale)
				}
			case attrOf(se, "class") == "gf-s":
				outline = attrNum(t, se, "r") == globeR
			case attrOf(se, "class") == "acc blink":
				sats = append(sats, se)
			}
		}
	}
	if !halo || !outline {
		t.Errorf("halo gradient = %v, outline circle = %v; want both", halo, outline)
	}
	if len(paths) != 2 {
		t.Fatalf("want 2 paths (back, front), got %d", len(paths))
	}
	for i, cls := range []string{"gb-s", "gf-s"} {
		p := paths[i]
		if attrOf(p, "class") != cls || attrOf(p, "fill") != "none" || attrOf(p, "stroke-width") != "1" {
			t.Errorf("path %d attrs = %v, want class %s, no fill, width 1", i, p.Attr, cls)
		}
		d := attrOf(p, "d")
		if !strings.HasPrefix(d, "M") || strings.Count(d, "L") < 50 {
			t.Errorf("path %s must be non-empty, got %d chars", cls, len(d))
		}
	}
	if len(ellipses) != 2 || len(sats) != 2 {
		t.Fatalf("want 2 orbits and 2 satellites, got %d / %d", len(ellipses), len(sats))
	}
	for i, e := range ellipses {
		o := globeOrbits[i]
		if attrOf(e, "class") != "orb-s flow" || attrOf(e, "stroke-dasharray") != o.dash ||
			attrOf(e, "stroke-linecap") != "round" || attrOf(e, "fill") != "none" {
			t.Errorf("orbit %d attrs = %v", i, e.Attr)
		}
		// Satellite must sit on its rotated ellipse (read back from the SVG).
		var rot, rcx, rcy float64
		if _, err := parseRotate(attrOf(e, "transform"), &rot, &rcx, &rcy); err != nil {
			t.Fatalf("orbit %d transform %q: %v", i, attrOf(e, "transform"), err)
		}
		cx, cy := attrNum(t, e, "cx"), attrNum(t, e, "cy")
		rx, ry := attrNum(t, e, "rx"), attrNum(t, e, "ry")
		sx, sy := attrNum(t, sats[i], "cx"), attrNum(t, sats[i], "cy")
		a := -rot * math.Pi / 180
		dx, dy := sx-cx, sy-cy
		u := dx*math.Cos(a) - dy*math.Sin(a)
		v := dx*math.Sin(a) + dy*math.Cos(a)
		th := math.Atan2(v/ry, u/rx)
		if d := math.Hypot(u-rx*math.Cos(th), v-ry*math.Sin(th)); d > 0.5 {
			t.Errorf("satellite %d is %.2f px off its ellipse", i, d)
		}
		if attrNum(t, sats[i], "r") != satelliteR {
			t.Errorf("satellite %d r = %s", i, attrOf(sats[i], "r"))
		}
	}
}

// parseRotate parses "rotate(<deg> <cx> <cy>)".
func parseRotate(s string, rot, cx, cy *float64) (int, error) {
	f := strings.Fields(strings.TrimSuffix(strings.TrimPrefix(s, "rotate("), ")"))
	n := 0
	for i, p := range []*float64{rot, cx, cy} {
		if i >= len(f) {
			return n, io.ErrUnexpectedEOF
		}
		v, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return n, err
		}
		*p = v
		n++
	}
	return n, nil
}

func TestDashboardGlobeUnderCardsAndFixed(t *testing.T) {
	svg := Dashboard(testConfig(), github.OfflineFixture())
	assertValidXML(t, []byte(svg))
	g, c := strings.Index(svg, `<g id="globe">`), strings.Index(svg, `class="panel"`)
	clip := strings.Index(svg, `<g clip-path="url(#frame)">`)
	if g < 0 || c < 0 || !(clip < g && g < c) {
		t.Errorf("globe (%d) must be inside the clip group (%d) and precede the first card (%d)", g, clip, c)
	}
	if len(svg) >= 120*1024 {
		t.Errorf("dashboard size = %d bytes, want < 120 KB", len(svg))
	}
	cfg := testConfig()
	for i := len(cfg.Specs); i < 8; i++ {
		cfg.Specs = append(cfg.Specs, config.Spec{Key: "k", Value: "v"})
	}
	tall := Dashboard(cfg, github.OfflineFixture())
	if !strings.Contains(tall, `<g id="globe">`) || withoutGlobe(t, tall) == tall {
		t.Error("taller dashboard must draw the same globe at the same position")
	}
}

func TestGlobeHaloLightOverride(t *testing.T) {
	style := cosmicStyle()
	light := style[strings.Index(style, "@media (prefers-color-scheme: light){"):]
	if !strings.Contains(light, "#halo stop{stop-color:"+cAcc.light+"}") {
		t.Error("light media must recolor the globe halo gradient")
	}
}
