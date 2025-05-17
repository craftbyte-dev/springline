package mechanism_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
)

// Across shapes, thicknesses and load positions, every mechanism found alternates its
// hinges and stands in equilibrium at its collapse load: the line of thrust through
// three of its hinges passes through the fourth.
func TestEveryMechanismIsInEquilibrium(t *testing.T) {
	shapes := []func() (*arch.Shape, error){
		func() (*arch.Shape, error) { return arch.Segmental(8, 2) },
		func() (*arch.Shape, error) { return arch.Semicircular(6) },
		func() (*arch.Shape, error) { return arch.Segmental(12, 2.5) },
		func() (*arch.Shape, error) { return arch.Pointed(6, 6) },
	}
	for si, shape := range shapes {
		s, err := shape()
		if err != nil {
			t.Fatal(err)
		}
		for _, thickness := range []float64{0.35, 0.5} {
			r, _ := arch.NewRing(s, thickness, 1, 22)
			b := loads.Bridge{Ring: r, Voussoirs: 16, FillAtCrown: 0.4, FillWeight: 19, Dispersal: 26.6}
			dead, _ := b.Dead()
			ring := thrust.FromBridge(r, b.Pieces(), dead)
			for _, at := range []float64{0.2, 0.3, 0.45} {
				live, _ := b.Live([]loads.Axle{{X: at * s.Span, Load: 100}}, 1)
				m, err := mechanism.Collapse(ring.Joints, dead, live)
				if err != nil {
					continue
				}
				h := m.Hinges
				for k := 1; k < 4; k++ {
					if h[k].Outer == h[k-1].Outer {
						t.Errorf("shape %d: hinges %d and %d on one face", si, k-1, k)
					}
				}
				f := func(outer bool) float64 { return map[bool]float64{true: 1, false: 0}[outer] }
				loaded := ring
				loaded.Loads = loads.Add(dead, live, m.Factor)
				line, err := loaded.Between(h[0].Joint, f(h[0].Outer), h[1].Joint, f(h[1].Outer), h[3].Joint, f(h[3].Outer))
				if err != nil {
					t.Errorf("shape %d, t %v, at %v: %v", si, thickness, at, err)
					continue
				}
				if got := line.Crossings[h[2].Joint-h[0].Joint].Fraction; math.Abs(got-f(h[2].Outer)) > 1e-6 {
					t.Errorf("shape %d, t %v, at %v: the line meets the third hinge at %v", si, thickness, at, got)
				}
			}
		}
	}
}
