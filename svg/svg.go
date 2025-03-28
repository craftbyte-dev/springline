// Package svg draws the elevation of an arch: the voussoirs of its ring, the road over
// it, a line of thrust and the hinges of a mechanism, scaled to fit a page.
package svg

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
)

// Drawing collects what to draw, in metres, and writes it out in pixels.
type Drawing struct {
	Title                  string
	Width                  float64 // pixels
	margin                 float64
	parts                  []part
	minX, minY, maxX, maxY float64
}

type part struct {
	kind   string // polygon, polyline, circle, text
	points []geom.Point
	style  string
	text   string
	radius float64
}

// New starts a drawing of the given width in pixels.
func New(title string, width float64) *Drawing {
	return &Drawing{Title: title, Width: width, margin: 20, minX: math.Inf(1), minY: math.Inf(1), maxX: math.Inf(-1), maxY: math.Inf(-1)}
}

func (d *Drawing) grow(ps []geom.Point) {
	for _, p := range ps {
		d.minX, d.maxX = math.Min(d.minX, p.X), math.Max(d.maxX, p.X)
		d.minY, d.maxY = math.Min(d.minY, p.Y), math.Max(d.maxY, p.Y)
	}
}

// Polygon adds a closed shape.
func (d *Drawing) Polygon(ps []geom.Point, style string) {
	d.grow(ps)
	d.parts = append(d.parts, part{kind: "polygon", points: ps, style: style})
}

// Line adds an open line through the points.
func (d *Drawing) Line(ps []geom.Point, style string) {
	d.grow(ps)
	d.parts = append(d.parts, part{kind: "polyline", points: ps, style: style})
}

// Dot adds a circle of the given radius in pixels.
func (d *Drawing) Dot(p geom.Point, radius float64, style string) {
	d.grow([]geom.Point{p})
	d.parts = append(d.parts, part{kind: "circle", points: []geom.Point{p}, radius: radius, style: style})
}

// Label adds text at a point.
func (d *Drawing) Label(p geom.Point, text, style string) {
	d.parts = append(d.parts, part{kind: "text", points: []geom.Point{p}, text: text, style: style})
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// Ring draws every voussoir of the ring and the road over it.
func (d *Drawing) Ring(r arch.Ring, pieces []arch.Voussoir, road float64) {
	for _, v := range pieces {
		const steps = 6
		var ps []geom.Point
		for k := 0; k <= steps; k++ {
			ps = append(ps, r.Shape.Point(v.T0+(v.T1-v.T0)*float64(k)/steps))
		}
		for k := steps; k >= 0; k-- {
			ps = append(ps, r.Shape.Extrados(v.T0+(v.T1-v.T0)*float64(k)/steps, r.Thickness))
		}
		d.Polygon(ps, "fill:#d9c7a3;stroke:#5b4a2f;stroke-width:1")
	}
	left := r.Shape.Extrados(0, r.Thickness)
	right := r.Shape.Extrados(1, r.Thickness)
	d.Line([]geom.Point{geom.P(left.X, road), geom.P(right.X, road)}, "fill:none;stroke:#333;stroke-width:2")
	d.Line([]geom.Point{geom.P(left.X, 0), geom.P(right.X, 0)}, "fill:none;stroke:#999;stroke-width:1;stroke-dasharray:4 3")
}

// String writes the drawing as an SVG document, y up the page as in the elevation.
func (d *Drawing) String() string {
	if math.IsInf(d.minX, 1) {
		d.minX, d.minY, d.maxX, d.maxY = 0, 0, 1, 1
	}
	spanX := math.Max(d.maxX-d.minX, 1e-9)
	scale := (d.Width - 2*d.margin) / spanX
	height := (d.maxY-d.minY)*scale + 2*d.margin + 20
	at := func(p geom.Point) (float64, float64) {
		return d.margin + (p.X-d.minX)*scale, height - d.margin - (p.Y-d.minY)*scale
	}
	r := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`+"\n", r(d.Width), r(height), r(d.Width), r(height))
	fmt.Fprintf(&b, "<title>%s</title>\n", escape(d.Title))
	for _, p := range d.parts {
		switch p.kind {
		case "polygon", "polyline":
			pts := make([]string, len(p.points))
			for i, q := range p.points {
				x, y := at(q)
				pts[i] = r(x) + "," + r(y)
			}
			fmt.Fprintf(&b, `<%s points="%s" style="%s"/>`+"\n", p.kind, strings.Join(pts, " "), p.style)
		case "circle":
			x, y := at(p.points[0])
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" style="%s"/>`+"\n", r(x), r(y), r(p.radius), p.style)
		case "text":
			x, y := at(p.points[0])
			fmt.Fprintf(&b, `<text x="%s" y="%s" style="%s">%s</text>`+"\n", r(x), r(y), p.style, escape(p.text))
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
