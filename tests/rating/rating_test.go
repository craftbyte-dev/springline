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
