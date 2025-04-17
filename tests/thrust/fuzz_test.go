package thrust_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/thrust"
)

// FuzzThrough checks that for any three fractions the thrust line through them on a real
// ring either cannot be drawn or is in equilibrium: its reactions carry the whole load and
// the force through every joint is at least the horizontal thrust.
func FuzzThrough(f *testing.F) {
	s, _ := arch.Segmental(8, 2)
	ring, _ := arch.NewRing(s, 0.45, 1, 22)
	b := loads.Bridge{Ring: ring, Voussoirs: 16, FillAtCrown: 0.4, FillWeight: 19, Dispersal: 26.6}
	dead, _ := b.Dead()
	r := thrust.FromBridge(ring, b.Pieces(), dead)
	total := loads.Total(dead)
	f.Add(0.5, 0.5, 0.5)
	f.Add(0.0, 1.0, 0.0)
	f.Add(1.0, 0.0, 1.0)
	f.Add(-3.0, 9.0, 0.2)
	f.Fuzz(func(t *testing.T, fa, fc, fb float64) {
		for _, v := range []float64{fa, fc, fb} {
			if math.IsNaN(v) || math.Abs(v) > 100 {
				return
			}
		}
		l, err := r.Through(fa, fc, fb)
		if err != nil {
			return
		}
		if !(l.H > 0) || math.Abs(l.Left+l.Right-total) > 1e-6*total {
			t.Fatalf("H %v, reactions %v + %v against %v", l.H, l.Left, l.Right, total)
		}
		for _, c := range l.Crossings {
			if c.Force < l.H-1e-6*l.H {
				t.Fatalf("joint %d carries %v, less than the thrust %v", c.Joint, c.Force, l.H)
			}
		}
	})
}
