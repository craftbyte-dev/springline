package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestCompare(t *testing.T) {
	r := run("compare", bridgeFile(t, millLane))
	if r.code != cli.OK || !strings.Contains(r.out, "MEXE allows an axle of") || !strings.Contains(r.out, "the mechanism analysis allows") || !strings.Contains(r.out, "more cautious by") {
		t.Fatalf("%+v", r)
	}
	if r := run("compare", "--step", "0", bridgeFile(t, millLane)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	bad := strings.Replace(millLane, `"analysis"`, `"mexe": {"condition": 2}, "analysis"`, 1)
	if r := run("compare", bridgeFile(t, bad)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
