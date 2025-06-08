package waterway_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/tests/testkit"
	"github.com/craftbyte-dev/springline/waterway"
)

func TestASemicircleOverTheRiver(t *testing.T) {
	o := testkit.Must(waterway.New(testkit.Must(arch.Semicircular(10)), 1.5))
	if o.Soffit() != 6.5 {
		t.Errorf("soffit %v", o.Soffit())
	}
	// the sides below the springings and half a circle of 5 m radius above them
	if want := 10*1.5 + math.Pi*25/2; !testkit.Within(o.Full(), want, 1e-3) {
		t.Errorf("full %v, want %v", o.Full(), want)
	}
	if o.Area(1) != 10 || o.Area(-1) != 0 {
		t.Errorf("below the springings %v, %v", o.Area(1), o.Area(-1))
	}
	// at the level of the centre plus 3 m the circle's chord is 8 m wide
	if w := o.Width(4.5); !testkit.Within(w, 8, 1e-6) {
		t.Errorf("width %v", w)
	}
	// the segment of the circle above a chord 3 m up
	seg := 25*math.Acos(3.0/5) - 3*4
	if want := o.Full() - seg; !testkit.Within(o.Area(4.5), want, 1e-3) {
		t.Errorf("area at 4.5 m %v, want %v", o.Area(4.5), want)
	}
	if o.Width(1) != 10 || o.Width(7) != 0 || o.Width(-0.1) != 0 {
		t.Error("widths at the ends")
	}
	if o.Freeboard(5) != 1.5 || o.Freeboard(7) != -0.5 {
		t.Error("freeboard")
	}
	if c := o.Clear(1.5, 3); !testkit.Within(c, 8, 1e-6) {
		t.Errorf("clear width for 3 m above a surface at the springings: %v", c)
	}
}

func TestAreasGrowWithTheLevel(t *testing.T) {
	for _, s := range []*arch.Shape{testkit.Must(arch.Segmental(12, 3)), testkit.Must(arch.Elliptical(12, 3)), testkit.Must(arch.Pointed(8, 8))} {
		o := testkit.Must(waterway.New(s, 2))
		prev, prevWidth := 0.0, math.Inf(1)
		for level := 0.25; level < o.Soffit()+1; level += 0.25 {
			a, w := o.Area(level), o.Width(level)
			if a < prev || w > prevWidth {
				t.Errorf("%s at %v: area %v after %v, width %v after %v", s.Kind, level, a, prev, w, prevWidth)
			}
			prev, prevWidth = a, w
		}
		if !testkit.Within(prev, o.Full(), 1e-9) {
			t.Errorf("%s: drowned area %v, full %v", s.Kind, prev, o.Full())
		}
	}
	// an ellipse holds more water than a segment of the same span and rise
	seg := testkit.Must(waterway.New(testkit.Must(arch.Segmental(12, 3)), 0))
	ell := testkit.Must(waterway.New(testkit.Must(arch.Elliptical(12, 3)), 0))
	if ell.Full() <= seg.Full() || !testkit.Within(ell.Full(), math.Pi*6*3/2, 1e-3) {
		t.Errorf("ellipse %v, segment %v", ell.Full(), seg.Full())
	}
}

func TestBadOpenings(t *testing.T) {
	s := testkit.Must(arch.Semicircular(4))
	for _, h := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := waterway.New(s, h); !errors.Is(err, waterway.ErrWaterway) {
			t.Errorf("%v: %v", h, err)
		}
	}
	if _, err := waterway.New(nil, 1); !errors.Is(err, waterway.ErrWaterway) {
		t.Error("no arch")
	}
}
