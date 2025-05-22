package thrust_test

import (
	"errors"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/tests/testkit"
	"github.com/craftbyte-dev/springline/thrust"
)

// selfWeight is a semicircular ring of intrados radius 5 under its own weight alone.
func selfWeight(t *testing.T, thickness float64, pieces int) thrust.Ring {
	t.Helper()
	s, _ := arch.Semicircular(10)
	ring, err := arch.NewRing(s, thickness, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	b := loads.Bridge{Ring: ring, Voussoirs: pieces, Dispersal: 26.6}
	dead, err := b.Dead()
	if err != nil {
		t.Fatal(err)
	}
	return thrust.FromBridge(ring, b.Pieces(), dead)
}

func TestMilankovitchsSemicircle(t *testing.T) {
	// a semicircle of radial joints under its own weight needs a thickness of 0.1075 of
	// its mean radius; a ring a metre thick on a 5 m intrados has 1 / 5.5 of it
	r := selfWeight(t, 1, 72)
	l, gf, err := r.Safest()
	if err != nil {
		t.Fatal(err)
	}
	want := (1 / 5.5) / 0.1075
	if !testkit.Within(gf, want, 0.04*want) {
		t.Errorf("geometric factor %v, Milankovitch gives %v", gf, want)
	}
	if !l.Inside() {
		t.Error("the safest line leaves the ring")
	}
}

func TestATooThinRingHasNoLine(t *testing.T) {
	_, gf, err := selfWeight(t, 0.4, 48).Safest()
	if err != nil || gf >= 1 {
		t.Errorf("a ring of 0.4 on 5 m has a factor of %v, below one", gf)
	}
	if _, _, err := selfWeight(t, 0.4, 48).Extremes(); !errors.Is(err, thrust.ErrThrust) {
		t.Errorf("a thin ring has no line inside it: %v", err)
	}
}

func TestLeastAndGreatestThrust(t *testing.T) {
	r := selfWeight(t, 1, 48)
	least, most, err := r.Extremes()
	if err != nil {
		t.Fatal(err)
	}
	if !(least.H < most.H) || !least.Inside() || !most.Inside() {
		t.Errorf("least %v, greatest %v", least.H, most.H)
	}
	mid, _ := r.Through(0.5, 0.5, 0.5)
	if mid.H < least.H-1e-6 || mid.H > most.H+1e-6 {
		t.Errorf("the middle line's thrust %v is outside %v to %v", mid.H, least.H, most.H)
	}
	// the least thrust touches the back of the ring at the crown
	if c := least.Crossings[24]; c.Fraction < 0.9 {
		t.Errorf("the least thrust crosses the crown at %v", c.Fraction)
	}
}

func TestParabolaIsSafeEverywhere(t *testing.T) {
	_, gf, err := parabolicRing(20, 4, 30, 40).Safest()
	if err != nil || gf < 50 {
		t.Errorf("a parabola under an even load: factor %v %v", gf, err)
	}
	if _, _, err := (thrust.Ring{}).Safest(); !errors.Is(err, thrust.ErrThrust) {
		t.Error("an empty ring")
	}
}
