package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestSensitivity(t *testing.T) {
	r := run("sensitivity", "--step", "1", bridgeFile(t, millLane))
	if r.code != cli.OK || !strings.Contains(r.out, "collapse factor") {
		t.Fatalf("%+v", r)
	}
	for _, k := range []string{"ring thickness", "fill depth", "fill weight", "dispersal", "masonry weight"} {
		if !strings.Contains(r.out, k) {
			t.Errorf("no %q in\n%s", k, r.out)
		}
	}
	// a thicker ring carries more
	for _, line := range strings.Split(r.out, "\n") {
		if strings.Contains(line, "ring thickness") && !strings.Contains(line, "(+") {
			t.Errorf("%q", line)
		}
	}
	for _, bad := range [][]string{{"--by", "0"}, {"--by", "100"}, {"--step", "0"}, {"--axle", "x"}} {
		if r := run(append(append([]string{"sensitivity"}, bad...), bridgeFile(t, millLane))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
