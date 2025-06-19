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
	if w := run("dxf", "--out", out, path); w.code != cli.OK || w.out != "wrote "+out+": 31 entities on 7 layers\n" {
		t.Errorf("%+v", w)
	}
	if w := run("dxf", "--out", filepath.Join(t.TempDir(), "x", "y.dxf"), path); w.code != cli.Failed {
		t.Errorf("%+v", w)
	}
}

func TestDXFOfACollapse(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("dxf", "--collapse", "--thrust", "none", path)
	if r.code != cli.OK || strings.Contains(r.out, "\nTHRUST\n") || !strings.Contains(r.out, "\nCOLLAPSE\n") {
		t.Fatalf("%v %s", r.code, r.err)
	}
	// four hinges, each a circle and its number, and the one axle
	if strings.Count(r.out, "\nCIRCLE\n8\nHINGES\n") != 4 || strings.Count(r.out, "\nTEXT\n8\nHINGES\n") != 4 || strings.Count(r.out, "\nCIRCLE\n8\nAXLES\n") != 1 {
		t.Errorf("hinges and axles:\n%s", r.out)
	}
	if !strings.Contains(r.out, "\n1\naxle of 11.5 t fails the ring ") || !strings.Contains(r.out, "\n1\nMill Lane Bridge\n") {
		t.Error("the captions")
	}
	lorry := run("dxf", "--collapse", "--vehicle", "18t lorry", "--thrust", "safest", path)
	if lorry.code != cli.OK || strings.Count(lorry.out, "\n8\nAXLES\n") < 1 || !strings.Contains(lorry.out, "\nTHRUST\n") {
		t.Errorf("%v %s", lorry.code, lorry.err)
	}
	for _, bad := range [][]string{{"--thrust", "lowest"}, {"--collapse", "--vehicle", "pram"}} {
		if r := run(append(append([]string{"dxf"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
