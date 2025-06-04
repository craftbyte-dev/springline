// Package rating turns collapse loads into what a bridge may carry. A vehicle is allowed
// over the arch when the load that would fail the ring is at least a given multiple of
// it: the product of partial factors on the live load, on the method of analysis and on
// the strength and condition of the masonry. The defaults are of the order an assessment
// uses; an assessing engineer sets them for the bridge in hand.
package rating

import (
	"errors"
	"fmt"
	"sort"
)

// ErrRating is wrapped by every error from a rating that cannot be made.
var ErrRating = errors.New("rating")

// Factors are the partial factors a collapse load is divided by.
type Factors struct {
	Live     float64 // on the vehicle's weight
	Analysis float64 // for the method
	Masonry  float64 // for the ring's strength and condition
	// Dead is the factor on the weight of the ring and its fill. Dead load mostly steadies
	// an arch, so a factor above one can flatter it: the collapse is taken at the worse of
	// the factored and the unfactored dead load. Nought is taken as one.
	Dead float64
}

// Default is a live load factor of 1.5, 1.1 for the analysis, 2.0 for the masonry and
// 1.2 on the dead load.
var Default = Factors{Live: 1.5, Analysis: 1.1, Masonry: 2.0, Dead: 1.2}

// Required is the collapse factor a vehicle needs.
func (f Factors) Required() (float64, error) {
	if !(f.Live >= 1) || !(f.Analysis >= 1) || !(f.Masonry >= 1) || !(f.Dead == 0 || f.Dead >= 1) {
		return 0, fmt.Errorf("%w: partial factors of %+v; each must be at least 1", ErrRating, f)
	}
	return f.Live * f.Analysis * f.Masonry, nil
}

// DeadCases are the factors on the dead load to try a collapse at: one, and the dead
// load factor when it is more than one.
func (f Factors) DeadCases() []float64 {
	if f.Dead > 1 {
		return []float64{1, f.Dead}
	}
	return []float64{1}
}

// Worst is the least of the collapse factors found at each of the dead load cases, and
// the dead load factor it was found at.
func Worst(found []float64, cases []float64) (factor, dead float64, err error) {
	if len(found) == 0 || len(found) != len(cases) {
		return 0, 0, fmt.Errorf("%w: %d collapse factors for %d dead load cases", ErrRating, len(found), len(cases))
	}
	factor, dead = found[0], cases[0]
	for i, v := range found[1:] {
		if v < factor {
			factor, dead = v, cases[i+1]
		}
	}
	return factor, dead, nil
}

// Rated is one vehicle's result.
type Rated struct {
	Vehicle string
	Weight  float64 // kN
	Factor  float64 // collapse factor on its weight
	Allowed bool
}

// Rate marks each vehicle allowed or not, given its collapse factor.
func Rate(names []string, weights, factors []float64, f Factors) ([]Rated, error) {
	need, err := f.Required()
	if err != nil {
		return nil, err
	}
	if len(names) != len(weights) || len(names) != len(factors) {
		return nil, fmt.Errorf("%w: %d vehicles with %d weights and %d factors", ErrRating, len(names), len(weights), len(factors))
	}
	out := make([]Rated, len(names))
	for i := range names {
		out[i] = Rated{Vehicle: names[i], Weight: weights[i], Factor: factors[i], Allowed: factors[i] >= need}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Weight < out[b].Weight })
	return out, nil
}

// Heaviest is the heaviest vehicle allowed, and false when none is.
func Heaviest(rs []Rated) (Rated, bool) {
	var best Rated
	found := false
	for _, r := range rs {
		if r.Allowed && (!found || r.Weight > best.Weight) {
			best, found = r, true
		}
	}
	return best, found
}
