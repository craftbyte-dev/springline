package cli_test

import (
	"encoding/json"
	"strings"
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

func TestCSVOutput(t *testing.T) {
	path := bridgeFile(t, millLane)
	th := strings.Split(strings.TrimSpace(run("thrust", "--csv", path).out), "\n")
	if len(th) != 26 || th[0] != "joint,fraction,x,y,force kN/m,normal kN/m,shear kN/m" || !strings.HasPrefix(th[1], "0,") {
		t.Errorf("%v", th[:2])
	}
	ring := strings.Split(strings.TrimSpace(run("ring", "--voussoirs", "--csv", path).out), "\n")
	if len(ring) != 25 || ring[0] != "voussoir,centre x,centre y,area m2,self kN/m,with fill kN/m" || !strings.HasPrefix(ring[24], "24,") {
		t.Errorf("%v", ring[:2])
	}
	if r := run("ring", "--csv", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestMoreCSV(t *testing.T) {
	path := bridgeFile(t, millLane)
	rate := strings.Split(strings.TrimSpace(run("rate", "--csv", "--step", "1", path).out), "\n")
	if len(rate) != 7 || rate[0] != "vehicle,weight t,collapse factor,allowed" || !strings.HasPrefix(rate[1], "axle,11.5,") {
		t.Errorf("%v", rate)
	}
	c := strings.Split(strings.TrimSpace(run("centering", "--csv", path).out), "\n")
	if len(c) != 25 || c[0] != "voussoir,bed degrees,weight kN/m,on centering kN/m,vertical kN/m" {
		t.Errorf("%v", c[:2])
	}
}

func TestSpandrelCSV(t *testing.T) {
	rows := strings.Split(strings.TrimSpace(run("spandrel", "--csv", bridgeFile(t, millLane)).out), "\n")
	if len(rows) != 10 || rows[0] != "at m,wall high m,push kN/m,overturning,sliding" {
		t.Errorf("%v", rows)
	}
}
