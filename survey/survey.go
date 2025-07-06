// Package survey sets the cracks found on an inspection against the ways the analysis says
// a ring cracks, to tell which is the likelier cause: abutments that have spread apart,
// abutments pushed together, or traffic.
//
// A hinge where the line of thrust touches the back of the ring opens a crack in the
// soffit, the one an inspector sees from below; one where it touches the soffit opens a
// crack in the back, seen only where the fill is dug away.
package survey

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// ErrSurvey is wrapped by every error from a survey that cannot be read.
var ErrSurvey = errors.New("survey")

// Crack is one crack found, at a distance along the span from the left springing.
type Crack struct {
	X float64
	// Soffit is true for a crack seen in the soffit, false for one in the back of the ring.
	Soffit bool
}

func (c Crack) String() string {
	face := "back"
	if c.Soffit {
		face = "soffit"
	}
	x := c.X
	if math.Abs(x) < 0.005 {
		x = 0 // never -0.00
	}
	return fmt.Sprintf("%.2f m in the %s", x, face)
}

// ParseCrack reads a crack written as POSITION:FACE, the face soffit or back, such as
// 2.1:soffit. The position is read by the function given, so it may carry its units.
func ParseCrack(text string, length func(string) (float64, error)) (Crack, error) {
	at, face, ok := strings.Cut(text, ":")
	if !ok {
		return Crack{}, fmt.Errorf("%w: a crack is written POSITION:FACE, such as 2.1:soffit, not %q", ErrSurvey, text)
	}
	x, err := length(at)
	if err != nil {
		return Crack{}, fmt.Errorf("%w: %v", ErrSurvey, err)
	}
	switch strings.ToLower(strings.TrimSpace(face)) {
	case "soffit", "intrados":
		return Crack{X: x, Soffit: true}, nil
	case "back", "extrados":
		return Crack{X: x}, nil
	}
	return Crack{}, fmt.Errorf("%w: a crack is in the soffit or the back, not %q", ErrSurvey, face)
}

// Pattern is the cracks one cause would open.
type Pattern struct {
	Cause  string
	Cracks []Crack
}

// Fit is how well the cracks found agree with a pattern.
type Fit struct {
	Pattern Pattern
	// Explained are the cracks found within the tolerance of one the pattern opens on
	// the same face; Unexplained the rest.
	Explained, Unexplained []Crack
	// Missing are the pattern's cracks no crack found answers to.
	Missing []Crack
	// Distance is the mean distance from each explained crack to its pattern crack.
	Distance float64
}

// Match sets the cracks found against a pattern, each pattern crack answering for at
// most one crack found, nearest first.
func Match(found []Crack, p Pattern, tolerance float64) Fit {
	type pair struct {
		f, q int
		d    float64
	}
	var pairs []pair
	for i, c := range found {
		for j, q := range p.Cracks {
			if d := math.Abs(c.X - q.X); c.Soffit == q.Soffit && d <= tolerance {
				pairs = append(pairs, pair{i, j, d})
			}
		}
	}
	sort.SliceStable(pairs, func(a, b int) bool { return pairs[a].d < pairs[b].d })
	usedF, usedQ := map[int]bool{}, map[int]bool{}
	fit := Fit{Pattern: p}
	total := 0.0
	for _, pr := range pairs {
		if usedF[pr.f] || usedQ[pr.q] {
			continue
		}
		usedF[pr.f], usedQ[pr.q] = true, true
		total += pr.d
	}
	for i, c := range found {
		if usedF[i] {
			fit.Explained = append(fit.Explained, c)
		} else {
			fit.Unexplained = append(fit.Unexplained, c)
		}
	}
	for j, q := range p.Cracks {
		if !usedQ[j] {
			fit.Missing = append(fit.Missing, q)
		}
	}
	if n := len(fit.Explained); n > 0 {
		fit.Distance = total / float64(n)
	}
	return fit
}

// Best sets the cracks against every pattern and puts the fits in order, the one that
// explains the most cracks first, then the one leaving fewest of its own unanswered,
// then the nearest.
func Best(found []Crack, patterns []Pattern, tolerance float64) ([]Fit, error) {
	if len(found) == 0 {
		return nil, fmt.Errorf("%w: no cracks to explain", ErrSurvey)
	}
	if !(tolerance > 0) {
		return nil, fmt.Errorf("%w: a tolerance of %g m", ErrSurvey, tolerance)
	}
	fits := make([]Fit, len(patterns))
	for i, p := range patterns {
		fits[i] = Match(found, p, tolerance)
	}
	sort.SliceStable(fits, func(a, b int) bool {
		fa, fb := fits[a], fits[b]
		if len(fa.Explained) != len(fb.Explained) {
			return len(fa.Explained) > len(fb.Explained)
		}
		if len(fa.Missing) != len(fb.Missing) {
			return len(fa.Missing) < len(fb.Missing)
		}
		return fa.Distance < fb.Distance
	})
	return fits, nil
}
