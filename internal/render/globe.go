package render

import (
	"fmt"
	"math"
	"strings"
)

// Wireframe globe behind the dashboard bento (SPEC §4 Globe, ADR-6).

const (
	globeCX      = 430
	globeCY      = 318
	globeR       = 205
	globeTilt    = 22 // degrees about the x-axis, north pole toward viewer
	globeSamples = 96 // samples per meridian / parallel
	haloScale    = 1.35
	satelliteR   = 2.6
)

// globeOrbit is a dashed orbit ring (radii as multiples of R) with one
// satellite at a fixed ellipse parameter.
type globeOrbit struct {
	rxK, ryK float64
	rotDeg   float64
	dash     string
	width    float64
	satDeg   float64
}

var globeOrbits = []globeOrbit{
	{rxK: 1.6, ryK: 0.42, rotDeg: -14, dash: "2 8", width: 1.2, satDeg: 200},
	{rxK: 1.3, ryK: 0.72, rotDeg: 24, dash: "1 10", width: 1, satDeg: 330},
}

// globeParallels are the latitudes (degrees) of the drawn parallels.
var globeParallels = []float64{-60, -30, 0, 30, 60}

// globePoint is a projected sample: screen x/y plus depth z' (>= 0 = front).
type globePoint struct{ x, y, z float64 }

// globeProject projects (lat, lon) in radians orthographically onto the
// screen with the sphere tilted by t radians about the x-axis.
func globeProject(cx, cy, r, t, lat, lon float64) globePoint {
	x := r * math.Cos(lat) * math.Sin(lon)
	y := r * math.Sin(lat)
	z := r * math.Cos(lat) * math.Cos(lon)
	y2 := y*math.Cos(t) - z*math.Sin(t)
	z2 := y*math.Sin(t) + z*math.Cos(t)
	return globePoint{cx + x, cy - y2, z2}
}

// splitFrontBack splits a sampled polyline into front (z' >= 0) and back
// segments. The sample where visibility flips closes the current segment
// and opens the next one, so segments join without gaps.
func splitFrontBack(pts []globePoint) (front, back [][]globePoint) {
	var cur []globePoint
	curFront, started := false, false
	for _, p := range pts {
		f := p.z >= 0
		if started && f != curFront {
			cur = append(cur, p)
			if curFront {
				front = append(front, cur)
			} else {
				back = append(back, cur)
			}
			cur = []globePoint{p}
		} else {
			cur = append(cur, p)
		}
		curFront, started = f, true
	}
	if len(cur) > 0 {
		if curFront {
			front = append(front, cur)
		} else {
			back = append(back, cur)
		}
	}
	return front, back
}

// globeSegments samples 8 meridians (full great circles every 22.5°) and
// the parallels, returning the front and back segments.
func globeSegments(cx, cy, r, t float64) (front, back [][]globePoint) {
	add := func(pts []globePoint) {
		f, b := splitFrontBack(pts)
		front = append(front, f...)
		back = append(back, b...)
	}
	for k := range 8 {
		lon := float64(k) * 22.5 * math.Pi / 180
		pts := make([]globePoint, 0, globeSamples+1)
		for i := range globeSamples + 1 {
			a := 2 * math.Pi * float64(i) / globeSamples
			lo := lon
			if math.Cos(a) < 0 {
				lo += math.Pi
			}
			pts = append(pts, globeProject(cx, cy, r, t, math.Asin(math.Sin(a)), lo))
		}
		add(pts)
	}
	for _, latDeg := range globeParallels {
		lat := latDeg * math.Pi / 180
		pts := make([]globePoint, 0, globeSamples+1)
		for i := range globeSamples + 1 {
			pts = append(pts, globeProject(cx, cy, r, t, lat, 2*math.Pi*float64(i)/globeSamples))
		}
		add(pts)
	}
	return front, back
}

// pathData renders segments as "M x,y L x,y ..." with %.1f coordinates;
// single-point segments are skipped.
func pathData(segs [][]globePoint) string {
	var b strings.Builder
	for _, s := range segs {
		if len(s) < 2 {
			continue
		}
		for i, p := range s {
			if i == 0 {
				b.WriteByte('M')
			} else {
				b.WriteByte('L')
			}
			fmt.Fprintf(&b, "%.1f,%.1f", p.x, p.y)
		}
	}
	return b.String()
}

// satellitePos returns the screen position of ellipse parameter deg on an
// ellipse centered at (cx, cy) and rotated by rotDeg.
func satellitePos(cx, cy, rx, ry, rotDeg, deg float64) (float64, float64) {
	a := deg * math.Pi / 180
	px, py := rx*math.Cos(a), ry*math.Sin(a)
	rot := rotDeg * math.Pi / 180
	return cx + px*math.Cos(rot) - py*math.Sin(rot), cy + px*math.Sin(rot) + py*math.Cos(rot)
}

// globe renders the wireframe globe group: radial halo, back lines, front
// lines, outline, flowing orbit rings and blinking satellites.
func globe(cx, cy, r, tiltDeg float64) string {
	front, back := globeSegments(cx, cy, r, tiltDeg*math.Pi/180)
	var b strings.Builder
	b.WriteString(`<g id="globe">`)
	fmt.Fprintf(&b, `<radialGradient id="halo"><stop offset="0" stop-color="%s" stop-opacity=".10"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`,
		cAcc.dark, cAcc.dark)
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="url(#halo)"/>`, fnum(cx), fnum(cy), fnum(r*haloScale))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke-width="1" %s/>`, pathData(back), cGB.strokeAttr(""))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke-width="1" %s/>`, pathData(front), cGF.strokeAttr(""))
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke-width="1" %s/>`, fnum(cx), fnum(cy), fnum(r), cGF.strokeAttr(""))
	for _, o := range globeOrbits {
		fmt.Fprintf(&b, `<ellipse cx="%s" cy="%s" rx="%s" ry="%s" transform="rotate(%s %s %s)" fill="none" stroke-width="%s" stroke-dasharray="%s" stroke-linecap="round" %s/>`,
			fnum(cx), fnum(cy), fnum(r*o.rxK), fnum(r*o.ryK), fnum(o.rotDeg), fnum(cx), fnum(cy),
			fnum(o.width), o.dash, cOrb.strokeAttr("flow"))
	}
	for _, o := range globeOrbits {
		sx, sy := satellitePos(cx, cy, r*o.rxK, r*o.ryK, o.rotDeg, o.satDeg)
		b.WriteString(glowWrap(dotCircle(sx, sy, satelliteR, cAcc, "blink", 0)))
	}
	b.WriteString("</g>\n")
	return b.String()
}
