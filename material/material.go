// Package material holds the properties of what an arch bridge is built of: the masonry
// of the ring, the fill over it and the road on top. The figures are typical values for
// assessment, to be replaced by tests on the bridge itself where there are any.
package material

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Masonry is the stone or brick of the ring.
type Masonry struct {
	Name string
	// UnitWeight in kN/m3.
	UnitWeight float64
	// Strength is a typical crushing strength of the masonry as built, in kPa.
	Strength float64
	// Friction is the angle of friction on a bed joint, in degrees.
	Friction float64
}

// Fill is what lies over the ring between the spandrels.
type Fill struct {
	Name       string
	UnitWeight float64 // kN/m3
	// Friction is the angle of internal friction of the fill, in degrees.
	Friction float64
	// Dispersal is the angle from the vertical at which a wheel load spreads through it.
	Dispersal float64
}

var masonry = []Masonry{
	{"granite", 26, 40000, 35},
	{"limestone", 24, 25000, 35},
	{"sandstone", 23, 20000, 35},
	{"rubble", 21, 5000, 30},
	{"engineering brick", 22, 15000, 32},
	{"common brick", 19, 7000, 30},
	{"concrete", 24, 20000, 35},
}

var fills = []Fill{
	{"granular", 20, 35, 26.6},
	{"rubble", 19, 30, 26.6},
	{"clay", 18, 20, 26.6},
	{"mass concrete", 23, 0, 45},
}

// Surfacing unit weights in kN/m3.
var surfacing = map[string]float64{"asphalt": 23, "setts": 26, "gravel": 19, "concrete": 24}

func names[T any](list []T, name func(T) string) []string {
	out := make([]string, len(list))
	for i, v := range list {
		out[i] = name(v)
	}
	sort.Strings(out)
	return out
}

// LookupMasonry finds masonry by name, ignoring case.
func LookupMasonry(name string) (Masonry, error) {
	for _, m := range masonry {
		if strings.EqualFold(m.Name, strings.TrimSpace(name)) {
			return m, nil
		}
	}
	return Masonry{}, fmt.Errorf("no masonry %q; known: %s", name,
		strings.Join(names(masonry, func(m Masonry) string { return m.Name }), ", "))
}

// LookupFill finds a fill by name, ignoring case.
func LookupFill(name string) (Fill, error) {
	for _, f := range fills {
		if strings.EqualFold(f.Name, strings.TrimSpace(name)) {
			return f, nil
		}
	}
	return Fill{}, fmt.Errorf("no fill %q; known: %s", name,
		strings.Join(names(fills, func(f Fill) string { return f.Name }), ", "))
}

// SurfacingWeight is the unit weight of a road surface, in kN/m3.
func SurfacingWeight(name string) (float64, error) {
	if w, ok := surfacing[strings.ToLower(strings.TrimSpace(name))]; ok {
		return w, nil
	}
	known := make([]string, 0, len(surfacing))
	for k := range surfacing {
		known = append(known, k)
	}
	sort.Strings(known)
	return 0, fmt.Errorf("no surfacing %q; known: %s", name, strings.Join(known, ", "))
}

// MasonryNames lists the masonry there are figures for.
func MasonryNames() []string { return names(masonry, func(m Masonry) string { return m.Name }) }

// FillNames lists the fills there are figures for.
func FillNames() []string { return names(fills, func(f Fill) string { return f.Name }) }

// Stress is the mean compressive stress of a thrust spread over a joint of the given
// depth across a unit width, in kPa, and the peak stress at the edge for a thrust off
// the joint's centre, taking no tension: within the middle third the stress varies
// linearly, outside it only the part of the joint within three times the eccentricity
// gap carries load.
func Stress(thrust, depth, eccentricity float64) (mean, peak float64) {
	if depth <= 0 {
		return 0, 0
	}
	mean = thrust / depth
	e := eccentricity
	if e < 0 {
		e = -e
	}
	if e <= depth/6 {
		return mean, mean * (1 + 6*e/depth)
	}
	// the thrust lies outside the middle third: a triangle of stress over 3 (d/2 - e)
	bearing := 3 * (depth/2 - e)
	if bearing <= 0 {
		return mean, 0
	}
	return mean, 2 * thrust / bearing
}

// Characteristic is the compressive strength of masonry from the strength of its units
// and of its mortar, both in kPa, in the form Eurocode 6 gives: K fb^0.7 fm^0.3, with the
// strengths in N/mm2 and K about 0.55 for solid units in general purpose mortar.
func Characteristic(unit, mortar, k float64) float64 {
	if unit <= 0 || mortar <= 0 || k <= 0 {
		return 0
	}
	fb, fm := unit/1000, mortar/1000
	return k * math.Pow(fb, 0.7) * math.Pow(fm, 0.3) * 1000
}
