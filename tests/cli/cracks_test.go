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
	// cracks near the quarter points on opposite faces are a load's hinges; Mill Lane is
	// symmetrical, and of a load and its mirror image the one from the left is reported
	traffic := run("cracks", "--crack", "1.9 m:soffit", "--crack", "5.2 m:back", "--crack", "8.3:soffit", path)
	if traffic.code != cli.OK || !strings.Contains(traffic.out, "the likeliest cause is an axle of 11.5 t failing the ring") {
		t.Errorf("%+v", traffic)
	}
	odd := run("cracks", "--crack", "3:soffit", "--tolerance", "100 mm", path)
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

func TestCracksFromTheInspection(t *testing.T) {
	text := strings.Replace(millLane, `"analysis": {"voussoirs": 24}`, `"analysis": {"voussoirs": 24},
  "inspection": {"date": "2025-03-04", "by": "A. Mason", "cracks": ["4 m:soffit"], "notes": "damp at the crown"}`, 1)
	path := bridgeFile(t, text)
	r := run("cracks", path)
	if r.code != cli.OK || !strings.Contains(r.out, "inspected 2025-03-04 by A. Mason: 1 crack recorded") ||
		!strings.Contains(r.out, "the likeliest cause is the abutments spreading apart") {
		t.Fatalf("%+v", r)
	}
	// cracks found since are added to the ones recorded
	more := run("cracks", "--crack", "7 m:soffit", path)
	if !strings.Contains(more.out, "2 cracks found") {
		t.Errorf("%+v", more)
	}
	rep := run("report", "--axle", "1t", path)
	if !strings.Contains(rep.out, "inspected 2025-03-04 by A. Mason: 1 crack recorded\n") || !strings.Contains(rep.out, "the inspector notes: damp at the crown") {
		t.Errorf("%s", rep.out)
	}
}
