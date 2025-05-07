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
