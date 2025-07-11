package cli_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestReport(t *testing.T) {
	r := run("report", bridgeFile(t, withAbutment(`{"height": "2.5 m", "base": "3 m", "friction": 0.8}`)))
	if r.code != cli.OK && r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"Mill Lane Bridge\n================", "geometric factor of safety", "MEXE: modified axle load", "collapse: a 11.5 t axle", "abutments: overturning"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	heavy := run("report", "--axle", "200t", bridgeFile(t, millLane))
	if heavy.code != cli.Findings || !strings.Contains(heavy.out, "found wanting:") || !strings.Contains(heavy.out, "MEXE allows") {
		t.Errorf("%+v", heavy)
	}
	light := run("report", "--axle", "1t", bridgeFile(t, millLane))
	if light.code != cli.OK || !strings.Contains(light.out, "nothing found wanting") {
		t.Errorf("%+v", light)
	}
	for _, bad := range [][]string{{"--axle", "x"}, {"--step", "0"}} {
		if r := run(append(append([]string{"report"}, bad...), bridgeFile(t, millLane))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestReportOfAWornRing(t *testing.T) {
	worn := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "mortarLoss": "60 mm"`, 1)
	r := run("report", "--axle", "1t", bridgeFile(t, worn))
	if r.code != cli.Findings || !strings.Contains(r.out, "mortar lost 60 mm deep at the soffit; the ring analysed is 390 mm") || !strings.Contains(r.out, "60 mm of mortar lost needs repointing") {
		t.Errorf("%+v", r)
	}
	slight := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "mortarLoss": "10 mm"`, 1)
	if r := run("report", "--axle", "1t", bridgeFile(t, slight)); r.code != cli.OK {
		t.Errorf("%+v", r)
	}
}

func TestReportInMarkdown(t *testing.T) {
	r := run("report", "--markdown", "--axle", "1t", bridgeFile(t, millLane))
	if r.code != cli.OK || !strings.HasPrefix(r.out, "# Mill Lane Bridge\n\n- segmental arch") || !strings.Contains(r.out, "\n## Found wanting\n\nNothing.\n") {
		t.Errorf("%+v", r)
	}
	heavy := run("report", "--markdown", "--axle", "200t", bridgeFile(t, millLane))
	if heavy.code != cli.Findings || !strings.Contains(heavy.out, "## Found wanting\n\n- MEXE allows") {
		t.Errorf("%+v", heavy)
	}
}

func TestReportNotesShallowFill(t *testing.T) {
	shallow := strings.Replace(millLane, `"depth": "500 mm"`, `"depth": "200 mm"`, 1)
	r := run("report", "--axle", "1t", bridgeFile(t, shallow))
	if !strings.Contains(r.out, "note: only 200 mm of fill over the crown") {
		t.Errorf("%+v", r)
	}
	ring := run("ring", bridgeFile(t, shallow))
	if ring.code != cli.OK || !strings.Contains(ring.out, "note         only 200 mm") {
		t.Errorf("%+v", ring)
	}
	if r := run("ring", bridgeFile(t, millLane)); strings.Contains(r.out, "note") {
		t.Errorf("Mill Lane has fill enough: %s", r.out)
	}
}

func TestReportAsJSON(t *testing.T) {
	var got struct {
		Name      string
		Span      float64
		Axle      float64  `json:"axleTonnes"`
		Geometric *float64 `json:"geometricFactor"`
		Mexe      *float64 `json:"mexeTonnes"`
		Collapse  *float64 `json:"collapseFactor"`
		Required  *float64 `json:"collapseRequired"`
		Abutments *struct{ Overturning *float64 }
		Notes     []string
		Wanting   []string `json:"foundWanting"`
	}
	r := run("report", "--json", "--axle", "1t", "--step", "1", bridgeFile(t, withAbutment(`{"height": "2.5 m", "base": "3 m", "friction": 0.8}`)))
	if err := json.Unmarshal([]byte(r.out), &got); err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	if got.Name != "Mill Lane Bridge" || got.Span != 8 || got.Axle != 1 || got.Geometric == nil || got.Mexe == nil ||
		got.Collapse == nil || got.Required == nil || math.Abs(*got.Required-3.3) > 1e-9 || got.Abutments == nil || got.Abutments.Overturning == nil {
		t.Errorf("%s", r.out)
	}
	if got.Notes == nil || got.Wanting == nil || !strings.Contains(r.out, `"foundWanting": [`) {
		t.Errorf("empty lists come out as null: %s", r.out)
	}
	// a ring that cannot stand has no collapse figure and no abutments in its report
	flat := `{"name": "Flat Arch", "arch": {"shape": "three-centred", "span": "10 m", "rise": "3 m"},
	  "ring": {"thickness": "420 mm", "width": "5 m"}, "fill": {"depth": "450 mm", "surfacing": "100 mm"}}`
	f := run("report", "--json", bridgeFile(t, flat))
	if f.code != cli.Findings || !strings.Contains(f.out, `"collapseFactor": null`) || strings.Contains(f.out, `"abutments"`) {
		t.Errorf("%+v", f)
	}
	if r := run("report", "--json", "--markdown", bridgeFile(t, millLane)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestReportForAVehicle(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("report", "--vehicle", "32t lorry", "--step", "1", path)
	if r.code != cli.OK && r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "collapse: the 32t lorry of 32.0 t fails the ring ") || !strings.Contains(r.out, "its front axle at") {
		t.Errorf("%s", r.out)
	}
	// MEXE is held against the lorry's heaviest axle, 9.5 t, not its whole weight
	if strings.Contains(r.out, "MEXE allows") {
		t.Errorf("Mill Lane takes a 9.5 t axle by MEXE: %s", r.out)
	}
	j := run("report", "--json", "--vehicle", "32t lorry", "--step", "1", path)
	var got struct {
		Vehicle string  `json:"vehicle"`
		Weight  float64 `json:"vehicleTonnes"`
		Axle    float64 `json:"axleTonnes"`
	}
	if err := json.Unmarshal([]byte(j.out), &got); err != nil || got.Vehicle != "32t lorry" || math.Abs(got.Weight-32) > 1e-9 || math.Abs(got.Axle-9.5) > 1e-9 {
		t.Errorf("%+v %v", got, err)
	}
	if r := run("report", "--vehicle", "pram", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
