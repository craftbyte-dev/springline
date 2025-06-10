package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("influence", command{
		summary: "the collapse factor at every place along the span, to see where a load hurts most",
		usage:   "springline influence [--axle 11.5t | --vehicle NAME] [--step 0.5] [--csv] <bridge.json>",
		run:     influenceCommand,
	})
}

func influenceCommand(e env, args []string) error {
	fs := flags("influence")
	axle := fs.String("axle", "11.5t", "a single axle of this load")
	vehicle := fs.String("vehicle", "", "a vehicle by name instead")
	step := fs.Float64("step", 0.5, "move the load this many metres at a time")
	asCSV := fs.Bool("csv", false, "write CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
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
	if err := standsAlone(e, b); err != nil {
		return err
	}
	dead, err := b.Loads.Dead()
	if err != nil {
		return err
	}
	ring := thrust.FromBridge(b.Loads.Ring, b.Loads.Pieces(), dead)
	span := b.Shape.Span
	ps, err := mechanism.Each(ring.Joints, dead, v.Positions(span, *step), func(x float64) ([]loads.Load, error) {
		return b.Loads.Live(v.At(x, span), b.EffectiveWidth)
	})
	if err != nil {
		return err
	}
	least, ok := mechanism.Least(ps)
	if !ok {
		return fmt.Errorf("no position of the %s fails the ring", v.Name)
	}
	hinges := func(m mechanism.Mechanism) string {
		js := make([]string, len(m.Hinges))
		for i, h := range m.Hinges {
			js[i] = fmt.Sprint(h.Joint)
		}
		return strings.Join(js, " ")
	}
	if *asCSV {
		rows := [][]string{{"front axle m", "collapse factor", "hinge joints"}}
		for _, p := range ps {
			if p.OK {
				rows = append(rows, []string{fmt.Sprintf("%.3f", p.X), fmt.Sprintf("%.4f", p.Mechanism.Factor), hinges(p.Mechanism)})
			}
		}
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s under a %s of %s\n", b.Name, v.Name, units.Tonnes(v.Weight()))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "front axle\tfactor\thinges\t")
	const bar = 30
	for _, p := range ps {
		if !p.OK {
			continue
		}
		// the bar is longer the nearer the load comes to failing the ring
		n := int(float64(bar)*least.Mechanism.Factor/p.Mechanism.Factor + 0.5)
		mark := ""
		if p.X == least.X {
			mark = " least"
		}
		fmt.Fprintf(w, "%s\t%.2f\t%s\t%s%s\n", units.Metres(p.X), p.Mechanism.Factor, hinges(p.Mechanism), strings.Repeat("#", n), mark)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "the least factor, %.2f, is with the front axle %s from the left springing\n", least.Mechanism.Factor, units.Metres(least.X))
	return nil
}
