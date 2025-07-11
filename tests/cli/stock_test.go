package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestStock(t *testing.T) {
	mill := bridgeFile(t, millLane)
	thin := strings.Replace(strings.Replace(millLane, `"thickness": "450 mm"`, `"thickness": "300 mm"`, 1), "Mill Lane Bridge", "Ford Bridge", 1)
	// a basket handle arch whose ring is too thin to carry its own fill
	flat := `{"name": "Flat Bridge", "arch": {"shape": "three-centred", "span": "10 m", "rise": "3 m"},
	  "ring": {"thickness": "420 mm", "width": "5 m"}, "fill": {"depth": "450 mm", "surfacing": "100 mm"}}`
	r := run("stock", "--step", "1", mill, bridgeFile(t, thin), bridgeFile(t, flat))
	if r.code != cli.Findings || !strings.Contains(r.out, "3 bridges for a 11.5 t axle, the weakest first") ||
		!strings.Contains(r.out, "2 found wanting, 0 could not be read") {
		t.Fatalf("%+v", r)
	}
	// the one that cannot stand first, the thin ring next, Mill Lane last
	flatAt, fordAt, millAt := strings.Index(r.out, "Flat Bridge"), strings.Index(r.out, "Ford Bridge"), strings.Index(r.out, "Mill Lane Bridge")
	if !(flatAt < fordAt && fordAt < millAt) || !strings.Contains(r.out, "cannot stand") {
		t.Errorf("out of order:\n%s", r.out)
	}
	c := run("stock", "--csv", "--axle", "1t", "--step", "1", mill)
	lines := strings.Split(strings.TrimSpace(c.out), "\n")
	if c.code != cli.OK || len(lines) != 2 || lines[0] != "bridge,file,span m,mexe t,collapse,found wanting" || !strings.HasSuffix(lines[1], ",0") {
		t.Errorf("%+v", c)
	}
	missing := run("stock", "--step", "1", mill, "no-such-bridge.json")
	if missing.code != cli.Failed || !strings.Contains(missing.out, "cannot be read") || strings.Index(missing.out, "no-such-bridge") > strings.Index(missing.out, "Mill Lane") {
		t.Errorf("%+v", missing)
	}
	for _, bad := range [][]string{{"stock"}, {"stock", "--axle", "x", mill}, {"stock", "--step", "0", mill}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestStockForAVehicle(t *testing.T) {
	mill := bridgeFile(t, millLane)
	r := run("stock", "--vehicle", "18t lorry", "--step", "1", mill)
	if r.code != cli.OK || !strings.HasPrefix(r.out, "1 bridges for the 18t lorry, the weakest first\n") {
		t.Errorf("%+v", r)
	}
	if r := run("stock", "--vehicle", "milk tanker", mill); r.code != cli.Usage {
		t.Errorf("a vehicle only one bridge file could add: %+v", r)
	}
}
