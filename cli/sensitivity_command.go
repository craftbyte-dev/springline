package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("sensitivity", command{
		summary: "how the collapse factor moves when each uncertain input moves",
		usage:   "springline sensitivity [--by 20] [--axle LOAD] [--step 0.5] <bridge.json>",
		run:     sensitivityCommand,
	})
}

// knob is one input that may be wrong, and how to move it by a fraction.
type knob struct {
	name string
	move func(b loads.Bridge, by float64) loads.Bridge
}

var knobs = []knob{
	{"ring thickness", func(b loads.Bridge, by float64) loads.Bridge {
		// the road stays put: a thicker ring has less fill over it
		t := b.Ring.Thickness * (1 + by)
		b.FillAtCrown -= t - b.Ring.Thickness
		b.Ring.Thickness = t
		return b
	}},
	{"fill depth", func(b loads.Bridge, by float64) loads.Bridge { b.FillAtCrown *= 1 + by; return b }},
	{"fill weight", func(b loads.Bridge, by float64) loads.Bridge { b.FillWeight *= 1 + by; return b }},
	{"dispersal", func(b loads.Bridge, by float64) loads.Bridge { b.Dispersal *= 1 + by; return b }},
	{"masonry weight", func(b loads.Bridge, by float64) loads.Bridge { b.Ring.UnitWeight *= 1 + by; return b }},
}

func sensitivityCommand(e env, args []string) error {
	fs := flags("sensitivity")
	by := fs.Float64("by", 20, "move each input up and down by this many per cent")
	axle := fs.String("axle", "11.5t", "the axle to roll across")
	step := fs.Float64("step", 0.5, "move the axle this many metres at a time")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*by > 0 && *by < 100) || !(*step > 0) {
		return usagef("--by is a percentage between 0 and 100 and --step above nought")
	}
	v, err := vehicleOption(config.Bridge{}, *axle, "")
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	factor := func(lb loads.Bridge) (float64, error) {
		c := b
		c.Loads = lb
		m, _, err := collapseOf(c, v, *step)
		return m.Factor, err
	}
	base, err := factor(b.Loads)
	if err != nil {
		return err
	}
	f := *by / 100
	fmt.Fprintf(e.stdout, "%s: collapse factor %.2f under a %s\n", b.Name, base, vehicleName(v))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintf(w, "input\t%.0f%% less\t%.0f%% more\t\n", *by, *by)
	for _, k := range knobs {
		cells := []string{k.name}
		for _, d := range []float64{-f, f} {
			got, err := factor(k.move(b.Loads, d))
			if err != nil {
				cells = append(cells, "-")
				continue
			}
			cells = append(cells, fmt.Sprintf("%.2f (%+.0f%%)", got, 100*(got-base)/base))
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t\n", cells[0], cells[1], cells[2])
	}
	return w.Flush()
}

func vehicleName(v vehicles.Vehicle) string { return v.Name }
