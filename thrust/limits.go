package thrust

import (
	"fmt"
	"math"
	"sort"
)

// A thrust line is set by three fractions, across the left springing joint, the crown
// section and the right springing joint. These searches look over every such line for
// the one that does best by some measure, starting from a grid and closing in with the
// simplex method of Nelder and Mead.

type point3 [3]float64

// nelderMead minimises f from start, in steps that begin at `step`, for `iters` rounds.
func nelderMead(f func(point3) float64, start point3, step float64, iters int) (point3, float64) {
	simplex := [4]point3{start}
	for i := 0; i < 3; i++ {
		p := start
		p[i] += step
		simplex[i+1] = p
	}
	vals := [4]float64{}
	for i := range simplex {
		vals[i] = f(simplex[i])
	}
	for it := 0; it < iters; it++ {
		idx := []int{0, 1, 2, 3}
		sort.Slice(idx, func(a, b int) bool { return vals[idx[a]] < vals[idx[b]] })
		best, worst, second := idx[0], idx[3], idx[2]
		var centroid point3
		for _, k := range idx[:3] {
			for d := 0; d < 3; d++ {
				centroid[d] += simplex[k][d] / 3
			}
		}
		at := func(t float64) point3 {
			var p point3
			for d := 0; d < 3; d++ {
				p[d] = centroid[d] + t*(simplex[worst][d]-centroid[d])
			}
			return p
		}
		reflected := at(-1)
		fr := f(reflected)
		switch {
		case fr < vals[best]:
			expanded := at(-2)
			if fe := f(expanded); fe < fr {
				simplex[worst], vals[worst] = expanded, fe
			} else {
				simplex[worst], vals[worst] = reflected, fr
			}
		case fr < vals[second]:
			simplex[worst], vals[worst] = reflected, fr
		default:
			contracted := at(0.5)
			if fc := f(contracted); fc < vals[worst] {
				simplex[worst], vals[worst] = contracted, fc
			} else {
				for _, k := range idx[1:] {
					for d := 0; d < 3; d++ {
						simplex[k][d] = simplex[best][d] + 0.5*(simplex[k][d]-simplex[best][d])
					}
					vals[k] = f(simplex[k])
				}
			}
		}
	}
	bi := 0
	for i := range vals {
		if vals[i] < vals[bi] {
			bi = i
		}
	}
	return simplex[bi], vals[bi]
}

// search finds the fractions where f is least, over a grid from lo to hi then refined.
func search(f func(point3) float64, lo, hi float64) (point3, float64) {
	const n = 9
	var best point3
	bv := math.Inf(1)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			for k := 0; k < n; k++ {
				p := point3{
					lo + (hi-lo)*float64(i)/(n-1),
					lo + (hi-lo)*float64(j)/(n-1),
					lo + (hi-lo)*float64(k)/(n-1),
				}
				if v := f(p); v < bv {
					best, bv = p, v
				}
			}
		}
	}
	for _, step := range []float64{(hi - lo) / 8, (hi - lo) / 40, (hi - lo) / 200} {
		best, bv = nelderMead(f, best, step, 300)
	}
	return best, bv
}

func (r Ring) deviation(p point3) float64 {
	l, err := r.Through(p[0], p[1], p[2])
	if err != nil {
		return math.Inf(1)
	}
	return l.Deviation()
}

// Safest is the thrust line that keeps closest to the middle of the ring, and the
// geometric factor of safety: how many times thicker the ring is than the thinnest ring
// on the same centre line that could still hold a line of thrust.
func (r Ring) Safest() (Line, float64, error) {
	p, d := search(r.deviation, -1, 2)
	if math.IsInf(d, 1) {
		return Line{}, 0, fmt.Errorf("%w: no line of thrust can be drawn through this ring", ErrThrust)
	}
	l, _ := r.Through(p[0], p[1], p[2])
	if d < 1e-6 {
		d = 1e-6
	}
	return l, 1 / d, nil
}

// Extremes are the thrust lines inside the ring with the least and the greatest
// horizontal thrust: the arch pushing as little as it can, as when its abutments give,
// and as much as it can, as when it is pushed apart from outside.
func (r Ring) Extremes() (least, most Line, err error) {
	inside := func(sign float64) func(point3) float64 {
		return func(p point3) float64 {
			l, e := r.Through(p[0], p[1], p[2])
			if e != nil {
				return math.Inf(1)
			}
			over := math.Max(0, l.Deviation()-1)
			return sign*l.H + 1e9*over
		}
	}
	pl, vl := search(inside(1), 0, 1)
	pm, vm := search(inside(-1), 0, 1)
	if vl > 1e6 || vm > 1e6 {
		return Line{}, Line{}, fmt.Errorf("%w: no line of thrust lies inside this ring", ErrThrust)
	}
	least, _ = r.Through(pl[0], pl[1], pl[2])
	most, _ = r.Through(pm[0], pm[1], pm[2])
	return least, most, nil
}

// Touch is a joint where a line of thrust reaches a face of the ring: where the joint
// opens on the other face as a crack, and the ring turns as on a hinge.
type Touch struct {
	Joint int
	Outer bool
}

// Touches lists the joints where the line comes within `near` of either face, as a
// fraction of the joint, keeping only the closest joint of each run of neighbours.
func (l Line) Touches(near float64) []Touch {
	var out []Touch
	best := -1
	flush := func() {
		if best >= 0 {
			c := l.Crossings[best]
			out = append(out, Touch{Joint: c.Joint, Outer: c.Fraction > 0.5})
			best = -1
		}
	}
	for i, c := range l.Crossings {
		gap := math.Min(math.Abs(c.Fraction), math.Abs(1-c.Fraction))
		if math.IsNaN(gap) || gap > near {
			flush()
			continue
		}
		if best >= 0 && (c.Fraction > 0.5) != (l.Crossings[best].Fraction > 0.5) {
			flush()
		}
		if best < 0 || gap < math.Min(math.Abs(l.Crossings[best].Fraction), math.Abs(1-l.Crossings[best].Fraction)) {
			best = i
		}
	}
	flush()
	return out
}
