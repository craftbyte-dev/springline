package vehicles_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func TestKnownVehicles(t *testing.T) {
	for _, name := range vehicles.Names() {
		v, err := vehicles.Lookup(strings.ToUpper(name))
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Axles) != len(v.Behind) || v.Behind[0] != 0 {
			t.Errorf("%s: %d axles, %d spacings", name, len(v.Axles), len(v.Behind))
		}
		for i := 1; i < len(v.Behind); i++ {
			if v.Behind[i] <= v.Behind[i-1] {
				t.Errorf("%s: axles out of order", name)
			}
		}
	}
	for name, tonnes := range map[string]float64{"18t lorry": 18, "26t lorry": 26, "32t lorry": 32, "40t artic": 40, "44t artic": 44} {
		v, _ := vehicles.Lookup(name)
		if math.Abs(v.Weight()/units.Gravity-tonnes) > 1e-9 {
			t.Errorf("%s weighs %v t", name, v.Weight()/units.Gravity)
		}
	}
	if _, err := vehicles.Lookup("tractor"); err == nil || !strings.Contains(err.Error(), "18t lorry") {
		t.Errorf("%v", err)
	}
}

func TestOnTheSpan(t *testing.T) {
	v, _ := vehicles.Lookup("26t lorry")
	if got := v.At(4, 8); len(got) != 2 || got[0].X != 4 || math.Abs(got[1].X-0.8) > 1e-12 {
		t.Errorf("%+v", got)
	}
	if got := v.At(9, 8); len(got) != 2 || got[0].X != 5.8 {
		t.Errorf("past the span: %+v", got)
	}
	ps := v.Positions(8, 0.5)
	if ps[0] != 0 || math.Abs(ps[len(ps)-1]-12.5) > 1e-9 {
		t.Errorf("positions from %v to %v", ps[0], ps[len(ps)-1])
	}
	if n := len(vehicles.Single(100).Positions(8, 0)); n != 41 {
		t.Errorf("a step of nought takes a fortieth of the span: %d positions", n)
	}
	if vehicles.Single(100).Length() != 0 {
		t.Error("an axle has no length")
	}
}

func TestConvoy(t *testing.T) {
	v, _ := vehicles.Lookup("18t lorry")
	c, err := vehicles.Convoy(v, 3, 5)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "3 x 18t lorry" || len(c.Axles) != 6 || math.Abs(c.Weight()-3*v.Weight()) > 1e-9 {
		t.Errorf("%+v", c)
	}
	want := []float64{0, 3, 8, 11, 16, 19}
	for i, b := range c.Behind {
		if math.Abs(b-want[i]) > 1e-12 {
			t.Errorf("axle %d at %v, want %v", i, b, want[i])
		}
	}
	if one, _ := vehicles.Convoy(v, 1, 5); one.Name != v.Name || len(one.Axles) != 2 {
		t.Errorf("%+v", one)
	}
	if _, err := vehicles.Convoy(v, 0, 5); err == nil {
		t.Error("an empty convoy")
	}
	if _, err := vehicles.Convoy(v, 2, -1); err == nil {
		t.Error("vehicles on top of each other")
	}
}
