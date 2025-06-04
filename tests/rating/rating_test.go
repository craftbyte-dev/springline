package rating_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/rating"
)

func TestRequired(t *testing.T) {
	if r, err := rating.Default.Required(); err != nil || math.Abs(r-3.3) > 1e-12 {
		t.Errorf("%v %v", r, err)
	}
	if _, err := (rating.Factors{Live: 0.9, Analysis: 1, Masonry: 1}).Required(); !errors.Is(err, rating.ErrRating) {
		t.Error("a factor below one")
	}
}

func TestRate(t *testing.T) {
	rs, err := rating.Rate([]string{"44t", "18t", "32t"}, []float64{440, 180, 320}, []float64{2.9, 7.1, 3.6}, rating.Default)
	if err != nil {
		t.Fatal(err)
	}
	if rs[0].Vehicle != "18t" || !rs[0].Allowed || !rs[1].Allowed || rs[2].Allowed {
		t.Errorf("%+v", rs)
	}
	if h, ok := rating.Heaviest(rs); !ok || h.Vehicle != "32t" {
		t.Errorf("%+v", h)
	}
	none, _ := rating.Rate([]string{"a"}, []float64{1}, []float64{1}, rating.Default)
	if _, ok := rating.Heaviest(none); ok {
		t.Error("nothing is allowed")
	}
	if _, err := rating.Rate([]string{"a"}, nil, nil, rating.Default); !errors.Is(err, rating.ErrRating) {
		t.Error("mismatched lists")
	}
	if _, err := rating.Rate(nil, nil, nil, rating.Factors{}); !errors.Is(err, rating.ErrRating) {
		t.Error("bad factors")
	}
}

func TestDeadLoadCases(t *testing.T) {
	if c := rating.Default.DeadCases(); len(c) != 2 || c[0] != 1 || c[1] != 1.2 {
		t.Errorf("default cases %v", c)
	}
	for _, d := range []float64{0, 1} {
		if c := (rating.Factors{Live: 1, Analysis: 1, Masonry: 1, Dead: d}).DeadCases(); len(c) != 1 || c[0] != 1 {
			t.Errorf("a dead factor of %v: %v", d, c)
		}
	}
	if _, err := (rating.Factors{Live: 1, Analysis: 1, Masonry: 1, Dead: 0.9}).Required(); !errors.Is(err, rating.ErrRating) {
		t.Error("a dead load factor below one")
	}
	// the dead load factor does not change what a vehicle needs, only where it is found
	if r, _ := (rating.Factors{Live: 1.5, Analysis: 1.1, Masonry: 2, Dead: 1.5}).Required(); math.Abs(r-3.3) > 1e-12 {
		t.Errorf("required %v", r)
	}
}

func TestWorstOfTheDeadLoadCases(t *testing.T) {
	f, d, err := rating.Worst([]float64{3.9, 4.4}, []float64{1, 1.2})
	if err != nil || f != 3.9 || d != 1 {
		t.Errorf("a dead load that steadies the arch: %v at %v, %v", f, d, err)
	}
	f, d, _ = rating.Worst([]float64{3.9, 3.1}, []float64{1, 1.2})
	if f != 3.1 || d != 1.2 {
		t.Errorf("a dead load that hurts the arch: %v at %v", f, d)
	}
	if _, _, err := rating.Worst(nil, nil); !errors.Is(err, rating.ErrRating) {
		t.Error("no cases at all")
	}
	if _, _, err := rating.Worst([]float64{1}, []float64{1, 1.2}); !errors.Is(err, rating.ErrRating) {
		t.Error("cases and factors that do not match")
	}
}
