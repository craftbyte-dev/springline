package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestThrustAsJSON(t *testing.T) {
	r := run("thrust", "--json", "--safest", bridgeFile(t, millLane))
	var out struct {
		Bridge    string   `json:"bridge"`
		H         float64  `json:"horizontalThrust"`
		Inside    bool     `json:"inside"`
		Geometric *float64 `json:"geometricFactor"`
		Joints    []struct {
			Fraction *float64 `json:"fraction"`
		} `json:"joints"`
	}
	if r.code != cli.OK || json.Unmarshal([]byte(r.out), &out) != nil {
		t.Fatalf("%+v", r)
	}
	if out.Bridge != "Mill Lane Bridge" || out.H <= 0 || !out.Inside || out.Geometric == nil || len(out.Joints) != 25 {
		t.Errorf("%+v", out)
	}
	plain := run("thrust", "--json", bridgeFile(t, millLane))
	var p map[string]any
	if json.Unmarshal([]byte(plain.out), &p) != nil {
		t.Fatal(plain.out)
	}
	if _, has := p["geometricFactor"]; has {
		t.Error("no factor without --safest")
	}
}

func TestCollapseAsJSON(t *testing.T) {
	r := run("collapse", "--json", "--step", "0.5", "--separated", "2", bridgeFile(t, millLane))
	var out struct {
		Vehicle string  `json:"vehicle"`
		Factor  float64 `json:"factor"`
		Hinges  []struct {
			Face string `json:"face"`
		} `json:"hinges"`
	}
	if r.code != cli.OK || json.Unmarshal([]byte(r.out), &out) != nil {
		t.Fatalf("%+v", r)
	}
	if out.Vehicle != "axle" || out.Factor <= 0 || len(out.Hinges) != 4 {
		t.Errorf("%+v", out)
	}
	if r := run("collapse", "--json", "--step", "1", "--required", "1000", bridgeFile(t, millLane)); r.code != cli.Findings {
		t.Errorf("%+v", r)
	}
}
