package bricks_test

import (
	"errors"
	"math"
	"strings"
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

func TestMortarMaterials(t *testing.T) {
	m, err := bricks.LookupMix(" NHL 3.5 ")
	if err != nil || m.Sand != 2.5 {
		t.Fatalf("%+v %v", m, err)
	}
	binder, bags, sand := m.Materials(1)
	// 1.3 m3 of dry parts, one in 3.5 of it lime at 700 kg/m3, the rest sand at 1600
	if !testkit.Within(binder, 1.3/3.5*700, 1e-9) || bags != 11 || !testkit.Within(sand, 1.3*2.5/3.5*1600, 1e-9) {
		t.Errorf("%v kg in %d bags, %v kg of sand", binder, bags, sand)
	}
	if b, n, s := m.Materials(0); b != 0 || n != 0 || s != 0 {
		t.Error("no mortar takes nothing")
	}
	// a richer mix takes more binder for the same mortar
	rich, _ := bricks.LookupMix("nhl 5")
	if b, _, _ := rich.Materials(1); b <= binder {
		t.Errorf("nhl 5 at 1 to 2 takes %v kg, nhl 3.5 at 1 to 2.5 %v kg", b, binder)
	}
	if _, err := bricks.LookupMix("putty"); !errors.Is(err, bricks.ErrBricks) || !strings.Contains(err.Error(), "cement lime") {
		t.Errorf("%v", err)
	}
}

func TestOrderingBricks(t *testing.T) {
	cases := []struct {
		n     int
		waste float64
		pack  int
		want  int
	}{
		{1000, 0.05, 1, 1050},
		{1000, 0.05, 500, 1500},
		{1000, 0, 500, 1000},
		{999, 0.1, 1, 1099},
		{10, -1, 1, 10},
		{0, 0.05, 500, 0},
	}
	for _, c := range cases {
		if got := bricks.Order(c.n, c.waste, c.pack); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}
