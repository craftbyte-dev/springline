package cli_test

import (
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
	thin := `{"arch": {"span": "6 m", "rise": "1.5 m"}, "ring": {"thickness": "60 mm"}}`
	if r := run("bricks", bridgeFile(t, thin)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
