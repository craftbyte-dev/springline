package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestCollapseUnderAnAxle(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("collapse", "--step", "0.5", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"under a axle of 11.5 t", "collapse factor", "the ring fails under", "hinge 4 at joint"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	if strings.Count(r.out, "hinge ") != 4 {
		t.Errorf("%s", r.out)
	}
}

func TestCollapseUnderALorryAndAHighBar(t *testing.T) {
	path := bridgeFile(t, millLane)
	lorry := run("collapse", "--vehicle", "32t lorry", "--step", "1", path)
	if lorry.code != cli.OK || !strings.Contains(lorry.out, "32t lorry of 32.0 t") {
		t.Errorf("%+v", lorry)
	}
	high := run("collapse", "--step", "1", "--required", "1000", path)
	if high.code != cli.Findings || !strings.Contains(high.out, "below the 1000.00 required") {
		t.Errorf("%+v", high)
	}
	for _, bad := range [][]string{{"--vehicle", "tank"}, {"--axle", "heavy"}, {"--step", "0"}} {
		if r := run(append(append([]string{"collapse"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestSeparatedRingsAreWeaker(t *testing.T) {
	path := bridgeFile(t, millLane)
	factor := func(r result) string {
		for _, line := range strings.Split(r.out, "\n") {
			if strings.HasPrefix(line, "collapse factor ") {
				return strings.Fields(line)[2]
			}
		}
		return ""
	}
	bonded := run("collapse", "--step", "0.5", path)
	apart := run("collapse", "--step", "0.5", "--separated", "3", path)
	if apart.code != cli.OK || !strings.Contains(apart.out, "the innermost of 3 rings apart, 150 mm thick") {
		t.Fatalf("%+v", apart)
	}
	if !(factor(apart) < factor(bonded)) {
		t.Errorf("rings apart fail at %s, bonded at %s", factor(apart), factor(bonded))
	}
	if r := run("collapse", "--separated", "0", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestBackingStrengthensTheRing(t *testing.T) {
	factor := func(text string) float64 {
		r := run("collapse", "--json", "--step", "0.5", bridgeFile(t, text))
		var out struct {
			Factor float64 `json:"factor"`
		}
		if err := json.Unmarshal([]byte(r.out), &out); err != nil {
			t.Fatalf("%v: %s %s", err, r.out, r.err)
		}
		return out.Factor
	}
	backed := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "backing": "1.2 m"`, 1)
	if plain, solid := factor(millLane), factor(backed); !(solid > plain) {
		t.Errorf("solid haunches fail at %v, loose fill at %v", solid, plain)
	}
	r := run("ring", bridgeFile(t, backed))
	if !strings.Contains(r.out, "solid to 1.200 m above the springings") {
		t.Errorf("%s", r.out)
	}
}

func TestMortarLossWeakensTheRing(t *testing.T) {
	factor := func(text string) float64 {
		r := run("collapse", "--json", "--step", "0.5", bridgeFile(t, text))
		var out struct {
			Factor float64 `json:"factor"`
		}
		if err := json.Unmarshal([]byte(r.out), &out); err != nil {
			t.Fatalf("%v: %s", err, r.err)
		}
		return out.Factor
	}
	lost := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "mortarLoss": "75 mm"`, 1)
	if whole, worn := factor(millLane), factor(lost); !(worn < whole) {
		t.Errorf("worn %v, whole %v", worn, whole)
	}
	if r := run("ring", bridgeFile(t, lost)); !strings.Contains(r.out, "75 mm at the soffit") {
		t.Errorf("%s", r.out)
	}
}

func TestConvoyOnALongSpan(t *testing.T) {
	long := strings.Replace(strings.Replace(millLane, `"span": "8 m"`, `"span": "20 m"`, 1), `"rise": "2 m"`, `"rise": "5 m"`, 1)
	r := run("collapse", "--vehicle", "18t lorry", "--convoy", "2", "--gap", "2 m", "--step", "1", bridgeFile(t, long))
	if r.code != cli.OK || !strings.Contains(r.out, "under a 2 x 18t lorry of 36.0 t") {
		t.Errorf("%+v", r)
	}
	for _, bad := range [][]string{{"--convoy", "0"}, {"--gap", "near"}} {
		if r := run(append(append([]string{"collapse"}, bad...), bridgeFile(t, millLane))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestARingThatCannotStand(t *testing.T) {
	flat := `{"name": "Flat Arch", "arch": {"shape": "three-centred", "span": "10 m", "rise": "3 m"},
	  "ring": {"thickness": "420 mm", "width": "5 m"}, "fill": {"depth": "450 mm", "surfacing": "100 mm"}}`
	r := run("collapse", "--step", "1", bridgeFile(t, flat))
	if r.code != cli.Findings || !strings.Contains(r.out, "Flat Arch cannot stand under its own weight") {
		t.Errorf("%+v", r)
	}
	// solid haunches barely help a flat crown; a thicker ring does
	thick := strings.Replace(flat, `"thickness": "420 mm"`, `"thickness": "700 mm"`, 1)
	if r := run("collapse", "--step", "1", bridgeFile(t, thick)); r.code != cli.OK || strings.Contains(r.out, "cannot stand") {
		t.Errorf("a thicker ring: %+v", r)
	}
}

func TestRatingAndReportingARingThatCannotStand(t *testing.T) {
	flat := `{"name": "Flat Arch", "arch": {"shape": "three-centred", "span": "10 m", "rise": "3 m"},
	  "ring": {"thickness": "420 mm", "width": "5 m"}, "fill": {"depth": "450 mm", "surfacing": "100 mm"}}`
	path := bridgeFile(t, flat)
	if r := run("rate", "--step", "1", path); r.code != cli.Findings || !strings.Contains(r.out, "cannot stand under its own weight") {
		t.Errorf("rate: %+v", r)
	}
	r := run("report", path)
	if r.code != cli.Findings || !strings.Contains(r.out, "nothing more is worth working out") || strings.Contains(r.out, "MEXE:") {
		t.Errorf("report: %+v", r)
	}
}
