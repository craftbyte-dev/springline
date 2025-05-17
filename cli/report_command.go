package cli

import (
	"fmt"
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
		usage:   "springline report [--axle 11.5t] [--step 0.5] <bridge.json>",
		run:     reportCommand,
	})
}

func reportCommand(e env, args []string) error {
	fs := flags("report")
	axle := fs.String("axle", "11.5t", "the axle the bridge must carry")
	step := fs.Float64("step", 0.5, "move the axle this many metres at a time")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	load, err := units.Parse(*axle, units.Force)
	if err != nil {
		return usagef("--axle: %v", err)
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	var wanting []string
	s, r := b.Shape, b.Loads.Ring
	fmt.Fprintf(e.stdout, "%s\n%s\n", b.Name, strings.Repeat("=", len(b.Name)))
	fmt.Fprintf(e.stdout, "%s arch, %s span rising %s, ring %s (1 in %.0f)\n",
		s.Kind, units.Metres(s.Span), units.Metres(s.Rise), units.Millimetres(r.Thickness), 1/r.ThicknessRatio())
	if b.Skew > 0 {
		fmt.Fprintf(e.stdout, "skewed %s; the ring is analysed on the square span\n", units.Degrees(b.Skew))
	}
	if b.MortarLoss > 0 {
		fmt.Fprintf(e.stdout, "mortar lost %s deep at the soffit; the ring analysed is %s\n",
			units.Millimetres(b.MortarLoss), units.Millimetres(r.Thickness))
		if b.MortarLoss > r.Thickness/10 {
			wanting = append(wanting, fmt.Sprintf("%s of mortar lost needs repointing", units.Millimetres(b.MortarLoss)))
		}
	}

	ring, err := ringLoads(b, nil, 1)
	if err != nil {
		return err
	}
	_, gf, err := ring.Safest()
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "dead load: geometric factor of safety %.2f\n", gf)
	if gf < 1 {
		fmt.Fprintln(e.stdout, "the ring cannot stand under its own weight; nothing more is worth working out")
		fmt.Fprintln(e.stdout, "found wanting:\n  no line of thrust fits in the ring under the dead load")
		return errFindings
	}
	if gf < 2 {
		wanting = append(wanting, fmt.Sprintf("a geometric factor of %.2f is below 2", gf))
	}

	m, err := mexe.Assess(b.Mexe)
	if err == nil {
		fmt.Fprintf(e.stdout, "MEXE: modified axle load %.1f t\n", m.Modified)
		if m.Modified*units.Gravity < load {
			wanting = append(wanting, fmt.Sprintf("MEXE allows %.1f t, less than %s", m.Modified, units.Tonnes(load)))
		}
	} else {
		fmt.Fprintf(e.stdout, "MEXE: %v\n", err)
	}

	mech, at, err := collapseOf(b, vehicles.Single(load), *step)
	if err != nil {
		return err
	}
	need, _ := rating.Default.Required()
	fmt.Fprintf(e.stdout, "collapse: a %s axle fails the ring %.2f times over, at %s\n", units.Tonnes(load), mech.Factor, units.Metres(at))
	if mech.Factor < need {
		wanting = append(wanting, fmt.Sprintf("a collapse factor of %.2f is below the %.2f wanted", mech.Factor, need))
	}

	if b.Abutment != nil {
		most, err := ring.Through(0.5, 0.5, 0.5)
		if err != nil {
			return err
		}
		c, err := b.Abutment.Stability(most.H, most.Left)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "abutments: overturning %s, sliding %s\n", ratio(c.Overturning), ratio(c.Sliding))
		if !c.Safe(*b.Abutment, 2, 1.5) {
			wanting = append(wanting, "the abutments fall short under the dead load")
		}
	}
	if len(wanting) == 0 {
		fmt.Fprintln(e.stdout, "nothing found wanting")
		return nil
	}
	fmt.Fprintln(e.stdout, "found wanting:")
	for _, w := range wanting {
		fmt.Fprintf(e.stdout, "  %s\n", w)
	}
	return errFindings
}
