package mechanism_test

import (
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
)

// benchBridge is a ring in 30 voussoirs, a little finer than the analyses default to.
func benchBridge(b *testing.B) (thrust.Ring, []loads.Load, func(float64) ([]loads.Load, error)) {
	b.Helper()
	s, _ := arch.Segmental(10, 2.5)
	r, _ := arch.NewRing(s, 0.5, 1, 22)
	br := loads.Bridge{Ring: r, Voussoirs: 30, FillAtCrown: 0.4, FillWeight: 19, Dispersal: 26.6}
	dead, err := br.Dead()
	if err != nil {
		b.Fatal(err)
	}
	live := func(x float64) ([]loads.Load, error) { return br.Live([]loads.Axle{{X: x, Load: 100}}, 1) }
	return thrust.FromBridge(r, br.Pieces(), dead), dead, live
}

func BenchmarkCollapse(b *testing.B) {
	ring, dead, live := benchBridge(b)
	l, _ := live(2.5)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := mechanism.Collapse(ring.Joints, dead, l); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkScan(b *testing.B) {
	ring, dead, live := benchBridge(b)
	positions := make([]float64, 20)
	for i := range positions {
		positions[i] = 0.25 + 0.5*float64(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := mechanism.Scan(ring.Joints, dead, positions, live); err != nil {
			b.Fatal(err)
		}
	}
}
