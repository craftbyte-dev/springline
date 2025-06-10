package cli_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestInfluence(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("influence", "--step", "1", path)
	if r.code != cli.OK || !strings.Contains(r.out, "Mill Lane Bridge under a axle of 11.5 t") || strings.Count(r.out, " least\n") != 1 {
		t.Fatalf("%+v", r)
	}
	// the least of the table is the factor collapse finds at the same step
	c := run("collapse", "--step", "1", path)
	least := r.out[strings.Index(r.out, "the least factor, ")+len("the least factor, "):]
	if f := least[:strings.Index(least, ",")]; !strings.Contains(c.out, "collapse factor "+f+" ") {
		t.Errorf("influence least %s, collapse says %s", f, c.out)
	}
	csv := run("influence", "--csv", "--step", "2", path)
	lines := strings.Split(strings.TrimSpace(csv.out), "\n")
	if lines[0] != "front axle m,collapse factor,hinge joints" || len(lines) < 4 {
		t.Fatalf("%v", lines)
	}
	// a load over the springing hardly troubles the ring; one near the quarter span does
	cells := func(i int) []string { return strings.Split(lines[i], ",") }
	end, _ := strconv.ParseFloat(cells(1)[1], 64)
	quarter, _ := strconv.ParseFloat(cells(2)[1], 64)
	if cells(1)[0] != "0.000" || cells(2)[0] != "2.000" || !(quarter < end) || len(strings.Fields(cells(2)[2])) != 4 {
		t.Errorf("%v", lines)
	}
	if r := run("influence", "--step", "0", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
