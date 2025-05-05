package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestSetOut(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("setout", path)
	if r.code != cli.OK || strings.Count(r.out, "\n") != 2+17 {
		t.Fatalf("%+v", r)
	}
	c := run("setout", "--csv", "--step", "2 m", path)
	lines := strings.Split(strings.TrimSpace(c.out), "\n")
	if len(lines) != 6 || lines[0] != "x mm,soffit mm,back mm" || lines[3] != "4000,2000,2450" {
		t.Errorf("%v", lines)
	}
	if r := run("setout", "--step", "wide", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
