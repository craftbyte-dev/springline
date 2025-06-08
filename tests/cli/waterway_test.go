package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestWaterway(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("waterway", "--springing", "1.5 m", path)
	if r.code != cli.OK || !strings.Contains(r.out, "the soffit of the crown is 3.500 m above the bed") || !strings.Contains(r.out, "full opening") {
		t.Fatalf("%+v", r)
	}
	flood := run("waterway", "--springing", "1.5 m", "--flood", "1 m", "--headroom", "2.5 m", path)
	if flood.code != cli.OK || !strings.Contains(flood.out, "8.00 m2 of water, 8.000 m wide") ||
		!strings.Contains(flood.out, "of headroom") || !strings.Contains(flood.out, "2.500 m of air under the crown") {
		t.Errorf("%+v", flood)
	}
	drowned := run("waterway", "--springing", "1.5 m", "--flood", "4 m", path)
	if drowned.code != cli.Findings || !strings.Contains(drowned.out, "drowned 0.500 m deep") {
		t.Errorf("%+v", drowned)
	}
	for _, bad := range [][]string{{"waterway", path}, {"waterway", "--springing", "high", path}, {"waterway", "--springing", "1 m", "--flood", "-2 m", path}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
