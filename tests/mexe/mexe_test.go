package mexe_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func TestProvisionalAxleLoad(t *testing.T) {
	// 740 x (0.45 + 0.5)^2 / 8^1.3
	want := 740 * 0.9025 / math.Pow(8, 1.3)
	if got := mexe.Provisional(8, 0.45, 0.5); !testkit.Within(got, want, 1e-9) {
		t.Errorf("%v, want %v", got, want)
	}
	if got := mexe.Provisional(2, 1, 1); got != mexe.Cap {
		t.Errorf("a short deep arch is capped at %v, got %v", mexe.Cap, got)
	}
}

func TestFactors(t *testing.T) {
	if mexe.SpanRiseFactor(8, 2) != 1 || mexe.SpanRiseFactor(12, 2) != 0.86 || mexe.SpanRiseFactor(30, 2) != 0.64 {
		t.Error("span over rise of 4, 6 and 15")
	}
	if f := mexe.SpanRiseFactor(9, 2); !testkit.Within(f, 0.965, 1e-12) {
		t.Errorf("span over rise of 4.5: %v", f)
	}
	// a segmental arch has its quarter rise at three quarters of the crown rise
	if f := mexe.ProfileFactor(2, 1.5); !testkit.Within(f, 1, 1e-3) {
		t.Errorf("segmental profile %v", f)
	}
	// a semi-ellipse is flatter at the crown and scores less
	if f := mexe.ProfileFactor(2, 2*math.Sqrt(3)/2); !testkit.Within(f, 2.3*math.Pow(1-math.Sqrt(3)/2, 0.6), 1e-12) || f >= 1 {
		t.Errorf("elliptical profile %v", f)
	}
	if mexe.ProfileFactor(2, 2) != 0 || mexe.ProfileFactor(2, 0.2) != 1 {
		t.Error("profile factors at the ends")
	}
	if f := mexe.MaterialFactor(1.2, 0.7, 0.45, 0.5); !testkit.Within(f, (1.2*0.45+0.7*0.5)/0.95, 1e-12) {
		t.Errorf("material %v", f)
	}
}

func TestJointFactor(t *testing.T) {
	cases := []struct {
		j    mexe.Joints
		want float64
	}{
		{mexe.Joints{Width: 0.005, Mortar: "good"}, 1},
		{mexe.Joints{Width: 0.01, Pointing: 0.01, Mortar: "fair"}, 0.9 * 0.9 * 0.9},
		{mexe.Joints{Width: 0.02, Pointing: 0.02, Mortar: "poor"}, 0.8 * 0.8 * 0.7},
		{mexe.Joints{Width: 0.02, Pointing: 0.05, Mortar: "good"}, 0.8 * 0.7},
	}
	for _, c := range cases {
		if got, err := mexe.JointFactor(c.j); err != nil || !testkit.Within(got, c.want, 1e-12) {
			t.Errorf("%+v: %v %v", c.j, got, err)
		}
	}
	if _, err := mexe.JointFactor(mexe.Joints{Mortar: "crumbling"}); !errors.Is(err, mexe.ErrMexe) {
		t.Error("an unknown mortar")
	}
}

func TestAssessment(t *testing.T) {
	a := mexe.Arch{
		Span: 8, RiseCrown: 2, RiseQuarter: 1.5, Ring: 0.45, Fill: 0.5,
		Barrel: 1.2, FillFactor: 0.7, Condition: 0.9,
		Joints: mexe.Joints{Width: 0.01, Mortar: "fair"},
	}
	r, err := mexe.Assess(a)
	if err != nil {
		t.Fatal(err)
	}
	want := r.Provisional * 1 * r.Profile * r.Material * 0.9 * 0.9 * 0.9
	if !testkit.Within(r.Modified, want, 1e-9) || r.Modified >= r.Provisional {
		t.Errorf("%+v", r)
	}
	bad := []func(*mexe.Arch){
		func(a *mexe.Arch) { a.Span = 0 },
		func(a *mexe.Arch) { a.Fill = -1 },
		func(a *mexe.Arch) { a.RiseQuarter = 3 },
		func(a *mexe.Arch) { a.Barrel = 2 },
		func(a *mexe.Arch) { a.FillFactor = 0 },
		func(a *mexe.Arch) { a.Condition = 1.2 },
		func(a *mexe.Arch) { a.Joints.Mortar = "" },
	}
	for i, f := range bad {
		b := a
		f(&b)
		if _, err := mexe.Assess(b); !errors.Is(err, mexe.ErrMexe) {
			t.Errorf("case %d: %v", i, err)
		}
	}
}
