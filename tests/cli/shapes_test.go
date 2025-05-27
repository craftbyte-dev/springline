package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestShapes(t *testing.T) {
	r := run("shapes", bridgeFile(t, millLane))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, s := range []string{"segmental", "elliptical", "parabolic", "catenary", "three-centred"} {
		if !strings.Contains(r.out, s) {
			t.Errorf("no %s in\n%s", s, r.out)
		}
	}
	// the parabola has its quarter rise at three quarters of the crown's and scores one
	for _, line := range strings.Split(r.out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "parabolic") && !strings.Contains(line, "1.00") {
			t.Errorf("%q", line)
		}
	}
	if strings.Contains(r.out, "pointed") {
		t.Error("no pointed arch rises a quarter of its span")
	}
	gothic := strings.Replace(millLane, `"shape": "segmental", "span": "8 m", "rise": "2 m"`, `"shape": "pointed", "span": "8 m", "radius": "5.125 m"`, 1)
	tall := run("shapes", bridgeFile(t, gothic))
	if !strings.Contains(tall.out, "pointed") || strings.Contains(tall.out, "segmental") {
		t.Errorf("a rise past the half span: %s", tall.out)
	}
}
