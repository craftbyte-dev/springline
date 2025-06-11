package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestStrengthen(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("strengthen", "--saddle", "150 mm", "--step", "1", path)
	if r.code != cli.OK || !strings.Contains(r.out, "Mill Lane Bridge with a 150 mm concrete saddle") ||
		!strings.Contains(r.out, "after  ring 600 mm, fill over the crown 350 mm") || !strings.Contains(r.out, "without it") {
		t.Fatalf("%+v", r)
	}
	thin := strings.Replace(millLane, `"thickness": "450 mm"`, `"thickness": "300 mm"`, 1)
	helped := run("strengthen", "--saddle", "350 mm", "--step", "1", bridgeFile(t, thin))
	if helped.code != cli.OK || !strings.Contains(helped.out, "brings the ring up to the 3.30 wanted") {
		t.Errorf("%+v", helped)
	}
	short := run("strengthen", "--saddle", "50 mm", "--step", "1", bridgeFile(t, thin))
	if short.code != cli.Findings || !strings.Contains(short.out, "leaves the ring below") {
		t.Errorf("%+v", short)
	}
	for _, bad := range [][]string{{"strengthen", path}, {"strengthen", "--saddle", "1 m", path}, {"strengthen", "--saddle", "thick", path},
		{"strengthen", "--saddle", "0.1", "--concrete", "x", path}, {"strengthen", "--saddle", "0.1", "--step", "0", path}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
