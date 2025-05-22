package spandrel_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/spandrel"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

var wall = spandrel.Wall{Thickness: 0.6, UnitWeight: 22, Fill: 19, Friction: 30, Surcharge: 10, Base: 0.6}

func TestRankine(t *testing.T) {
	if !testkit.Close(spandrel.Active(30), 1.0/3) || !testkit.Close(spandrel.Active(0), 1) {
		t.Error("active pressure coefficients")
	}
}

func TestOneSection(t *testing.T) {
	s, err := wall.Check(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	soil := 19.0 * 4 / 2 / 3
	traffic := 10.0 * 2 / 3
	if !testkit.Close(s.Push, soil+traffic) || !testkit.Close(s.Lever, (soil*2/3+traffic)/(soil+traffic)) {
		t.Errorf("%+v", s)
	}
	weight := 22 * 0.6 * 2.0
	if !testkit.Close(s.Overturning, weight*0.3/(s.Push*s.Lever)) || !testkit.Close(s.Sliding, 0.6*weight/s.Push) {
		t.Errorf("%+v", s)
	}
}

func TestTallWallsAreWorse(t *testing.T) {
	ss, err := wall.Along([]float64{0, 2, 4}, []float64{3, 1.2, 0.6})
	if err != nil {
		t.Fatal(err)
	}
	if !(ss[0].Overturning < ss[1].Overturning && ss[1].Overturning < ss[2].Overturning) {
		t.Errorf("%+v", ss)
	}
	if w := spandrel.Worst(ss); w.X != 0 {
		t.Errorf("worst at %v", w.X)
	}
	none, _ := wall.Check(0, 0)
	if !math.IsInf(none.Overturning, 1) {
		t.Error("a wall of no height")
	}
}

func TestBadWalls(t *testing.T) {
	bad := []spandrel.Wall{
		{Thickness: 0, UnitWeight: 22, Fill: 19, Friction: 30, Base: 0.6},
		{Thickness: 0.6, UnitWeight: 22, Fill: 19, Friction: 95, Base: 0.6},
		{Thickness: 0.6, UnitWeight: 22, Fill: 19, Friction: 30, Base: 0},
	}
	for i, w := range bad {
		if _, err := w.Check(0, 1); !errors.Is(err, spandrel.ErrSpandrel) {
			t.Errorf("case %d: %v", i, err)
		}
	}
	if _, err := wall.Check(0, -1); !errors.Is(err, spandrel.ErrSpandrel) {
		t.Error("negative height")
	}
	if _, err := wall.Along([]float64{1}, nil); !errors.Is(err, spandrel.ErrSpandrel) {
		t.Error("mismatched lists")
	}
	if _, err := bad[0].Along([]float64{1}, []float64{1}); !errors.Is(err, spandrel.ErrSpandrel) {
		t.Error("a bad wall along the span")
	}
}
