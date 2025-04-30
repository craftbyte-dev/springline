package material_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/material"
)

func TestLookups(t *testing.T) {
	m, err := material.LookupMasonry(" Sandstone ")
	if err != nil || m.UnitWeight != 23 || m.Friction != 35 {
		t.Errorf("%+v %v", m, err)
	}
	if _, err := material.LookupMasonry("marble"); err == nil || !strings.Contains(err.Error(), "known: common brick, concrete") {
		t.Errorf("unknown masonry: %v", err)
	}
	f, err := material.LookupFill("CLAY")
	if err != nil || f.UnitWeight != 18 {
		t.Errorf("%+v %v", f, err)
	}
	if _, err := material.LookupFill("sand"); err == nil || !strings.Contains(err.Error(), "granular") {
		t.Errorf("unknown fill: %v", err)
	}
	if w, err := material.SurfacingWeight("Asphalt"); err != nil || w != 23 {
		t.Errorf("asphalt %v %v", w, err)
	}
	if _, err := material.SurfacingWeight("grass"); err == nil || !strings.Contains(err.Error(), "asphalt, concrete, gravel, setts") {
		t.Errorf("unknown surfacing: %v", err)
	}
	if len(material.MasonryNames()) != 7 || len(material.FillNames()) != 4 || material.FillNames()[0] != "clay" {
		t.Errorf("names %v %v", material.MasonryNames(), material.FillNames())
	}
}

func TestStress(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	// a centred thrust spreads evenly
	mean, peak := material.Stress(300, 0.6, 0)
	if !near(mean, 500) || !near(peak, 500) {
		t.Errorf("centred: %v %v", mean, peak)
	}
	// at the edge of the middle third the peak is twice the mean either way
	mean, peak = material.Stress(300, 0.6, -0.1)
	if !near(mean, 500) || !near(peak, 1000) {
		t.Errorf("middle third: %v %v", mean, peak)
	}
	// outside it only part of the joint bears
	_, peak = material.Stress(300, 0.6, 0.2)
	if !near(peak, 2*300/(3*0.1)) {
		t.Errorf("outside the middle third: %v", peak)
	}
	if _, peak = material.Stress(300, 0.6, 0.3); peak != 0 {
		t.Errorf("a thrust on the edge of the joint: %v", peak)
	}
	if m, p := material.Stress(300, 0, 0); m != 0 || p != 0 {
		t.Error("a joint of no depth")
	}
}

func TestCharacteristicStrength(t *testing.T) {
	// 20 N/mm2 bricks in 4 N/mm2 mortar: 0.55 x 20^0.7 x 4^0.3
	want := 0.55 * math.Pow(20, 0.7) * math.Pow(4, 0.3) * 1000
	if got := material.Characteristic(20000, 4000, 0.55); math.Abs(got-want) > 1e-9 {
		t.Errorf("%v, want %v", got, want)
	}
	if material.Characteristic(0, 4000, 0.55) != 0 || material.Characteristic(20000, 4000, 0) != 0 {
		t.Error("no strength from nothing")
	}
}
