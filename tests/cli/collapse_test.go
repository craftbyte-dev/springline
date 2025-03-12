package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestCollapseUnderAnAxle(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("collapse", "--step", "0.5", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"under a axle of 11.5 t", "collapse factor", "the ring fails under", "hinge 4 at joint"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	if strings.Count(r.out, "hinge ") != 4 {
		t.Errorf("%s", r.out)
	}
}

func TestCollapseUnderALorryAndAHighBar(t *testing.T) {
	path := bridgeFile(t, millLane)
	lorry := run("collapse", "--vehicle", "32t lorry", "--step", "1", path)
	if lorry.code != cli.OK || !strings.Contains(lorry.out, "32t lorry of 32.0 t") {
		t.Errorf("%+v", lorry)
	}
	high := run("collapse", "--step", "1", "--required", "1000", path)
	if high.code != cli.Findings || !strings.Contains(high.out, "below the 1000.00 required") {
		t.Errorf("%+v", high)
	}
	for _, bad := range [][]string{{"--vehicle", "tank"}, {"--axle", "heavy"}, {"--step", "0"}} {
		if r := run(append(append([]string{"collapse"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
