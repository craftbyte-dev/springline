package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/rating"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("strengthen", command{
		summary: "what a concrete saddle cast over the ring would do for it",
		usage:   "springline strengthen --saddle 200 mm [--concrete 24 kN/m3] [--axle 11.5t | --vehicle NAME] [--step 0.5] <bridge.json>",
		run:     strengthenCommand,
	})
}

func strengthenCommand(e env, args []string) error {
	fs := flags("strengthen")
	saddleText := fs.String("saddle", "", "the thickness of the saddle over the back of the ring")
	concreteText := fs.String("concrete", "24 kN/m3", "the unit weight of the saddle's concrete")
	axle := fs.String("axle", "11.5t", "a single axle to carry")
	vehicle := fs.String("vehicle", "", "a vehicle to carry instead")
	step := fs.Float64("step", 0.5, "move the load this many metres at a time")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *saddleText == "" {
		return usagef("give --saddle, the thickness of concrete to cast over the ring")
	}
	depth, err := units.Parse(*saddleText, units.Length)
	if err != nil {
		return usagef("--saddle: %v", err)
	}
	concrete, err := units.Parse(*concreteText, units.UnitWeight)
	if err != nil {
		return usagef("--concrete: %v", err)
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	v, err := vehicleOption(b, *axle, *vehicle)
	if err != nil {
		return err
	}
	after := b
	if after.Loads, err = b.Loads.Saddle(depth, concrete); err != nil {
		return usagef("%v", err)
	}
	need, _ := rating.Default.Required()
	type result struct {
		geometric, collapse float64
		stands              bool
	}
	measure := func(c config.Bridge) (result, error) {
		ring, err := ringLoads(c, nil, 1)
		if err != nil {
			return result{}, err
		}
		_, gf, err := ring.Safest()
		if err != nil {
			return result{}, err
		}
		if gf < 1 {
			return result{geometric: gf}, nil
		}
		m, _, err := collapseOf(c, v, *step)
		if err != nil {
			return result{}, err
		}
		return result{geometric: gf, collapse: m.Factor, stands: true}, nil
	}
	was, err := measure(b)
	if err != nil {
		return err
	}
	now, err := measure(after)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "%s with a %s concrete saddle, under a %s of %s\n", b.Name, units.Millimetres(depth), v.Name, units.Tonnes(v.Weight()))
	row := func(name string, c config.Bridge, r result) {
		collapse := "cannot stand"
		if r.stands {
			collapse = fmt.Sprintf("%.2f", r.collapse)
		}
		fmt.Fprintf(e.stdout, "  %-6s ring %s, fill over the crown %s, geometric factor %.2f, collapse factor %s\n",
			name, units.Millimetres(c.Loads.Ring.Thickness), units.Millimetres(c.Loads.FillAtCrown), r.geometric, collapse)
	}
	row("now", b, was)
	row("after", after, now)
	if !now.stands || now.collapse < need {
		fmt.Fprintf(e.stdout, "the saddle leaves the ring below the %.2f wanted\n", need)
		return errFindings
	}
	if was.stands && was.collapse >= need {
		fmt.Fprintf(e.stdout, "the ring reaches the %.2f wanted without it\n", need)
		return nil
	}
	fmt.Fprintf(e.stdout, "the saddle brings the ring up to the %.2f wanted\n", need)
	return nil
}
