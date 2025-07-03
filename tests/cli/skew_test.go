package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestSkew(t *testing.T) {
	skewed := func(deg string) string {
		return strings.Replace(millLane, `"rise": "2 m"}`, `"rise": "2 m", "skew": "`+deg+`"}`, 1)
	}
	r := run("skew", bridgeFile(t, skewed("30 deg")))
	if r.code != cli.OK || !strings.Contains(r.out, "Mill Lane Bridge, skewed 30.0°") || !strings.Contains(r.out, "span 8.000 m square, 9.238 m along the road") ||
		!strings.Contains(r.out, "each face's springings lie 4.619 m apart") || !strings.Contains(r.out, "the soffit laid flat is 9.273 m round by 6.000 m along") {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "bed joints at 26.5° to the springing line") {
		t.Errorf("%s", r.out)
	}
	steep := run("skew", "--course", "100 mm", bridgeFile(t, skewed("50 deg")))
	if steep.code != cli.Findings || !strings.Contains(steep.out, "courses of 100 mm") || !strings.Contains(steep.out, "past 45 degrees") {
		t.Errorf("%+v", steep)
	}
	if sq := run("skew", bridgeFile(t, millLane)); sq.code != cli.OK || !strings.Contains(sq.out, "Mill Lane Bridge is square") {
		t.Errorf("%+v", sq)
	}
	if r := run("skew", "--course", "wide", bridgeFile(t, millLane)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
