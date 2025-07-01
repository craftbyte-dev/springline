package cli_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestLoadsTable(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("loads", path)
	if r.code != cli.OK || !strings.HasPrefix(r.out, "Mill Lane Bridge, per metre of the barrel\n") || strings.Contains(r.out, "the axles") {
		t.Fatalf("%+v", r)
	}
	c := run("loads", "--csv", "--axle", "2:11.5t", path)
	lines := strings.Split(strings.TrimSpace(c.out), "\n")
	if c.code != cli.OK || len(lines) != 25 || lines[0] != "voussoir,x m,self kN/m,fill kN/m,live kN/m,total kN/m" {
		t.Fatalf("%+v", c)
	}
	// the columns add up, and the axle shows only on the voussoirs near it
	var live, self float64
	for _, line := range lines[1:] {
		f := strings.Split(line, ",")
		v := make([]float64, len(f))
		for i := range f {
			v[i], _ = strconv.ParseFloat(f[i], 64)
		}
		if math.Abs(v[2]+v[3]+v[4]-v[5]) > 0.011 {
			t.Errorf("does not add up: %s", line)
		}
		if v[4] > 0 && math.Abs(v[1]-2) > 1.5 {
			t.Errorf("an axle at 2 m loads a voussoir at %v", v[1])
		}
		live += v[4]
		self += v[2]
	}
	// a whole 11.5 t axle over the 2.3 m strip Mill Lane takes for one: 1.8 m of wheel track
	// and half a metre of fill to spread through, a little lost to rounding
	if want := 11.5 * 9.80665 / 2.3; math.Abs(live-want) > 0.5 {
		t.Errorf("live loads sum to %v, want %v", live, want)
	}
	if self <= 0 {
		t.Error("no self weight")
	}
	if r := run("loads", "--axle", "20:11.5t", path); r.code != cli.Usage || !strings.Contains(r.err, "off the span") {
		t.Errorf("%+v", r)
	}
}
