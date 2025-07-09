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

// candidate is one way the ring could fold, worked out from the joints alone: where its
// four hinges are, the instant centre of the middle block, and how far each block turns.
// Which way it turns, and so whether its hinges open as they must, waits on the loads.
type candidate struct {
	joints      [4]int
	outer       [4]bool
	w           [3]float64
	cx          [3]float64 // the x of each block's centre of rotation
	ahead, back bool       // whether the hinges open the right way turning ahead, or back
}

// Kinematics are the ways a ring of given joints can fold. Working them out is most of a
// collapse search, and none of it hangs on the loads, so a scan of many load positions
// works them out once.
type Kinematics struct {
	joints     []thrust.Joint
	candidates []candidate
}

// Prepare works out every four hinge mechanism a ring of these joints can form.
func Prepare(joints []thrust.Joint) (*Kinematics, error) {
	n := len(joints) - 1
	if n < 3 {
		return nil, fmt.Errorf("%w: a ring of %d joints", ErrMechanism, len(joints))
	}
	k := &Kinematics{joints: joints}
	var c candidate
	for a := 0; a <= n; a++ {
		for b := a + 1; b <= n; b++ {
			for cc := b + 1; cc <= n; cc++ {
				for d := cc + 1; d <= n; d++ {
					// the hinges of a four hinge mechanism alternate between soffit and
					// back, so only the two alternating patterns need trying
					for _, faces := range [2]int{0b0101, 0b1010} {
						c.joints = [4]int{a, b, cc, d}
						var at [4]geom.Point
						for h, j := range c.joints {
							c.outer[h] = faces&(1<<h) != 0
							at[h] = joints[j].Inner
							if c.outer[h] {
								at[h] = joints[j].Outer
							}
						}
						if fold(&c, at) {
							k.candidates = append(k.candidates, c)
						}
					}
				}
			}
		}
	}
	return k, nil
}

// fold works out how one set of hinges moves, and false when it cannot move at all.
func fold(c *candidate, at [4]geom.Point) bool {
	h0, h1, h2, h3 := at[0], at[1], at[2], at[3]
	o2, ok := geom.LineIntersect(h0, h1, h3, h2)
	if !ok {
		return false
	}
	// the hinge between two blocks moves the same way on both
	r1 := h1.Sub(o2)
	if r1.Dot(r1) < 1e-18 {
		return false
	}
	w1 := 1.0
	w2 := w1 * h1.Sub(h0).Dot(r1) / r1.Dot(r1)
	r3 := h2.Sub(h3)
	if r3.Dot(r3) < 1e-18 {
		return false
	}
	w3 := w2 * h2.Sub(o2).Dot(r3) / r3.Dot(r3)
	c.w = [3]float64{w1, w2, w3}
	c.cx = [3]float64{h0.X, o2.X, h3.X}
	// a hinge on the soffit opens the back of the joint: the block on its right turns
	// clockwise against the one on its left; a hinge on the back the other way. Turned
	// back, every block turns the other way and every hinge must face the other way too.
	turns := [4]float64{w1, w2 - w1, w3 - w2, -w3}
	c.ahead, c.back = true, true
	for k, t := range turns {
		if math.Abs(t) < 1e-12 {
			return false
		}
		if c.outer[k] == (t < 0) {
			c.ahead = false
		}
		if c.outer[k] == (t > 0) {
			c.back = false
		}
	}
	return c.ahead || c.back
}

// Collapse finds the mechanism that forms under the least multiple of the live loads,
// with the dead loads unfactored, one load of each kind on each voussoir between the
// joints.
func (k *Kinematics) Collapse(dead, live []loads.Load) (Mechanism, error) {
	n := len(k.joints) - 1
	if len(dead) != n || len(live) != n {
		return Mechanism{}, fmt.Errorf("%w: a ring of %d joints with %d and %d loads", ErrMechanism, len(k.joints), len(dead), len(live))
	}
	if loads.Total(live) <= 0 {
		return Mechanism{}, fmt.Errorf("%w: there is no live load to fail the ring", ErrMechanism)
	}
	pd, pl := sums(dead), sums(live)
	best, found := -1, false
	bestFactor, bestSign := math.Inf(1), 1.0
	for i := range k.candidates {
		c := &k.candidates[i]
		a, b, cc, d := c.joints[0], c.joints[1], c.joints[2], c.joints[3]
		wl := pl.work(a, b, c.w[0], c.cx[0]) + pl.work(b, cc, c.w[1], c.cx[1]) + pl.work(cc, d, c.w[2], c.cx[2])
		if math.Abs(wl) < 1e-12 {
			continue
		}
		// the live load must do work on the mechanism, so it turns the way that makes it so
		sign := 1.0
		if wl < 0 {
			sign = -1
		}
		if (sign > 0 && !c.ahead) || (sign < 0 && !c.back) {
			continue
		}
		wd := pd.work(a, b, c.w[0], c.cx[0]) + pd.work(b, cc, c.w[1], c.cx[1]) + pd.work(cc, d, c.w[2], c.cx[2])
		factor := -wd / wl
		// a load at the crown of a symmetrical ring fails it as readily by a mechanism as
		// by its mirror image; the first found is kept
		if factor > 0 && factor < bestFactor*(1-tie) {
			best, found, bestFactor, bestSign = i, true, factor, sign
		}
	}
	if !found {
		return Mechanism{}, fmt.Errorf("%w: no mechanism forms under this load", ErrMechanism)
	}
	c := k.candidates[best]
	m := Mechanism{Factor: bestFactor, Rotations: [3]float64{bestSign * c.w[0], bestSign * c.w[1], bestSign * c.w[2]}}
	for h, j := range c.joints {
		at := k.joints[j].Inner
		if c.outer[h] {
			at = k.joints[j].Outer
		}
		m.Hinges[h] = Hinge{Joint: j, Outer: c.outer[h], At: at}
	}
	return m, nil
}

// Collapse finds the mechanism that forms under the least multiple of the live loads,
// with the dead loads unfactored. The joints run from the left springing to the right,
// with one load of each kind on each voussoir between them.
func Collapse(joints []thrust.Joint, dead, live []loads.Load) (Mechanism, error) {
	n := len(joints) - 1
	if n < 3 || len(dead) != n || len(live) != n {
		return Mechanism{}, fmt.Errorf("%w: a ring of %d joints with %d and %d loads", ErrMechanism, len(joints), len(dead), len(live))
	}
	k, err := Prepare(joints)
	if err != nil {
		return Mechanism{}, err
	}
	return k.Collapse(dead, live)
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
	k, err := Prepare(joints)
	if err != nil {
		return nil, err
	}
	workers := runtime.GOMAXPROCS(0)
	next := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				m, err := k.Collapse(dead, lives[i])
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
