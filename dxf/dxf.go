// Package dxf writes the elevation of an arch as a DXF drawing, the plain R12 kind every
// CAD program reads: the soffit and back of the ring as polylines, each joint as a line,
// the road and the springing line, each on a layer of its own, in metres.
package dxf

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
)

// Drawing collects entities and writes the file.
type Drawing struct {
	b      strings.Builder
	layers map[string]int
	count  int
}

// New starts a drawing.
func New() *Drawing { return &Drawing{layers: map[string]int{}} }

func (d *Drawing) pair(code int, value string) { fmt.Fprintf(&d.b, "%d\n%s\n", code, value) }

func num(v float64) string { return fmt.Sprintf("%.6f", v) }

// Line adds a straight line on a layer.
func (d *Drawing) Line(layer string, a, b geom.Point) {
	d.layers[layer]++
	d.count++
	d.pair(0, "LINE")
	d.pair(8, layer)
	d.pair(10, num(a.X))
	d.pair(20, num(a.Y))
	d.pair(30, "0.0")
	d.pair(11, num(b.X))
	d.pair(21, num(b.Y))
	d.pair(31, "0.0")
}

// Polyline adds an open polyline through the points on a layer.
func (d *Drawing) Polyline(layer string, ps []geom.Point) {
	d.layers[layer]++
	d.count++
	d.pair(0, "POLYLINE")
	d.pair(8, layer)
	d.pair(66, "1")
	d.pair(70, "0")
	for _, p := range ps {
		d.pair(0, "VERTEX")
		d.pair(8, layer)
		d.pair(10, num(p.X))
		d.pair(20, num(p.Y))
		d.pair(30, "0.0")
	}
	d.pair(0, "SEQEND")
	d.pair(8, layer)
}

// Circle adds a circle about a centre on a layer.
func (d *Drawing) Circle(layer string, c geom.Point, radius float64) {
	d.layers[layer]++
	d.count++
	d.pair(0, "CIRCLE")
	d.pair(8, layer)
	d.pair(10, num(c.X))
	d.pair(20, num(c.Y))
	d.pair(30, "0.0")
	d.pair(40, num(radius))
}

// Text adds a line of text on a layer, its bottom left corner at a point, its letters
// the given height. A DXF value is one line, so any line breaks become spaces.
func (d *Drawing) Text(layer string, at geom.Point, height float64, text string) {
	d.layers[layer]++
	d.count++
	d.pair(0, "TEXT")
	d.pair(8, layer)
	d.pair(10, num(at.X))
	d.pair(20, num(at.Y))
	d.pair(30, "0.0")
	d.pair(40, num(height))
	d.pair(1, strings.Join(strings.Fields(text), " "))
}

// Ring adds the ring's soffit and back, its joints, the road and the springing line.
func (d *Drawing) Ring(r arch.Ring, pieces []arch.Voussoir, road float64) {
	const n = 200
	soffit := make([]geom.Point, n+1)
	back := make([]geom.Point, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / n
		soffit[i] = r.Shape.Point(t)
		back[i] = r.Shape.Extrados(t, r.Thickness)
	}
	d.Polyline("SOFFIT", soffit)
	d.Polyline("BACK", back)
	for _, v := range pieces {
		a, b := r.Joint(v.T0)
		d.Line("JOINTS", a, b)
	}
	a, b := r.Joint(1)
	d.Line("JOINTS", a, b)
	d.Line("ROAD", geom.P(back[0].X, road), geom.P(back[n].X, road))
	d.Line("SPRINGING", geom.P(back[0].X, 0), geom.P(back[n].X, 0))
}

// Entities is how many entities the drawing holds, and on how many layers.
func (d *Drawing) Entities() (entities, layers int) { return d.count, len(d.layers) }

// String is the whole file.
func (d *Drawing) String() string {
	var out strings.Builder
	out.WriteString("0\nSECTION\n2\nHEADER\n9\n$INSUNITS\n70\n6\n0\nENDSEC\n")
	out.WriteString("0\nSECTION\n2\nENTITIES\n")
	out.WriteString(d.b.String())
	out.WriteString("0\nENDSEC\n0\nEOF\n")
	return out.String()
}
