package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestDesign(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("design", "--step", "1", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"to carry a axle of 11.5 t with a factor of 3.30", "the thinnest ring is", "Rankine's rule for a 5.000 m radius gives", "the ring as drawn is 450 mm"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	if r := run("design", "--step", "1", "--axle", "500t", path); r.code != cli.Failed || !strings.Contains(r.err, "reaches only") {
		t.Errorf("%+v", r)
	}
	if r := run("design", "--round", "a bit", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("design", "--vehicle", "pram", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
