package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestDXF(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("dxf", path)
	if r.code != cli.OK || !strings.HasSuffix(r.out, "EOF\n") || !strings.Contains(r.out, "\nTHRUST\n") {
		t.Fatalf("%v %s", r.code, r.err)
	}
	out := filepath.Join(t.TempDir(), "mill.dxf")
	if w := run("dxf", "--out", out, path); w.code != cli.OK || w.out != "wrote "+out+": 30 entities on 6 layers\n" {
		t.Errorf("%+v", w)
	}
	if w := run("dxf", "--out", filepath.Join(t.TempDir(), "x", "y.dxf"), path); w.code != cli.Failed {
		t.Errorf("%+v", w)
	}
}
