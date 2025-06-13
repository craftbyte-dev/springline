package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestCracks(t *testing.T) {
	path := bridgeFile(t, millLane)
	// a crack along the crown soffit is what spreading abutments open
	r := run("cracks", "--crack", "4:soffit", path)
	if r.code != cli.OK || !strings.Contains(r.out, "the likeliest cause is the abutments spreading apart") ||
		!strings.Contains(r.out, "1 cracks found, matched within 0.800 m") {
		t.Fatalf("%+v", r)
	}
	// cracks near the quarter points on opposite faces are a load's hinges
	traffic := run("cracks", "--crack", "2.7 m:back", "--crack", "6.2 m:soffit", "--crack", "8:back", path)
	if traffic.code != cli.OK || !strings.Contains(traffic.out, "the likeliest cause is an axle of 11.5 t failing the ring") {
		t.Errorf("%+v", traffic)
	}
	odd := run("cracks", "--crack", "2:soffit", "--tolerance", "100 mm", path)
	if odd.code != cli.Findings || !strings.Contains(odd.out, "no cause here explains the cracks") {
		t.Errorf("%+v", odd)
	}
	mixed := run("cracks", "--crack", "4:soffit", "--crack", "1.5:soffit", "--tolerance", "0.3 m", path)
	if !strings.Contains(mixed.out, "left unexplained: 1.50 m in the soffit") {
		t.Errorf("%+v", mixed)
	}
	for _, bad := range [][]string{{"cracks", path}, {"cracks", "--crack", "4", path}, {"cracks", "--crack", "4:soffit", "--tolerance", "0", path}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
