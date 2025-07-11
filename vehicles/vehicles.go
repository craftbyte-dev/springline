// Package vehicles holds the axle groups of common lorries, to roll across an arch: each
// axle's load and its distance behind the front axle. The weights and spacings are
// typical of each kind, not the legal limits of any one country.
package vehicles

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/units"
)

// Vehicle is a set of axles in a row.
type Vehicle struct {
	Name string
	// Axles are the loads in kN, front first.
	Axles []float64
	// Behind is each axle's distance behind the front axle, m; the first is nought.
	Behind []float64
}

func t(tonnes ...float64) []float64 {
	out := make([]float64, len(tonnes))
	for i, v := range tonnes {
		out[i] = v * units.Gravity
	}
	return out
}

var known = []Vehicle{
	{"axle", t(11.5), []float64{0}},
	{"18t lorry", t(7, 11), []float64{0, 3.0}},
	{"26t lorry", t(7, 9.5, 9.5), []float64{0, 3.2, 4.55}},
	{"32t lorry", t(6.5, 6.5, 9.5, 9.5), []float64{0, 1.8, 4.8, 6.15}},
	{"40t artic", t(6.5, 10.5, 7.67, 7.67, 7.66), []float64{0, 3.6, 9.3, 10.65, 12.0}},
	{"44t artic", t(7, 11.5, 8.5, 8.5, 8.5), []float64{0, 3.6, 9.3, 10.65, 12.0}},
}

// Lookup finds a vehicle by name, ignoring case.
func Lookup(name string) (Vehicle, error) {
	for _, v := range known {
		if strings.EqualFold(v.Name, strings.TrimSpace(name)) {
			return v, nil
		}
	}
	return Vehicle{}, fmt.Errorf("no vehicle %q; known: %s", name, strings.Join(Names(), ", "))
}

// Names lists the vehicles there are.
func Names() []string {
	out := make([]string, len(known))
	for i, v := range known {
		out[i] = v.Name
	}
	sort.Strings(out)
	return out
}

// Single is one axle of the given load, in kN.
func Single(load float64) Vehicle {
	return Vehicle{Name: "axle", Axles: []float64{load}, Behind: []float64{0}}
}

// Weight is the whole vehicle's load in kN.
func (v Vehicle) Weight() float64 {
	s := 0.0
	for _, a := range v.Axles {
		s += a
	}
	return s
}

// Heaviest is the load on the vehicle's heaviest axle, kN: what a method that rates a
// bridge by its axle load, as MEXE does, must allow.
func (v Vehicle) Heaviest() float64 {
	most := 0.0
	for _, a := range v.Axles {
		most = math.Max(most, a)
	}
	return most
}

// Length is the distance from the front axle to the back one.
func (v Vehicle) Length() float64 { return v.Behind[len(v.Behind)-1] }

// At is the vehicle's axles with its front axle at x, driving from left to right, leaving
// out any axle off the span.
func (v Vehicle) At(x, span float64) []loads.Axle {
	var out []loads.Axle
	for i, load := range v.Axles {
		ax := x - v.Behind[i]
		if ax >= 0 && ax <= span {
			out = append(out, loads.Axle{X: ax, Load: load})
		}
	}
	return out
}

// Positions are the places of the front axle as the vehicle crosses a span, every step
// metres, from the front axle reaching the span to the last leaving it.
func (v Vehicle) Positions(span, step float64) []float64 {
	if step <= 0 {
		step = span / 40
	}
	var out []float64
	for x := 0.0; x <= span+v.Length()+1e-9; x += step {
		out = append(out, x)
	}
	return out
}

// Convoy is n of a vehicle in a line, each `gap` metres behind the one in front, from
// its back axle to the next one's front axle: the worst a short span sees in a queue.
func Convoy(v Vehicle, n int, gap float64) (Vehicle, error) {
	if n < 1 || gap < 0 {
		return Vehicle{}, fmt.Errorf("a convoy of %d with gaps of %g m", n, gap)
	}
	out := Vehicle{Name: v.Name}
	if n > 1 {
		out.Name = fmt.Sprintf("%d x %s", n, v.Name)
	}
	offset := 0.0
	for k := 0; k < n; k++ {
		for i, a := range v.Axles {
			out.Axles = append(out.Axles, a)
			out.Behind = append(out.Behind, offset+v.Behind[i])
		}
		offset += v.Length() + gap
	}
	return out, nil
}

// New is a vehicle of the given axle loads, kN, front first, and the gap from each axle
// to the next one behind it, m: one gap fewer than there are axles.
func New(name string, axles, gaps []float64) (Vehicle, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return Vehicle{}, fmt.Errorf("a vehicle needs a name")
	case len(axles) == 0:
		return Vehicle{}, fmt.Errorf("the %s has no axles", name)
	case len(gaps) != len(axles)-1:
		return Vehicle{}, fmt.Errorf("the %s has %d axles and so %d gaps between them, not %d", name, len(axles), len(axles)-1, len(gaps))
	}
	v := Vehicle{Name: name, Axles: append([]float64(nil), axles...), Behind: []float64{0}}
	for i, a := range axles {
		if !(a > 0) || math.IsInf(a, 0) {
			return Vehicle{}, fmt.Errorf("axle %d of the %s carries %g kN", i+1, name, a)
		}
	}
	for i, g := range gaps {
		if !(g > 0) || math.IsInf(g, 0) {
			return Vehicle{}, fmt.Errorf("the gap behind axle %d of the %s is %g m", i+1, name, g)
		}
		v.Behind = append(v.Behind, v.Behind[i]+g)
	}
	return v, nil
}

// Find looks a vehicle up by name, ignoring case, among the extra ones first and then the
// ones every bridge knows.
func Find(extra []Vehicle, name string) (Vehicle, error) {
	for _, v := range extra {
		if strings.EqualFold(v.Name, strings.TrimSpace(name)) {
			return v, nil
		}
	}
	if v, err := Lookup(name); err == nil {
		return v, nil
	}
	return Vehicle{}, fmt.Errorf("no vehicle %q; known: %s", name, strings.Join(NamesWith(extra), ", "))
}

// NamesWith lists the vehicles every bridge knows and the extra ones, in order.
func NamesWith(extra []Vehicle) []string {
	out := Names()
	for _, v := range extra {
		out = append(out, v.Name)
	}
	sort.Strings(out)
	return out
}
