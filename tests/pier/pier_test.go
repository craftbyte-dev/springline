package pier_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/pier"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

var p = pier.Pier{Height: 4, Width: 1.5, UnitWeight: 22, Friction: 0.6, Bearing: 500}

func TestBalancedSpans(t *testing.T) {
	c, err := p.Stability(pier.Side{H: 120, V: 150}, pier.Side{H: 120, V: 150})
	if err != nil {
		t.Fatal(err)
	}
	if c.Net != 0 || !math.IsInf(c.Overturning, 1) || !c.MiddleThird {
		t.Errorf("%+v", c)
	}
	// straight down through the middle: weight and both reactions over the base
	if want := (4*1.5*22 + 300) / 1.5; !testkit.Close(c.Pressure, want) {
		t.Errorf("pressure %v, want %v", c.Pressure, want)
	}
}

func TestALoadedSpanPushesThePier(t *testing.T) {
	c, _ := p.Stability(pier.Side{H: 170, V: 190}, pier.Side{H: 120, V: 150})
	if !testkit.Close(c.Net, 50) {
		t.Errorf("net %v", c.Net)
	}
	weight := 4 * 1.5 * 22.0
	if want := (weight*0.75 + 190*1.5) / (50 * 4); !testkit.Close(c.Overturning, want) {
		t.Errorf("overturning %v, want %v", c.Overturning, want)
	}
	if !testkit.Close(c.Sliding, 0.6*(weight+340)/50) {
		t.Errorf("sliding %v", c.Sliding)
	}
	// the same the other way round
	m, _ := p.Stability(pier.Side{H: 120, V: 150}, pier.Side{H: 170, V: 190})
	if !testkit.Close(m.Overturning, c.Overturning) {
		t.Errorf("mirror %v against %v", m.Overturning, c.Overturning)
	}
	// the resultant has left the middle third, and its edge pressure is too much for
	// the ground, though not for firmer ground
	if c.MiddleThird || c.Safe(p, 1.5, 1.5) {
		t.Errorf("%+v", c)
	}
	firm := p
	firm.Bearing = 900
	if !c.Safe(firm, 1.5, 1.5) {
		t.Errorf("on firm ground %+v", c)
	}
}

func TestAHeavyImbalance(t *testing.T) {
	c, _ := p.Stability(pier.Side{H: 300, V: 100}, pier.Side{H: 20, V: 50})
	if c.MiddleThird || c.Safe(p, 1.5, 1.5) {
		t.Errorf("%+v", c)
	}
	over, _ := p.Stability(pier.Side{H: 900, V: 0}, pier.Side{H: 0, V: 0})
	if !math.IsInf(over.Pressure, 1) {
		t.Errorf("%+v", over)
	}
	if _, err := (pier.Pier{}).Stability(pier.Side{}, pier.Side{}); !errors.Is(err, pier.ErrPier) {
		t.Error("an empty pier")
	}
	if _, err := p.Stability(pier.Side{H: -1}, pier.Side{}); !errors.Is(err, pier.ErrPier) {
		t.Error("a pull")
	}
	mid, _ := p.Stability(pier.Side{H: 180, V: 150}, pier.Side{H: 120, V: 150})
	if mid.MiddleThird || math.IsInf(mid.Pressure, 0) {
		t.Errorf("outside the middle third but standing: %+v", mid)
	}
}
