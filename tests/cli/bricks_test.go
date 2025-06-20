package cli_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestBricks(t *testing.T) {
	brick := `{"name": "Canal Bridge", "arch": {"shape": "segmental", "span": "6 m", "rise": "1.5 m"},
	  "ring": {"thickness": "330 mm", "width": "4 m", "masonry": "engineering brick"}}`
	r := run("bricks", bridgeFile(t, brick))
	if r.code != cli.OK || !strings.Contains(r.out, "3 half-brick rings in 330 mm") || !strings.Contains(r.out, "bricks and") {
		t.Fatalf("%+v", r)
	}
	tight := run("bricks", "--max-joint", "4 mm", bridgeFile(t, brick))
	if tight.code != cli.Findings || !strings.Contains(tight.out, "needs tapered bricks") {
		t.Errorf("%+v", tight)
	}
	if r := run("bricks", "--joint", "thin", bridgeFile(t, brick)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, "per cent over in packs of 500") || !strings.Contains(r.out, "the mortar, nhl 3.5 at 1 to 2.5: ") {
		t.Errorf("no order: %s", r.out)
	}
	// the order is a whole number of packs, more than the count
	var count, order int
	for _, line := range strings.Split(r.out, "\n") {
		fmt.Sscanf(line, "%d bricks and", &count)
		fmt.Sscanf(line, "order %d bricks", &order)
	}
	if count == 0 || order%500 != 0 || order < count {
		t.Errorf("%d bricks, ordering %d", count, order)
	}
	cement := run("bricks", "--mortar", "cement lime", "--waste", "0", "--pack", "1", bridgeFile(t, brick))
	if !strings.Contains(cement.out, fmt.Sprintf("order %d bricks, 0 per cent over in packs of 1", count)) {
		t.Errorf("%s", cement.out)
	}
	for _, bad := range [][]string{{"--mortar", "putty"}, {"--waste", "-5"}, {"--pack", "0"}} {
		if r := run(append(append([]string{"bricks"}, bad...), bridgeFile(t, brick))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
	thin := `{"arch": {"span": "6 m", "rise": "1.5 m"}, "ring": {"thickness": "60 mm"}}`
	if r := run("bricks", bridgeFile(t, thin)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
