package design_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/design"
	"github.com/craftbyte-dev/springline/loads"
)

func TestRankine(t *testing.T) {
	// a 25 ft radius wants sqrt(3) ft at the crown
	if got := design.Rankine(25 * 0.3048); math.Abs(got-math.Sqrt(3)*0.3048) > 1e-12 {
		t.Errorf("%v", got)
	}
	if design.Rankine(-1) != 0 {
		t.Error("no radius")
	}
}

func TestRoundUp(t *testing.T) {
	if design.RoundUp(0.4501, 0.025) != 0.475 || design.RoundUp(0.45, 0.025) != 0.45 || design.RoundUp(0.33, 0) != 0.33 {
		t.Error("rounding")
	}
}

func TestThinnest(t *testing.T) {
	s, _ := arch.Segmental(8, 2)
	r, _ := arch.NewRing(s, 0.6, 1, 22)
	b := loads.Bridge{Ring: r, Voussoirs: 16, FillAtCrown: 0.5, FillWeight: 19, Dispersal: 26.6}
	// a made up factor that grows with the square of the thickness
	factor := func(b loads.Bridge) (float64, error) { return 10 * b.Ring.Thickness * b.Ring.Thickness, nil }
	th, f, err := design.Thinnest(b, 1.6, 0.1, 1.0, 1e-4, factor)
	if err != nil || math.Abs(th-0.4) > 2e-4 || f < 1.6 {
		t.Errorf("%v %v %v", th, f, err)
	}
	if th, _, _ := design.Thinnest(b, 0.01, 0.1, 1.0, 1e-4, factor); th != 0.1 {
		t.Errorf("the thinnest tried already passes: %v", th)
	}
	if _, _, err := design.Thinnest(b, 100, 0.1, 1.0, 1e-4, factor); !errors.Is(err, design.ErrDesign) {
		t.Error("no ring is thick enough")
	}
	if _, _, err := design.Thinnest(b, 1, 0.1, 2.0, 1e-4, factor); !errors.Is(err, design.ErrDesign) {
		t.Error("a ring above the road")
	}
	if _, _, err := design.Thinnest(b, 1, 0.5, 0.2, 1e-4, factor); !errors.Is(err, design.ErrDesign) {
		t.Error("a range backwards")
	}
}
