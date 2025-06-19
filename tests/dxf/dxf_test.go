package dxf_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/dxf"
	"github.com/craftbyte-dev/springline/geom"
)

func TestDrawingARing(t *testing.T) {
	s, _ := arch.Segmental(8, 2)
	r, _ := arch.NewRing(s, 0.45, 6, 22)
	d := dxf.New()
	d.Ring(r, r.Voussoirs(12), 2.95)
	d.Polyline("THRUST", []geom.Point{geom.P(0, 0.2), geom.P(4, 2.2), geom.P(8, 0.2)})
	entities, layers := d.Entities()
	// two polylines for the faces, 13 joints, the road, the springing line and the thrust
	if entities != 2+13+1+1+1 || layers != 6 {
		t.Errorf("%d entities on %d layers", entities, layers)
	}
	out := d.String()
	if !strings.HasPrefix(out, "0\nSECTION\n2\nHEADER\n") || !strings.HasSuffix(out, "0\nENDSEC\n0\nEOF\n") {
		t.Error("sections")
	}
	if strings.Count(out, "\nVERTEX\n") != 201+201+3 || strings.Count(out, "\nSEQEND\n") != 3 {
		t.Errorf("%d vertices", strings.Count(out, "\nVERTEX\n"))
	}
	// group codes and values alternate line by line
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines)%2 != 0 {
		t.Error("an odd number of lines")
	}
	if !strings.Contains(out, "\n8\nROAD\n10\n") || !strings.Contains(out, "\n20\n2.950000\n") {
		t.Error("the road at its level")
	}
}

func TestCirclesAndText(t *testing.T) {
	d := dxf.New()
	d.Circle("HINGES", geom.P(2, 1.5), 0.1)
	d.Text("TITLE", geom.P(0, 3), 0.25, "Mill Lane\nBridge")
	if n, layers := d.Entities(); n != 2 || layers != 2 {
		t.Errorf("%d entities on %d layers", n, layers)
	}
	out := d.String()
	if !strings.Contains(out, "0\nCIRCLE\n8\nHINGES\n10\n2.000000\n20\n1.500000\n30\n0.0\n40\n0.100000\n") {
		t.Errorf("circle:\n%s", out)
	}
	// a value is one line in a DXF file
	if !strings.Contains(out, "0\nTEXT\n8\nTITLE\n10\n0.000000\n20\n3.000000\n30\n0.0\n40\n0.250000\n1\nMill Lane Bridge\n") {
		t.Errorf("text:\n%s", out)
	}
}
