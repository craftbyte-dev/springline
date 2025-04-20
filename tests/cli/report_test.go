package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestReport(t *testing.T) {
	r := run("report", bridgeFile(t, withAbutment(`{"height": "2.5 m", "base": "3 m", "friction": 0.8}`)))
	if r.code != cli.OK && r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"Mill Lane Bridge\n================", "geometric factor of safety", "MEXE: modified axle load", "collapse: a 11.5 t axle", "abutments: overturning"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	heavy := run("report", "--axle", "200t", bridgeFile(t, millLane))
	if heavy.code != cli.Findings || !strings.Contains(heavy.out, "found wanting:") || !strings.Contains(heavy.out, "MEXE allows") {
		t.Errorf("%+v", heavy)
	}
	light := run("report", "--axle", "1t", bridgeFile(t, millLane))
	if light.code != cli.OK || !strings.Contains(light.out, "nothing found wanting") {
		t.Errorf("%+v", light)
	}
	for _, bad := range [][]string{{"--axle", "x"}, {"--step", "0"}} {
		if r := run(append(append([]string{"report"}, bad...), bridgeFile(t, millLane))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
