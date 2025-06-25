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
	"github.com/craftbyte-dev/springline/vehicles"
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
	Vehicles []Vehicle `json:"vehicles"`
	// Inspection is what was found on the last visit.
	Inspection *Inspection `json:"inspection"`
}

// Arch is the shape of the intrados.
type Arch struct {
	Shape  string `json:"shape"`
	Span   string `json:"span"`
	Rise   string `json:"rise"`
	Radius string `json:"radius"`
	// Skew is the angle between the road and the square across the span.
	Skew string `json:"skew"`
}

// Ring is the masonry of the ring.
type Ring struct {
	Thickness  string `json:"thickness"`
	Width      string `json:"width"`
	Masonry    string `json:"masonry"`
	UnitWeight string `json:"unitWeight"`
	// Strength is the crushing strength of the masonry, over its table value; or it
	// may be worked out from the strengths of the units and the mortar.
	Strength string `json:"strength"`
	// MortarLoss is how deep the mortar has gone from the joints at the soffit; the
	// ring bears on what is left behind it.
	MortarLoss     string `json:"mortarLoss"`
	UnitStrength   string `json:"unitStrength"`
	MortarStrength string `json:"mortarStrength"`
}

// Fill is what lies over the ring.
type Fill struct {
	Depth      string `json:"depth"`
	Material   string `json:"material"`
	UnitWeight string `json:"unitWeight"`
	Surfacing  string `json:"surfacing"`
	Road       string `json:"road"`
	Dispersal  string `json:"dispersal"`
	// RoadDispersal is the angle a wheel load spreads at through the surfacing.
	RoadDispersal string `json:"roadDispersal"`
	// Backing is the height above the springings the haunches are built up solid to.
	Backing string `json:"backing"`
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
	// MortarLoss is the depth of mortar lost at the soffit, m; the ring analysed is that
	// much thinner, the road where it was.
	MortarLoss float64
	// Mexe is the bridge as the MEXE method sees it.
	Mexe mexe.Arch
	// Skew is the angle of skew in degrees; the ring is analysed on the square span.
	Skew float64
	// Abutment is nil when the file describes none.
	Abutment *abutment.Abutment
	// Vehicles are the ones the file adds to those every bridge knows.
	Vehicles []vehicles.Vehicle
	// Inspection is nil when the file records none.
	Inspection *Inspected
}

// barrel factors by masonry and fill factors by fill, as the method's tables give them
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
	built, err := quantity("ring.thickness", f.Ring.Thickness, units.Length, 0, true)
	if err != nil {
		return Bridge{}, err
	}
	loss, err := quantity("ring.mortarLoss", f.Ring.MortarLoss, units.Length, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	if loss < 0 || (built > 0 && loss >= built/2) {
		return Bridge{}, fail("ring.mortarLoss", "%g m of a %g m ring", loss, built)
	}
	// the ring that carries load is what is left above the lost mortar, on an intrados
	// that much higher: the analysis takes it as thinner by the loss
	thickness := built - loss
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
	if f.Ring.UnitStrength != "" || f.Ring.MortarStrength != "" {
		unit, err := quantity("ring.unitStrength", f.Ring.UnitStrength, units.Pressure, 0, true)
		if err != nil {
			return Bridge{}, err
		}
		mortar, err := quantity("ring.mortarStrength", f.Ring.MortarStrength, units.Pressure, 0, true)
		if err != nil {
			return Bridge{}, err
		}
		masonry.Strength = material.Characteristic(unit, mortar, 0.55)
	}
	if masonry.Strength, err = quantity("ring.strength", f.Ring.Strength, units.Pressure, masonry.Strength, false); err != nil {
		return Bridge{}, err
	}
	if !(masonry.Strength > 0) {
		return Bridge{}, fail("ring.strength", "the masonry must have some strength")
	}
	skew, err := quantity("arch.skew", f.Arch.Skew, units.Angle, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	if skew < 0 || skew >= 60 {
		return Bridge{}, fail("arch.skew", "a skew of %g degrees; an arch skewed past 60 needs more than a square analysis", skew)
	}
	b := Bridge{Name: orDefault(f.Name, "arch"), Shape: shape, Masonry: masonry, Fill: fill, Skew: skew, MortarLoss: loss}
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
	roadDispersal, err := quantity("fill.roadDispersal", f.Fill.RoadDispersal, units.Angle, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	backing, err := quantity("fill.backing", f.Fill.Backing, units.Length, 0, false)
	if err != nil {
		return Bridge{}, err
	}
	pieces := f.Analysis.Voussoirs
	if pieces == 0 {
		pieces = 24
	}
	b.Loads = loads.Bridge{
		Ring: ring, Voussoirs: pieces, FillAtCrown: depth + loss, FillWeight: fillWeight,
		Surfacing: surfacing, SurfacingWeight: roadWeight, Dispersal: dispersal,
		Backing: backing, BackingWeight: gamma, SurfacingDispersal: roadDispersal,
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
	if b.Vehicles, err = f.vehicles(); err != nil {
		return Bridge{}, err
	}
	if f.Inspection != nil {
		if b.Inspection, err = f.Inspection.read(b.Shape.Span); err != nil {
			return Bridge{}, err
		}
	}
	return b, nil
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
