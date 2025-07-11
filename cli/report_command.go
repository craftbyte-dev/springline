package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/rating"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("report", command{
		summary: "every check at once: shape, thrust, MEXE, collapse and abutments",
		usage:   "springline report [--axle 11.5t | --vehicle NAME] [--step 0.5] [--markdown | --json] <bridge.json>",
		run:     reportCommand,
	})
}

func reportCommand(e env, args []string) error {
	fs := flags("report")
	axle := fs.String("axle", "11.5t", "the axle the bridge must carry")
	vehicle := fs.String("vehicle", "", "a vehicle the bridge must carry instead of one axle")
	step := fs.Float64("step", 0.5, "move the axle this many metres at a time")
	markdown := fs.Bool("markdown", false, "write the report as Markdown")
	asJSON := fs.Bool("json", false, "write the report as JSON")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	if *markdown && *asJSON {
		return usagef("give --markdown or --json, not both")
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	v, err := vehicleOption(b, *axle, *vehicle)
	if err != nil {
		return err
	}
	rep, err := assess(b, v, *step)
	if err != nil {
		return err
	}
	switch {
	case *asJSON:
		if err := writeJSON(e, rep.json(b, v)); err != nil {
			return err
		}
	case *markdown:
		fmt.Fprint(e.stdout, rep.markdown())
	default:
		fmt.Fprint(e.stdout, rep.text())
	}
	if len(rep.wanting) > 0 {
		return errFindings
	}
	return nil
}

// findings is the report's content before it is written out in either form.
type findings struct {
	title   string
	lines   []string
	wanting []string
	notes   []string
	// the figures behind the lines, NaN where they were not worked out
	geometric, mexe, collapse, at, need float64
	overturning, sliding                float64
}

type reportJSON struct {
	Name      string   `json:"name"`
	Shape     string   `json:"shape"`
	Span      float64  `json:"span"`
	Rise      float64  `json:"rise"`
	Ring      float64  `json:"ring"`
	Vehicle   string   `json:"vehicle"`
	Weight    float64  `json:"vehicleTonnes"`
	Axle      float64  `json:"axleTonnes"`
	Geometric *float64 `json:"geometricFactor"`
	Mexe      *float64 `json:"mexeTonnes"`
	Collapse  *float64 `json:"collapseFactor"`
	At        *float64 `json:"collapseAt"`
	Required  *float64 `json:"collapseRequired"`
	Abutments *struct {
		Overturning *float64 `json:"overturning"`
		Sliding     *float64 `json:"sliding"`
	} `json:"abutments,omitempty"`
	Notes   []string `json:"notes"`
	Wanting []string `json:"foundWanting"`
}

func (f findings) json(b config.Bridge, v vehicles.Vehicle) reportJSON {
	out := reportJSON{
		Name: b.Name, Shape: b.Shape.Kind, Span: b.Shape.Span, Rise: b.Shape.Rise, Ring: b.Loads.Ring.Thickness,
		Vehicle: v.Name, Weight: v.Weight() / units.Gravity, Axle: v.Heaviest() / units.Gravity, Geometric: finite(f.geometric), Mexe: finite(f.mexe), Collapse: finite(f.collapse),
		At: finite(f.at), Required: finite(f.need), Notes: f.notes, Wanting: f.wanting,
	}
	if !math.IsNaN(f.overturning) {
		out.Abutments = &struct {
			Overturning *float64 `json:"overturning"`
			Sliding     *float64 `json:"sliding"`
		}{finite(f.overturning), finite(f.sliding)}
	}
	// an empty list reads better than null to whoever takes the report in
	if out.Notes == nil {
		out.Notes = []string{}
	}
	if out.Wanting == nil {
		out.Wanting = []string{}
	}
	return out
}

func (f *findings) say(format string, a ...any) { f.lines = append(f.lines, fmt.Sprintf(format, a...)) }
func (f *findings) want(format string, a ...any) {
	f.wanting = append(f.wanting, fmt.Sprintf(format, a...))
}

func (f findings) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n", f.title, strings.Repeat("=", len(f.title)))
	for _, l := range f.lines {
		b.WriteString(l + "\n")
	}
	if len(f.wanting) == 0 {
		b.WriteString("nothing found wanting\n")
		return b.String()
	}
	b.WriteString("found wanting:\n")
	for _, w := range f.wanting {
		fmt.Fprintf(&b, "  %s\n", w)
	}
	return b.String()
}

func (f findings) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", f.title)
	for _, l := range f.lines {
		fmt.Fprintf(&b, "- %s\n", l)
	}
	b.WriteString("\n## Found wanting\n\n")
	if len(f.wanting) == 0 {
		b.WriteString("Nothing.\n")
	}
	for _, w := range f.wanting {
		fmt.Fprintf(&b, "- %s\n", w)
	}
	return b.String()
}

// assess runs every check on the bridge for the given vehicle, one axle or many. MEXE
// rates the bridge by its axle load, so the vehicle's heaviest axle is held against it.
func assess(b config.Bridge, v vehicles.Vehicle, step float64) (findings, error) {
	load := v.Heaviest()
	nan := math.NaN()
	f := findings{title: b.Name, geometric: nan, mexe: nan, collapse: nan, at: nan, need: nan, overturning: nan, sliding: nan}
	s, r := b.Shape, b.Loads.Ring
	f.say("%s arch, %s span rising %s, ring %s (1 in %.0f)",
		s.Kind, units.Metres(s.Span), units.Metres(s.Rise), units.Millimetres(r.Thickness), 1/r.ThicknessRatio())
	if b.Skew > 0 {
		f.say("skewed %s; the ring is analysed on the square span", units.Degrees(b.Skew))
	}
	if b.MortarLoss > 0 {
		f.say("mortar lost %s deep at the soffit; the ring analysed is %s", units.Millimetres(b.MortarLoss), units.Millimetres(r.Thickness))
		if b.MortarLoss > r.Thickness/10 {
			f.want("%s of mortar lost needs repointing", units.Millimetres(b.MortarLoss))
		}
	}
	if in := b.Inspection; in != nil {
		f.say("%s", in.Summary())
		if in.Notes != "" {
			f.say("the inspector notes: %s", in.Notes)
		}
	}
	for _, note := range b.Loads.Warnings() {
		f.say("note: %s", note)
		f.notes = append(f.notes, note)
	}
	ring, err := ringLoads(b, nil, 1)
	if err != nil {
		return f, err
	}
	_, gf, err := ring.Safest()
	if err != nil {
		return f, err
	}
	f.geometric = gf
	f.say("dead load: geometric factor of safety %.2f", gf)
	if gf < 1 {
		f.say("the ring cannot stand under its own weight; nothing more is worth working out")
		f.want("no line of thrust fits in the ring under the dead load")
		return f, nil
	}
	if gf < 2 {
		f.want("a geometric factor of %.2f is below 2", gf)
	}
	if m, err := mexe.Assess(b.Mexe); err == nil {
		f.mexe = m.Modified
		f.say("MEXE: modified axle load %.1f t", m.Modified)
		if m.Modified*units.Gravity < load {
			f.want("MEXE allows %.1f t, less than %s", m.Modified, units.Tonnes(load))
		}
	} else {
		f.say("MEXE: %v", err)
	}
	mech, at, err := collapseOf(b, v, step)
	if err != nil {
		return f, err
	}
	need, _ := rating.Default.Required()
	f.collapse, f.at, f.need = mech.Factor, at, need
	if len(v.Axles) == 1 {
		f.say("collapse: a %s axle fails the ring %.2f times over, at %s", units.Tonnes(load), mech.Factor, units.Metres(at))
	} else {
		f.say("collapse: the %s of %s fails the ring %.2f times over, its front axle at %s", v.Name, units.Tonnes(v.Weight()), mech.Factor, units.Metres(at))
	}
	if mech.Factor < need {
		f.want("a collapse factor of %.2f is below the %.2f wanted", mech.Factor, need)
	}
	if b.Abutment != nil {
		mid, err := ring.Through(0.5, 0.5, 0.5)
		if err != nil {
			return f, err
		}
		c, err := b.Abutment.Stability(mid.H, mid.Left)
		if err != nil {
			return f, err
		}
		f.overturning, f.sliding = c.Overturning, c.Sliding
		f.say("abutments: overturning %s, sliding %s", ratio(c.Overturning), ratio(c.Sliding))
		if !c.Safe(*b.Abutment, 2, 1.5) {
			f.want("the abutments fall short under the dead load")
		}
	}
	return f, nil
}
