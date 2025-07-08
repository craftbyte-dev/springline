// Package units reads and writes the quantities an arch is described in: lengths in
// metres or millimetres (or feet and inches for old drawings), forces in kilonewtons or
// tonnes, unit weights in kilonewtons a cubic metre, and angles in degrees.
//
// Everything is held in SI base units of the trade: metres, kilonewtons and kN/m3.
package units

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Gravity turns a mass in tonnes into a weight in kilonewtons.
const Gravity = 9.80665

// ErrUnit is wrapped by every error from a quantity that cannot be read.
var ErrUnit = errors.New("not a quantity")

// Kind is what a quantity measures.
type Kind int

// The kinds of quantity.
const (
	Length Kind = iota
	Force
	UnitWeight
	Angle
	Pressure
)

var kindNames = map[Kind]string{
	Length: "length", Force: "force", UnitWeight: "unit weight", Angle: "angle", Pressure: "pressure",
}

func (k Kind) String() string { return kindNames[k] }

// factors to the base unit of each kind; a bare number is taken in the first unit listed
// in defaults.
var factors = map[Kind]map[string]float64{
	Length: {
		"m": 1, "mm": 0.001, "cm": 0.01, "km": 1000,
		"ft": 0.3048, "in": 0.0254, "yd": 0.9144,
	},
	Force: {
		"kn": 1, "n": 0.001, "mn": 1000, "t": Gravity, "tonne": Gravity, "tonnes": Gravity,
		"kgf": Gravity / 1000,
	},
	UnitWeight: {"kn/m3": 1, "n/m3": 0.001, "t/m3": Gravity, "kg/m3": Gravity / 1000},
	Angle:      {"deg": 1, "°": 1, "rad": 180 / math.Pi},
	Pressure:   {"kpa": 1, "kn/m2": 1, "mpa": 1000, "n/mm2": 1000, "pa": 0.001},
}

var defaults = map[Kind]string{Length: "m", Force: "kn", UnitWeight: "kn/m3", Angle: "deg", Pressure: "kpa"}

// Parse reads a quantity such as "450 mm", "18 kN/m3", "11.5 t" or a bare "6.2", which is
// taken in the base unit. Feet and inches may be written together as 10ft 6in.
func Parse(text string, kind Kind) (float64, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return 0, fmt.Errorf("%w: an empty %s", ErrUnit, kind)
	}
	if lower := strings.ToLower(t); kind == Length && strings.Contains(lower, "ft") && strings.Contains(lower, "in") {
		return feetAndInches(lower, text)
	}
	return single(t, text, kind)
}

// feetAndInches reads a length written as 10ft 6in: feet and then inches, each a single
// quantity read on its own, so neither half is taken for another pair of them. The
// inches go the same way as the feet, so -10ft 6in is ten and a half feet back.
func feetAndInches(t, text string) (float64, error) {
	i := strings.Index(t, "ft")
	head, tail := strings.TrimSpace(t[:i+2]), strings.TrimSpace(t[i+2:])
	bad := fmt.Errorf("%w: %q is not a length in feet and inches", ErrUnit, text)
	if !strings.HasSuffix(tail, "in") {
		return 0, bad
	}
	ft, err1 := single(head, text, Length)
	in, err2 := single(tail, text, Length)
	if err1 != nil || err2 != nil || strings.HasPrefix(tail, "-") || strings.HasPrefix(tail, "+") {
		return 0, bad
	}
	if math.Signbit(ft) {
		return ft - in, nil
	}
	return ft + in, nil
}

// single reads one number and its unit.
func single(t, text string, kind Kind) (float64, error) {
	end := 0
	for end < len(t) && (unicode.IsDigit(rune(t[end])) || strings.ContainsRune("+-.eE", rune(t[end]))) {
		// an e only belongs to the number when a digit or sign follows it
		if (t[end] == 'e' || t[end] == 'E') && (end+1 >= len(t) || !strings.ContainsRune("0123456789+-", rune(t[end+1]))) {
			break
		}
		end++
	}
	v, err := strconv.ParseFloat(t[:end], 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q is not a %s", ErrUnit, text, kind)
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%w: %q is too large", ErrUnit, text)
	}
	unit := strings.ToLower(strings.TrimSpace(t[end:]))
	if unit == "" {
		unit = defaults[kind]
	}
	f, ok := factors[kind][unit]
	if !ok {
		return 0, fmt.Errorf("%w: %q is not a unit of %s", ErrUnit, t[end:], kind)
	}
	return v * f, nil
}

// MustParse is Parse for constants in code and tests; it panics on a bad quantity.
func MustParse(text string, kind Kind) float64 {
	v, err := Parse(text, kind)
	if err != nil {
		panic(err)
	}
	return v
}

// Metres writes a length to the millimetre, as it would go on a drawing.
func Metres(m float64) string { return strconv.FormatFloat(round(m, 3), 'f', 3, 64) + " m" }

// Millimetres writes a length in whole millimetres.
func Millimetres(m float64) string {
	return strconv.FormatFloat(math.Round(m*1000), 'f', 0, 64) + " mm"
}

// Kilonewtons writes a force to a tenth of a kilonewton.
func Kilonewtons(kn float64) string { return strconv.FormatFloat(round(kn, 1), 'f', 1, 64) + " kN" }

// Tonnes writes a force as the mass that weighs it, to a tenth of a tonne.
func Tonnes(kn float64) string { return strconv.FormatFloat(round(kn/Gravity, 1), 'f', 1, 64) + " t" }

// Degrees writes an angle to a tenth of a degree.
func Degrees(d float64) string { return strconv.FormatFloat(round(d, 1), 'f', 1, 64) + "°" }

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0 // no negative zero on a drawing
	}
	return r
}

// Radians turns degrees into radians.
func Radians(deg float64) float64 { return deg * math.Pi / 180 }

// DegreesOf turns radians into degrees.
func DegreesOf(rad float64) float64 { return rad * 180 / math.Pi }
