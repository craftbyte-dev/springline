// Package config reads the bridge file: a JSON description of one arch, its ring, the
// fill and road over it, and how it is to be analysed. Quantities are written with their
// units, such as "450 mm" or "19 kN/m3", and every complaint names the field it is about,
// or the line and column of a fault in the JSON itself.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/craftbyte-dev/springline/abutment"
	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/material"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/units"
)

// ErrConfig is wrapped by every error from a bridge file.
var ErrConfig = errors.New("bridge file")

// File is the bridge file as written.
type File struct {
	Name     string    `json:"name"`
	Arch     Arch      `json:"arch"`
	Ring     Ring      `json:"ring"`
	Fill     Fill      `json:"fill"`
	Analysis Analysis  `json:"analysis"`
	Mexe     *Mexe     `json:"mexe"`
	Abutment *Abutment `json:"abutment"`
}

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

// Arch is the shape of the intrados.
type Arch struct {
	Shape  string `json:"shape"`
	Span   string `json:"span"`
	Rise   string `json:"rise"`
	Radius string `json:"radius"`
}

// Ring is the masonry of the ring.
type Ring struct {
	Thickness  string `json:"thickness"`
	Width      string `json:"width"`
	Masonry    string `json:"masonry"`
	UnitWeight string `json:"unitWeight"`
}

// Fill is what lies over the ring.
type Fill struct {
	Depth      string `json:"depth"`
	Material   string `json:"material"`
	UnitWeight string `json:"unitWeight"`
	Surfacing  string `json:"surfacing"`
	Road       string `json:"road"`
	Dispersal  string `json:"dispersal"`
}

// Analysis is how the ring is to be analysed.
type Analysis struct {
	Voussoirs int    `json:"voussoirs"`
	Effective string `json:"effectiveWidth"`
}

// Bridge is the bridge file read and checked.
type Bridge struct {
	Name    string
	Shape   *arch.Shape
	Masonry material.Masonry
	Fill    material.Fill
	Loads   loads.Bridge
	// EffectiveWidth is the width of barrel taken to carry one axle, m.
	EffectiveWidth float64
	// Mexe is the bridge as the MEXE method sees it.
	Mexe mexe.Arch
	// Abutment is nil when the file describes none.
	Abutment *abutment.Abutment
}

// barrel factors by masonry and fill factors by fill, as the method's tables give them
var barrelFactors = map[string]float64{
	"granite": 1.5, "limestone": 1.2, "engineering brick": 1.2, "concrete": 1.2,
	"sandstone": 1.0, "common brick": 1.0, "rubble": 0.9,
}

var fillFactors = map[string]float64{"mass concrete": 1.0, "granular": 0.7, "rubble": 0.7, "clay": 0.5}

func fail(field, format string, a ...any) error {
	return fmt.Errorf("%w: %s: %s", ErrConfig, field, fmt.Sprintf(format, a...))
}

// position turns a byte offset into a line and column, both from 1.
func position(data []byte, offset int64) (int, int) {
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	before := data[:offset]
	line := bytes.Count(before, []byte("\n")) + 1
	col := int(offset) - bytes.LastIndexByte(before, '\n')
	return line, col
}

// Parse reads a bridge file from its bytes; name is used in complaints.
func Parse(data []byte, name string) (Bridge, error) {
	var f File
	// positions are counted in the text after any byte order mark
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		var syn *json.SyntaxError
		var typ *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syn):
			// the offset counts the bad byte as read
			line, col := position(data, syn.Offset-1)
			return Bridge{}, fmt.Errorf("%w: %s:%d:%d: %s", ErrConfig, name, line, col, syn.Error())
		case errors.As(err, &typ):
			return Bridge{}, fail(typ.Field, "expected %s, not a JSON %s", typ.Type, typ.Value)
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return Bridge{}, fail(field, "is not a field of a bridge file")
		}
		return Bridge{}, fmt.Errorf("%w: %s: %v", ErrConfig, name, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		off := dec.InputOffset()
		for off < int64(len(data)) && strings.ContainsRune(" \t\r\n", rune(data[off])) {
			off++
		}
		line, col := position(data, off)
		return Bridge{}, fmt.Errorf("%w: %s:%d:%d: something follows the bridge", ErrConfig, name, line, col)
	}
	return f.Build()
}

// Read reads a bridge file from disk.
func Read(path string) (Bridge, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Bridge{}, fmt.Errorf("%w: cannot read %s", ErrConfig, path)
	}
	return Parse(data, path)
}

func quantity(field, text string, kind units.Kind, fallback float64, required bool) (float64, error) {
	if strings.TrimSpace(text) == "" {
		if required {
			return 0, fail(field, "is needed")
		}
		return fallback, nil
	}
	v, err := units.Parse(text, kind)
	if err != nil {
		return 0, fail(field, "%v", err)
	}
	return v, nil
}

// Build checks the file and works out the bridge it describes.
func (f File) Build() (Bridge, error) {
	span, err := quantity("arch.span", f.Arch.Span, units.Length, 0, true)
	if err != nil {
		return Bridge{}, err
	}
	shape, err := f.shape(span)
	if err != nil {
		return Bridge{}, err
	}
	masonry, err := material.LookupMasonry(orDefault(f.Ring.Masonry, "sandstone"))
	if err != nil {
		return Bridge{}, fail("ring.masonry", "%v", err)
	}
	fill, err := material.LookupFill(orDefault(f.Fill.Material, "granular"))
	if err != nil {
		return Bridge{}, fail("fill.material", "%v", err)
	}
	thickness, err := quantity("ring.thickness", f.Ring.Thickness, units.Length, 0, true)
	if err != nil {
		return Bridge{}, err
	}
	width, err := quantity("ring.width", f.Ring.Width, units.Length, 1, false)
	if err != nil {
		return Bridge{}, err
	}
	gamma, err := quantity("ring.unitWeight", f.Ring.UnitWeight, units.UnitWeight, masonry.UnitWeight, false)
	if err != nil {
		return Bridge{}, err
	}
	ring, err := arch.NewRing(shape, thickness, width, gamma)
	if err != nil {
		return Bridge{}, fail("ring", "%v", err)
	}
	b := Bridge{Name: orDefault(f.Name, "arch"), Shape: shape, Masonry: masonry, Fill: fill}
	depth, err := quantity("fill.depth", f.Fill.Depth, units.Length, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	fillWeight, err := quantity("fill.unitWeight", f.Fill.UnitWeight, units.UnitWeight, fill.UnitWeight, false)
	if err != nil {
		return Bridge{}, err
	}
	surfacing, err := quantity("fill.surfacing", f.Fill.Surfacing, units.Length, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	roadWeight, err := material.SurfacingWeight(orDefault(f.Fill.Road, "asphalt"))
	if err != nil {
		return Bridge{}, fail("fill.road", "%v", err)
	}
	dispersal, err := quantity("fill.dispersal", f.Fill.Dispersal, units.Angle, fill.Dispersal, false)
	if err != nil {
		return Bridge{}, err
	}
	pieces := f.Analysis.Voussoirs
	if pieces == 0 {
		pieces = 24
	}
	b.Loads = loads.Bridge{
		Ring: ring, Voussoirs: pieces, FillAtCrown: depth, FillWeight: fillWeight,
		Surfacing: surfacing, SurfacingWeight: roadWeight, Dispersal: dispersal,
	}
	if err := b.Loads.Check(); err != nil {
		return Bridge{}, fail("fill", "%v", err)
	}
	// an axle's load spreads across the barrel as it does along it, from a wheel track
	// of 1.8 m, but never over more than the barrel
	spread := 1.8 + 2*depth*0.5
	b.EffectiveWidth, err = quantity("analysis.effectiveWidth", f.Analysis.Effective, units.Length, minf(width, spread), false)
	if err != nil {
		return Bridge{}, err
	}
	if !(b.EffectiveWidth > 0) || b.EffectiveWidth > width+1e-9 {
		return Bridge{}, fail("analysis.effectiveWidth", "%g m is not within the %g m barrel", b.EffectiveWidth, width)
	}
	if b.Mexe, err = f.mexe(b, depth); err != nil {
		return Bridge{}, err
	}
	if f.Abutment != nil {
		if b.Abutment, err = f.abutment(); err != nil {
			return Bridge{}, err
		}
	}
	return b, nil
}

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
		Span: b.Shape.Span, RiseCrown: b.Shape.Rise, RiseQuarter: quarter,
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

func (f File) shape(span float64) (*arch.Shape, error) {
	kind := strings.ToLower(orDefault(f.Arch.Shape, "segmental"))
	rise, err := quantity("arch.rise", f.Arch.Rise, units.Length, 0, kind != "semicircular" && kind != "pointed")
	if err != nil {
		return nil, err
	}
	var s *arch.Shape
	switch kind {
	case "segmental":
		s, err = arch.Segmental(span, rise)
	case "semicircular":
		s, err = arch.Semicircular(span)
	case "pointed":
		var radius float64
		radius, err = quantity("arch.radius", f.Arch.Radius, units.Length, span, false)
		if err == nil {
			s, err = arch.Pointed(span, radius)
		}
	case "elliptical":
		s, err = arch.Elliptical(span, rise)
	case "parabolic":
		s, err = arch.Parabolic(span, rise)
	case "catenary":
		s, err = arch.Catenary(span, rise)
	case "three-centred", "three-centered", "basket":
		s, err = arch.ThreeCentred(span, rise, 60)
	default:
		return nil, fail("arch.shape", "%q is not segmental, semicircular, pointed, elliptical, parabolic, three-centred or catenary", f.Arch.Shape)
	}
	if err != nil {
		var ce interface{ Unwrap() error }
		if errors.As(err, &ce) && errors.Is(err, ErrConfig) {
			return nil, err
		}
		return nil, fail("arch", "%v", err)
	}
	return s, nil
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
