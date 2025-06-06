package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/design"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/rating"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("design", command{
		summary: "the thinnest ring that carries a vehicle with the factors wanted",
		usage:   "springline design [--axle LOAD | --vehicle NAME] [--round 25 mm] [--step 0.5] <bridge.json>",
		run:     designCommand,
	})
}

func designCommand(e env, args []string) error {
	fs := flags("design")
	axle := fs.String("axle", "11.5t", "a single axle to carry")
	vehicle := fs.String("vehicle", "", "a vehicle to carry instead")
	round := fs.String("round", "25 mm", "round the thickness up to a multiple of this")
	step := fs.Float64("step", 0.5, "move the load this many metres at a time")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	inc, err := units.Parse(*round, units.Length)
	if err != nil {
		return usagef("--round: %v", err)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	v, err := vehicleOption(b, *axle, *vehicle)
	if err != nil {
		return err
	}
	need, _ := rating.Default.Required()
	factor := func(trial loads.Bridge) (float64, error) {
		c := b
		c.Loads = trial
		m, _, err := collapseOf(c, v, *step)
		return m.Factor, err
	}
	span := b.Shape.Span
	// as thick as the road and its surfacing allow
	most := b.Loads.Ring.Thickness + b.Loads.FillAtCrown - b.Loads.Surfacing
	th, f, err := design.Thinnest(b.Loads, need, span/100, most, 0.005, factor)
	if err != nil {
		return err
	}
	built := design.RoundUp(th, inc)
	fmt.Fprintf(e.stdout, "%s: to carry a %s of %s with a factor of %.2f\n", b.Name, v.Name, units.Tonnes(v.Weight()), need)
	fmt.Fprintf(e.stdout, "the thinnest ring is %s, so build %s (collapse factor %.2f at the thinnest)\n", units.Millimetres(th), units.Millimetres(built), f)
	if b.Shape.Radius > 0 && b.Shape.Kind != "catenary" {
		fmt.Fprintf(e.stdout, "Rankine's rule for a %s radius gives %s\n", units.Metres(b.Shape.Radius), units.Millimetres(design.Rankine(b.Shape.Radius)))
	}
	fmt.Fprintf(e.stdout, "the ring as drawn is %s\n", units.Millimetres(b.Loads.Ring.Thickness))
	return nil
}
