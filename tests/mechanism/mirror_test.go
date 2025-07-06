package mechanism_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/craftbyte-dev/springline/mechanism"
)

// A symmetrical ring fails at the same factor under a load and under its mirror image,
// by the mirror image of the same mechanism. In floating point the two factors differ in
// their last bits, and by different amounts on different machines, which is why equal
// factors are broken by order and not by which sum came out a hair smaller. These tests
// hold the difference, a few parts in a hundred thousand million here, a hundred times
// inside the margin taken as equal.
func TestMirrorImagesFailAlike(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 8))
	for _, thick := range []float64{0.25, 0.3, 0.45} {
		s := bridge(t, thick)
		n := len(s.ring.Joints) - 1
		for i := 0; i < 12; i++ {
			x := 0.3 + rng.Float64()*3.5
			left, _ := s.liveAt(x)
			right, _ := s.liveAt(8 - x)
			ml, err1 := mechanism.Collapse(s.ring.Joints, s.dead, left)
			mr, err2 := mechanism.Collapse(s.ring.Joints, s.dead, right)
			if err1 != nil || err2 != nil {
				t.Fatalf("%v: %v %v", x, err1, err2)
			}
			if d := math.Abs(ml.Factor-mr.Factor) / ml.Factor; d > 1e-9 {
				t.Errorf("%.2f m thick, load at %.3f: factors %v and %v differ by %g of the factor", thick, x, ml.Factor, mr.Factor, d)
			}
			for k := range ml.Hinges {
				a, b := ml.Hinges[k], mr.Hinges[3-k]
				if a.Joint != n-b.Joint || a.Outer != b.Outer {
					t.Errorf("load at %.3f: hinge %d at joint %d is not the mirror of joint %d", x, k, a.Joint, b.Joint)
				}
			}
		}
	}
}

func TestALoadAtTheCrownKeepsTheFirstMechanism(t *testing.T) {
	s := bridge(t, 0.3)
	n := len(s.ring.Joints) - 1
	crown, _ := s.liveAt(4)
	m, err := mechanism.Collapse(s.ring.Joints, s.dead, crown)
	if err != nil {
		t.Fatal(err)
	}
	// the mechanism and its mirror tie; the search meets the one leaning left first
	h := m.Hinges
	if h[0].Joint > n-h[3].Joint || (h[0].Joint == n-h[3].Joint && h[1].Joint > n-h[2].Joint) {
		t.Errorf("hinges at joints %d %d %d %d of %d", h[0].Joint, h[1].Joint, h[2].Joint, h[3].Joint, n)
	}
}
