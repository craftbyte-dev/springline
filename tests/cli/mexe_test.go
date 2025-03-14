package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestMexeAssessment(t *testing.T) {
	r := run("mexe", bridgeFile(t, millLane))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"provisional axle load", "profile factor", "barrel 1.00, fill 0.70", "fair mortar", "modified axle load"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	if r := run("mexe", "--required", "200", bridgeFile(t, millLane)); r.code != cli.Findings || !strings.Contains(r.out, "below the 200.0 t") {
		t.Errorf("%+v", r)
	}
}

func TestMexeFromTheFile(t *testing.T) {
	text := strings.Replace(millLane, `"analysis"`, `"mexe": {"barrel": 1.2, "fill": 0.5, "condition": 0.8, "joints": {"width": "15 mm", "pointing": "20 mm", "mortar": "poor"}}, "analysis"`, 1)
	r := run("mexe", bridgeFile(t, text))
	if r.code != cli.OK || !strings.Contains(r.out, "barrel 1.20, fill 0.50") || !strings.Contains(r.out, "condition factor           0.80") {
		t.Errorf("%+v", r)
	}
	bad := strings.Replace(millLane, `"analysis"`, `"mexe": {"joints": {"mortar": "dust"}}, "analysis"`, 1)
	if r := run("mexe", bridgeFile(t, bad)); r.code != cli.Failed || !strings.Contains(r.err, "mortar is good, fair or poor") {
		t.Errorf("%+v", r)
	}
	width := strings.Replace(millLane, `"analysis"`, `"mexe": {"joints": {"width": "wide"}}, "analysis"`, 1)
	if r := run("mexe", bridgeFile(t, width)); r.code != cli.Failed || !strings.Contains(r.err, "mexe.joints.width") {
		t.Errorf("%+v", r)
	}
	pointing := strings.Replace(millLane, `"analysis"`, `"mexe": {"joints": {"pointing": "deep"}}, "analysis"`, 1)
	if r := run("mexe", bridgeFile(t, pointing)); r.code != cli.Failed || !strings.Contains(r.err, "mexe.joints.pointing") {
		t.Errorf("%+v", r)
	}
}
