// Package mechanism finds how an arch ring fails under a live load: four hinges form,
// turning the ring into three rigid blocks that swing, and the load at which that
// happens is found by virtual work. Every set of four joints is tried with a hinge at
// either face, and the mechanism needing the least load is the one that forms.
//
// Only the two patterns of hinges that alternate between soffit and back are tried: the
// blocks of a four hinge mechanism turn each way in turn, so its hinges alternate.
//
// The masonry is taken to have no strength in tension, to be strong enough in
// compression and to have no sliding at the joints, the usual assumptions of plastic
// analysis of masonry.
package mechanism

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/thrust"
)

// ErrMechanism is wrapped by every error from a mechanism that cannot be found.
var ErrMechanism = errors.New("mechanism")

// Hinge is one of the four hinges: at a joint, on its soffit or its back.
type Hinge struct {
	Joint int
	Outer bool
	At    geom.Point
}

// Mechanism is a way the ring can fail.
type Mechanism struct {
	Hinges [4]Hinge
	// Factor is how many times the live load the ring carries when it forms.
	Factor float64
	// Rotations of the three blocks for a unit rotation of the first.
	Rotations [3]float64
}

// sums of V and V x over the loads before each voussoir, for block works in one step
type prefix struct{ v, vx []float64 }

func sums(ls []loads.Load) prefix {
	p := prefix{make([]float64, len(ls)+1), make([]float64, len(ls)+1)}
	for i, l := range ls {
		p.v[i+1] = p.v[i] + l.V
		p.vx[i+1] = p.vx[i] + l.V*l.X
	}
	return p
}

// work of the loads on voussoirs i to j - 1 turning at w about a centre at ox: each
// downward load V at x sinks at w (x - ox), so does work -V w (x - ox)
func (p prefix) work(i, j int, w, ox float64) float64 {
	return -w * ((p.vx[j] - p.vx[i]) - ox*(p.v[j]-p.v[i]))
}

// Collapse finds the mechanism that forms under the least multiple of the live loads,
// with the dead loads unfactored. The joints run from the left springing to the right,
// with one load of each kind on each voussoir between them.
func Collapse(joints []thrust.Joint, dead, live []loads.Load) (Mechanism, error) {
	n := len(joints) - 1
	if n < 3 || len(dead) != n || len(live) != n {
		return Mechanism{}, fmt.Errorf("%w: a ring of %d joints with %d and %d loads", ErrMechanism, len(joints), len(dead), len(live))
	}
	if loads.Total(live) <= 0 {
		return Mechanism{}, fmt.Errorf("%w: there is no live load to fail the ring", ErrMechanism)
	}
	pd, pl := sums(dead), sums(live)
	best := Mechanism{Factor: math.Inf(1)}
	var hs [4]Hinge
	for a := 0; a <= n; a++ {
		for b := a + 1; b <= n; b++ {
			for c := b + 1; c <= n; c++ {
				for d := c + 1; d <= n; d++ {
					// the hinges of a four hinge mechanism alternate between soffit and
					// back, so only the two alternating patterns need trying
					for _, faces := range [2]int{0b0101, 0b1010} {
						for k, j := range [4]int{a, b, c, d} {
							outer := faces&(1<<k) != 0
							at := joints[j].Inner
							if outer {
								at = joints[j].Outer
							}
							hs[k] = Hinge{Joint: j, Outer: outer, At: at}
						}
						// a load at the crown of a symmetrical ring fails it as readily by a
						// mechanism as by its mirror image; the first found is kept
						m, ok := try(hs, pd, pl)
						if ok && m.Factor < best.Factor*(1-tie) {
							best = m
						}
					}
				}
			}
		}
	}
	if math.IsInf(best.Factor, 1) {
		return Mechanism{}, fmt.Errorf("%w: no mechanism forms under this load", ErrMechanism)
	}
	return best, nil
}

// try works out one mechanism, and whether its hinges can open the way they must.
func try(hs [4]Hinge, pd, pl prefix) (Mechanism, bool) {
	h0, h1, h2, h3 := hs[0].At, hs[1].At, hs[2].At, hs[3].At
	o2, ok := geom.LineIntersect(h0, h1, h3, h2)
	if !ok {
		return Mechanism{}, false
	}
	// the hinge between two blocks moves the same way on both
	r1 := h1.Sub(o2)
	if r1.Dot(r1) < 1e-18 {
		return Mechanism{}, false
	}
	w1 := 1.0
	w2 := w1 * h1.Sub(h0).Dot(r1) / r1.Dot(r1)
	r3 := h2.Sub(h3)
	if r3.Dot(r3) < 1e-18 {
		return Mechanism{}, false
	}
	w3 := w2 * h2.Sub(o2).Dot(r3) / r3.Dot(r3)
	a, b, c, d := hs[0].Joint, hs[1].Joint, hs[2].Joint, hs[3].Joint
	wd := pd.work(a, b, w1, h0.X) + pd.work(b, c, w2, o2.X) + pd.work(c, d, w3, h3.X)
	wl := pl.work(a, b, w1, h0.X) + pl.work(b, c, w2, o2.X) + pl.work(c, d, w3, h3.X)
	if math.Abs(wl) < 1e-12 {
		return Mechanism{}, false
	}
	if wl < 0 {
		w1, w2, w3, wd, wl = -w1, -w2, -w3, -wd, -wl
	}
	factor := -wd / wl
	if !(factor > 0) {
		return Mechanism{}, false
	}
	// a hinge on the soffit opens the back of the joint: the block on its right turns
	// clockwise against the one on its left; a hinge on the back the other way
	turns := [4]float64{w1, w2 - w1, w3 - w2, -w3}
	for k, h := range hs {
		if math.Abs(turns[k]) < 1e-12 || (h.Outer && turns[k] < 0) || (!h.Outer && turns[k] > 0) {
			return Mechanism{}, false
		}
	}
	return Mechanism{Hinges: hs, Factor: factor, Rotations: [3]float64{w1, w2, w3}}, true
}

// Position is the collapse with the live load at one place; OK is false where no
// mechanism forms, as when the load is off the span.
type Position struct {
	X         float64
	Mechanism Mechanism
	OK        bool
}

// Each moves the live load across the span and finds the collapse at every position, an
// influence line of the collapse factor. liveAt gives the live loads for the load at a
// position. The positions are tried in parallel and come back in the order given.
func Each(joints []thrust.Joint, dead []loads.Load, positions []float64, liveAt func(x float64) ([]loads.Load, error)) ([]Position, error) {
	results := make([]Position, len(positions))
	// the live loads are worked out first, in order, so liveAt need not be safe to call
	// from several goroutines at once
	lives := make([][]loads.Load, len(positions))
	for i, x := range positions {
		live, err := liveAt(x)
		if err != nil {
			return nil, err
		}
		lives[i] = live
	}
	workers := runtime.GOMAXPROCS(0)
	next := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				m, err := Collapse(joints, dead, lives[i])
				results[i] = Position{X: positions[i], Mechanism: m, OK: err == nil}
			}
		}()
	}
	for i := range positions {
		next <- i
	}
	close(next)
	wg.Wait()
	return results, nil
}

// tie is how close, as a part of the factor, two collapse factors are taken to be equal.
// A symmetrical arch fails at the same factor under a load and its mirror image, and the
// last bits of the two sums differ from one machine to another; without this the place
// reported would hang on the floating point unit.
const tie = 1e-7

// Least is the position failing the ring at the least factor, the first of equal factors
// winning, and false when there is none.
func Least(ps []Position) (Position, bool) {
	best := Position{Mechanism: Mechanism{Factor: math.Inf(1)}}
	found := false
	for _, p := range ps {
		if p.OK && p.Mechanism.Factor < best.Mechanism.Factor*(1-tie) {
			best, found = p, true
		}
	}
	return best, found
}

// Scan moves the live load across the span and finds where it fails the ring at the
// least factor. The result is the same as trying the positions in turn.
func Scan(joints []thrust.Joint, dead []loads.Load, positions []float64, liveAt func(x float64) ([]loads.Load, error)) (Mechanism, float64, error) {
	ps, err := Each(joints, dead, positions, liveAt)
	if err != nil {
		return Mechanism{}, 0, err
	}
	p, ok := Least(ps)
	if !ok {
		return Mechanism{}, 0, fmt.Errorf("%w: no position of the load fails the ring", ErrMechanism)
	}
	return p.Mechanism, p.X, nil
}
