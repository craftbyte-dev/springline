package bricks_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/bricks"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func ring(t *testing.T, span, thickness float64) arch.Ring {
	t.Helper()
	s, _ := arch.Semicircular(span)
	r, err := arch.NewRing(s, thickness, 3, 20)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestThreeRingsOnASemicircle(t *testing.T) {
	r := ring(t, 4, 0.3275)
	cs, err := bricks.SetOut(r, bricks.Default)
	if err != nil || len(cs) != 3 {
		t.Fatalf("%v %v", len(cs), err)
	}
	for k, c := range cs {
		inner := 2 + c.Inner
		if !testkit.Within(c.Inner, float64(k)*0.1125, 1e-12) {
			t.Errorf("ring %d starts %v out", k+1, c.Inner)
		}
		// the joints taper: as many bricks round the back as the soffit, on a longer curve
		if !(c.BackJoint > c.SoffitJoint) || c.SoffitJoint < 0.003-1e-12 {
			t.Errorf("ring %d joints %v and %v", k+1, c.SoffitJoint, c.BackJoint)
		}
		want := int(math.Floor(math.Pi * inner / 0.068))
		if c.Bricks != want {
			t.Errorf("ring %d has %d bricks, want %d", k+1, c.Bricks, want)
		}
	}
	// a 2 m radius opens a half brick ring's back joints to about 6.5 mm beyond the soffit's
	if c := cs[0]; c.TooWide || !testkit.Within(c.BackJoint-c.SoffitJoint, 0.065*0.1025/2, 0.0005) {
		t.Errorf("first ring %+v", c)
	}
	n, mortar := bricks.Count(r, cs, bricks.Default)
	if n != (cs[0].Bricks+cs[1].Bricks+cs[2].Bricks)*14 || mortar <= 0 {
		t.Errorf("%d bricks, %v m3 of mortar", n, mortar)
	}
}

func TestATightArchNeedsTaperedBricks(t *testing.T) {
	cs, _ := bricks.SetOut(ring(t, 1.2, 0.1025), bricks.Default)
	if !cs[0].TooWide {
		t.Errorf("a 0.6 m radius opens the back joints to %v", cs[0].BackJoint)
	}
}

func TestBadSettings(t *testing.T) {
	r := ring(t, 4, 0.3)
	bad := []bricks.Setting{
		{Brick: bricks.Brick{}, Joint: 0.003, MaxJoint: 0.015},
		{Brick: bricks.Standard, Joint: 0.02, MaxJoint: 0.015},
		{Brick: bricks.Standard, Joint: -1, MaxJoint: 0.015},
	}
	for i, s := range bad {
		if _, err := bricks.SetOut(r, s); !errors.Is(err, bricks.ErrBricks) {
			t.Errorf("case %d: %v", i, err)
		}
	}
	if _, err := bricks.SetOut(ring(t, 4, 0.05), bricks.Default); !errors.Is(err, bricks.ErrBricks) {
		t.Error("a ring too thin for a brick")
	}
}
