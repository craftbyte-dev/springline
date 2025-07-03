package skew_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/skew"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func TestASemicircleSkewedThirtyDegrees(t *testing.T) {
	s, err := skew.SetOut(testkit.Must(arch.Semicircular(8)), 30, 0.075)
	if err != nil {
		t.Fatal(err)
	}
	soffit := math.Pi * 4
	offset := 8 * math.Tan(math.Pi/6)
	if !testkit.Within(s.Soffit, soffit, 1e-4) || !testkit.Within(s.Offset, offset, 1e-12) || !testkit.Within(s.Along, 8/math.Cos(math.Pi/6), 1e-12) {
		t.Errorf("%+v", s)
	}
	// the beds lean atan(4.62 / 12.57), about 20.2 degrees, off the springing line
	if want := math.Atan(offset/soffit) * 180 / math.Pi; !testkit.Within(s.Coursing, want, 1e-4) || !testkit.Within(s.Coursing, 20.18, 0.01) {
		t.Errorf("coursing %v", s.Coursing)
	}
	if want := int(math.Round(math.Hypot(soffit, offset) / 0.075)); s.Courses != want || s.Hard() {
		t.Errorf("%d courses, want %d", s.Courses, want)
	}
}

func TestSquareAndSteepSkews(t *testing.T) {
	sh := testkit.Must(arch.Segmental(10, 2.5))
	square, _ := skew.SetOut(sh, 0, 0.075)
	// a square arch has its beds along the barrel and its face the soffit itself
	if square.Coursing != 0 || square.Offset != 0 || square.Face != square.Soffit || square.Along != 10 {
		t.Errorf("%+v", square)
	}
	prev := 0.0
	for _, a := range []float64{10, 20, 30, 40, 50, 60} {
		s, _ := skew.SetOut(sh, a, 0.075)
		if s.Coursing <= prev || s.Coursing >= a {
			t.Errorf("at %v degrees the beds lean %v", a, s.Coursing)
		}
		if s.Hard() != (a > 45) {
			t.Errorf("at %v degrees hard is %v", a, s.Hard())
		}
		prev = s.Coursing
	}
	for _, c := range [][2]float64{{-5, 0.075}, {90, 0.075}, {30, 0}, {30, math.Inf(1)}} {
		if _, err := skew.SetOut(sh, c[0], c[1]); !errors.Is(err, skew.ErrSkew) {
			t.Errorf("%v: %v", c, err)
		}
	}
	if _, err := skew.SetOut(nil, 10, 0.075); !errors.Is(err, skew.ErrSkew) {
		t.Error("no arch")
	}
}
