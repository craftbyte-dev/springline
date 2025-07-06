package centering_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/centering"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func semicircle(t *testing.T) (arch.Ring, []arch.Voussoir) {
	t.Helper()
	s, _ := arch.Semicircular(10)
	r, err := arch.NewRing(s, 0.6, 1, 22)
	if err != nil {
		t.Fatal(err)
	}
	return r, r.Voussoirs(18)
}

func TestTheLowVoussoirsStandAlone(t *testing.T) {
	r, vs := semicircle(t)
	ps, err := centering.Loads(r, vs, 30)
	if err != nil {
		t.Fatal(err)
	}
	// each voussoir spans 10 degrees; beds below 30 degrees need no centering
	for i, p := range ps {
		low := math.Min(float64(i), float64(17-i)) * 10
		if !testkit.Within(p.Slope, low, 1e-3) {
			t.Errorf("voussoir %d bed at %v, want %v", i, p.Slope, low)
		}
		// the bed at 30 degrees is at the friction angle to within rounding, which differs
		// from one machine to another; it carries nothing
		if (p.Slope <= 30+1e-6) != (p.Load == 0) {
			t.Errorf("voussoir %d at %v degrees carries %v", i, p.Slope, p.Load)
		}
	}
	// the one bedded at 60 degrees: W (sin 60 - tan 30 cos 60)
	p := ps[6]
	want := p.Weight * (math.Sin(math.Pi/3) - math.Tan(math.Pi/6)*math.Cos(math.Pi/3))
	if !testkit.Within(p.Load, want, 1e-9) || !testkit.Within(p.Vertical, p.Load*math.Sin(math.Pi/3), 1e-9) {
		t.Errorf("load %v, want %v", p.Load, want)
	}
	s := centering.Sum(ps)
	if s.Free != 4 || s.Load >= s.Weight || s.Vertical > s.Load {
		t.Errorf("%+v", s)
	}
	if !testkit.Within(centering.PerRib(s, 1.5), 1.5*s.Vertical, 1e-12) {
		t.Error("per rib")
	}
}

func TestMoreFrictionLessLoad(t *testing.T) {
	r, vs := semicircle(t)
	smooth, _ := centering.Loads(r, vs, 0)
	rough, _ := centering.Loads(r, vs, 40)
	if s, q := centering.Sum(smooth), centering.Sum(rough); !(s.Load > q.Load) || s.Free != 1 {
		t.Errorf("no friction %+v, forty degrees %+v", s, q)
	}
	if _, err := centering.Loads(r, vs, 95); !errors.Is(err, centering.ErrCentering) {
		t.Error("an impossible angle of friction")
	}
}

func TestAFlatArchLeansOnItsCentering(t *testing.T) {
	s, _ := arch.Segmental(10, 1.5)
	r, _ := arch.NewRing(s, 0.5, 1, 22)
	ps, _ := centering.Loads(r, r.Voussoirs(12), 30)
	// a flat segment's beds are radial: 57 degrees at the skewbacks and upright at the
	// crown, so every voussoir leans on the centering and most of the ring with them
	sum := centering.Sum(ps)
	if sum.Free != 0 || sum.Load < 0.6*sum.Weight {
		t.Errorf("%+v", sum)
	}
	if ps[0].Slope < 55 || ps[0].Slope > 58 {
		t.Errorf("skewback at %v degrees", ps[0].Slope)
	}
}
