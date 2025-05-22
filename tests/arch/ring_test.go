package arch_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func ring(t *testing.T, s *arch.Shape, thickness float64) arch.Ring {
	t.Helper()
	r, err := arch.NewRing(s, thickness, 4, 22)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRingOfASemicircle(t *testing.T) {
	r := ring(t, testkit.Must(arch.Semicircular(10)), 0.6)
	// a semicircular ring is half an annulus
	want := math.Pi / 2 * (5.6*5.6 - 5*5)
	if !testkit.Within(r.Area(), want, 1e-4) {
		t.Errorf("area %v, want %v", r.Area(), want)
	}
	if !testkit.Within(r.Weight(), want*4*22, 0.05) {
		t.Errorf("weight %v", r.Weight())
	}
	if !testkit.Within(r.ThicknessRatio(), 0.06, 1e-12) {
		t.Errorf("ratio %v", r.ThicknessRatio())
	}
	in, out := r.Joint(0)
	if !testkit.Within(in.X, 0, 1e-9) || !testkit.Within(out.X, -0.6, 1e-5) || !testkit.Within(out.Y, 0, 1e-5) {
		t.Errorf("springing joint %v %v", in, out)
	}
}

func TestVoussoirs(t *testing.T) {
	r := ring(t, testkit.Must(arch.Semicircular(10)), 0.6)
	vs := r.Voussoirs(15)
	if len(vs) != 15 || vs[0].T0 != 0 || vs[14].T1 != 1 {
		t.Fatalf("%d voussoirs from %v to %v", len(vs), vs[0].T0, vs[len(vs)-1].T1)
	}
	sum := 0.0
	for i, v := range vs {
		sum += v.Area
		if i > 0 && !testkit.Within(v.Area, vs[0].Area, 1e-6) {
			t.Errorf("voussoir %d has area %v, the first %v", i, v.Area, vs[0].Area)
		}
		if i > 0 && v.T0 != vs[i-1].T1 {
			t.Errorf("voussoir %d does not start where %d ends", i, i-1)
		}
	}
	if !testkit.Within(sum, r.Area(), 1e-4) {
		t.Errorf("voussoirs add to %v, the ring is %v", sum, r.Area())
	}
	key := vs[7]
	if !testkit.Within(key.Centroid.X, 5, 1e-9) || key.Centroid.Y <= 5 || key.Centroid.Y >= 5.6 {
		t.Errorf("keystone centroid %v", key.Centroid)
	}
	// each wedge's centroid lies inside its corners
	for _, v := range vs {
		mid := geom.Lerp(geom.Lerp(v.Corners[0], v.Corners[2], 0.5), geom.Lerp(v.Corners[1], v.Corners[3], 0.5), 0.5)
		if geom.Dist(mid, v.Centroid) > 0.1 {
			t.Errorf("voussoir %d centroid %v far from its middle %v", v.Index, v.Centroid, mid)
		}
	}
	if len(r.Voussoirs(0)) != 1 {
		t.Error("no voussoirs at all is one")
	}
}

func TestVoussoirsOfOtherShapes(t *testing.T) {
	for _, s := range []*arch.Shape{testkit.Must(arch.Segmental(12, 3)), testkit.Must(arch.Pointed(8, 8)), testkit.Must(arch.Elliptical(12, 3))} {
		r := ring(t, s, 0.5)
		vs := r.Voussoirs(10)
		total := 0.0
		for _, v := range vs {
			total += v.Weight
		}
		if !testkit.Within(total, r.Weight(), 0.01*r.Weight()) {
			t.Errorf("%s: voussoirs weigh %v, the ring %v", s.Kind, total, r.Weight())
		}
		// the two halves balance about the crown
		if !testkit.Within(vs[0].Weight, vs[9].Weight, 1e-6) || !testkit.Within(vs[0].Centroid.X, s.Span-vs[9].Centroid.X, 1e-6) {
			t.Errorf("%s: the ring is not symmetrical", s.Kind)
		}
	}
}

func TestBadRings(t *testing.T) {
	s := testkit.Must(arch.Semicircular(4))
	for _, c := range [][3]float64{{0, 4, 22}, {0.5, 0, 22}, {0.5, 4, 0}, {5, 4, 22}} {
		if _, err := arch.NewRing(s, c[0], c[1], c[2]); !errors.Is(err, arch.ErrShape) {
			t.Errorf("%v: %v", c, err)
		}
	}
}
