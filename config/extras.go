package config

// The parts of the bridge file that are about more than the ring itself: the abutments
// and the inputs of the MEXE assessment.

import (
	"math"

	"github.com/craftbyte-dev/springline/abutment"
	"github.com/craftbyte-dev/springline/material"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/units"
)

// Abutment is the block each springing stands on, the same at both ends.
type Abutment struct {
	Height   string  `json:"height"`
	Base     string  `json:"base"`
	Top      string  `json:"top"`
	Masonry  string  `json:"masonry"`
	Friction float64 `json:"friction"`
	Bearing  string  `json:"bearing"`
	Backing  string  `json:"backing"`
}

// Mexe is what the MEXE assessment needs beyond the shape of the bridge.
type Mexe struct {
	Barrel    float64 `json:"barrel"`
	Fill      float64 `json:"fill"`
	Condition float64 `json:"condition"`
	Joints    struct {
		Width    string `json:"width"`
		Pointing string `json:"pointing"`
		Mortar   string `json:"mortar"`
	} `json:"joints"`
}

var barrelFactors = map[string]float64{
	"granite": 1.5, "limestone": 1.2, "engineering brick": 1.2, "concrete": 1.2,
	"sandstone": 1.0, "common brick": 1.0, "rubble": 0.9,
}

var fillFactors = map[string]float64{"mass concrete": 1.0, "granular": 0.7, "rubble": 0.7, "clay": 0.5}

func (f File) abutment() (*abutment.Abutment, error) {
	in := f.Abutment
	m, err := material.LookupMasonry(orDefault(in.Masonry, orDefault(f.Ring.Masonry, "sandstone")))
	if err != nil {
		return nil, fail("abutment.masonry", "%v", err)
	}
	a := &abutment.Abutment{UnitWeight: m.UnitWeight, Friction: in.Friction}
	if a.Friction == 0 {
		a.Friction = 0.6
	}
	fields := []struct {
		name, text string
		kind       units.Kind
		to         *float64
		fallback   float64
		required   bool
	}{
		{"abutment.height", in.Height, units.Length, &a.Height, 0, true},
		{"abutment.base", in.Base, units.Length, &a.Base, 0, true},
		{"abutment.top", in.Top, units.Length, &a.Top, -1, false},
		{"abutment.bearing", in.Bearing, units.Pressure, &a.Bearing, 300, false},
		{"abutment.backing", in.Backing, units.Force, &a.Backing, 0, false},
	}
	for _, fl := range fields {
		v, err := quantity(fl.name, fl.text, fl.kind, fl.fallback, fl.required)
		if err != nil {
			return nil, err
		}
		*fl.to = v
	}
	if a.Top < 0 {
		a.Top = a.Base
	}
	if _, err := a.Stability(0, 0); err != nil {
		return nil, fail("abutment", "%v", err)
	}
	return a, nil
}

func (f File) mexe(b Bridge, depth float64) (mexe.Arch, error) {
	quarter, _ := b.Shape.HeightAt(b.Shape.Span / 4)
	a := mexe.Arch{
		Span: b.MexeSpan(), RiseCrown: b.Shape.Rise, RiseQuarter: quarter,
		Ring: b.Loads.Ring.Thickness, Fill: depth,
		Barrel: barrelFactors[b.Masonry.Name], FillFactor: fillFactors[b.Fill.Name],
		Condition: 1, Joints: mexe.Joints{Width: 0.01, Mortar: "fair"},
	}
	m := f.Mexe
	if m == nil {
		return a, nil
	}
	if m.Barrel != 0 {
		a.Barrel = m.Barrel
	}
	if m.Fill != 0 {
		a.FillFactor = m.Fill
	}
	if m.Condition != 0 {
		a.Condition = m.Condition
	}
	var err error
	if a.Joints.Width, err = quantity("mexe.joints.width", m.Joints.Width, units.Length, 0.01, false); err != nil {
		return a, err
	}
	if a.Joints.Pointing, err = quantity("mexe.joints.pointing", m.Joints.Pointing, units.Length, 0, false); err != nil {
		return a, err
	}
	a.Joints.Mortar = orDefault(m.Joints.Mortar, "fair")
	return a, nil
}

// SkewSpan is the span measured along the road, across a skewed arch.
func (b Bridge) SkewSpan() float64 { return b.Shape.Span / math.Cos(units.Radians(b.Skew)) }

// MexeSpan is the span the MEXE method takes: the square span, or the span on the skew
// once the skew passes 15 degrees, which errs on the side of safety.
func (b Bridge) MexeSpan() float64 {
	if b.Skew > 15 {
		return b.SkewSpan()
	}
	return b.Shape.Span
}
