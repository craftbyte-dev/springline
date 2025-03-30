package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestDraw(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("draw", path)
	if r.code != cli.OK || !strings.HasPrefix(r.out, "<svg ") || strings.Count(r.out, "<polygon") != 24 || strings.Count(r.out, "<polyline") != 3 {
		t.Fatalf("%v %v", r.code, r.err)
	}
	if r := run("draw", "--thrust", "none", path); strings.Count(r.out, "<polyline") != 2 {
		t.Error("no thrust line")
	}
	if r := run("draw", "--thrust", "safest", path); r.code != cli.OK {
		t.Errorf("%+v", r.err)
	}
	c := run("draw", "--collapse", "--axle", "10t", path)
	if c.code != cli.OK || strings.Count(c.out, "<circle") != 5 || strings.Count(c.out, "<text") != 4 {
		t.Errorf("%v %s", c.code, c.err)
	}
	if v := run("draw", "--collapse", "--vehicle", "18t lorry", path); v.code != cli.OK || strings.Count(v.out, "<circle") < 5 {
		t.Errorf("%v %s", v.code, v.err)
	}
	out := filepath.Join(t.TempDir(), "mill.svg")
	if w := run("draw", "--out", out, path); w.code != cli.OK || w.out != "wrote "+out+"\n" {
		t.Errorf("%+v", w)
	}
	if data, err := os.ReadFile(out); err != nil || !strings.Contains(string(data), "</svg>") {
		t.Error("the file")
	}
	for _, bad := range [][]string{{"--thrust", "dotted"}, {"--collapse", "--vehicle", "cart"}, {"--collapse", "--axle", "x"}} {
		if r := run(append(append([]string{"draw"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
	if r := run("draw", "--out", filepath.Join(t.TempDir(), "no", "dir.svg"), path); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
