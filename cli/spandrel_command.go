package cli

import (
	"fmt"
	"math"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/design"
	"github.com/craftbyte-dev/springline/spandrel"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("spandrel", command{
		summary: "the spandrel walls against overturning and sliding under the fill's push",
		usage:   "springline spandrel [--thickness 600 mm] [--surcharge 10 kPa] [--wanted 2] [--sliding 1.5] [--csv] <bridge.json>",
		run:     spandrelCommand,
	})
}

func spandrelCommand(e env, args []string) error {
	fs := flags("spandrel")
	thick := fs.String("thickness", "600 mm", "thickness of the spandrel walls")
	surcharge := fs.String("surcharge", "10 kPa", "pressure of traffic on the road")
	wanted := fs.Float64("wanted", 2, "the margin wanted against overturning")
	slidingWanted := fs.Float64("sliding", 1.5, "the margin wanted against sliding")
	asCSV := fs.Bool("csv", false, "write the sections as CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	t, err := units.Parse(*thick, units.Length)
	if err != nil {
		return usagef("--thickness: %v", err)
	}
	q, err := units.Parse(*surcharge, units.Pressure)
	if err != nil {
		return usagef("--surcharge: %v", err)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	wall := spandrel.Wall{
		Thickness: t, UnitWeight: b.Loads.Ring.UnitWeight, Fill: b.Loads.FillWeight,
		Friction: b.Fill.Friction, Surcharge: q, Base: math.Tan(units.Radians(b.Masonry.Friction)),
	}
	road := b.Loads.RoadLevel()
	const n = 8
	var xs, depths []float64
	for i := 0; i <= n; i++ {
		u := float64(i) / (2 * n) // from the springing to the crown
		p := b.Shape.Extrados(u, b.Loads.Ring.Thickness)
		xs = append(xs, p.X)
		depths = append(depths, math.Max(0, road-p.Y))
	}
	ss, err := wall.Along(xs, depths)
	if err != nil {
		return err
	}
	if *asCSV {
		rows := [][]string{{"at m", "wall high m", "push kN/m", "overturning", "sliding"}}
		for _, s := range ss {
			rows = append(rows, []string{fmt.Sprintf("%.3f", s.X), fmt.Sprintf("%.3f", s.Height), fmt.Sprintf("%.2f", s.Push), ratio(s.Overturning), ratio(s.Sliding)})
		}
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s: spandrel walls %s thick, fill pushing at %.2f of its weight\n", b.Name, units.Millimetres(t), spandrel.Active(wall.Friction))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "at\twall high\tpush kN/m\toverturning\tsliding\t")
	for _, s := range ss {
		fmt.Fprintf(w, "%s\t%s\t%.1f\t%s\t%s\t\n", units.Metres(s.X), units.Metres(s.Height), s.Push, ratio(s.Overturning), ratio(s.Sliding))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if !(*wanted > 0) || !(*slidingWanted > 0) {
		return usagef("--wanted and --sliding are margins above nought")
	}
	need, governs, err := wall.NeededAlong(depths, *wanted, *slidingWanted)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "for %.2f against overturning and %.2f against sliding the walls want %s, built %s, where they stand %s high\n",
		*wanted, *slidingWanted, units.Millimetres(need), units.Millimetres(design.RoundUp(need, 0.025)), units.Metres(governs))
	worst := spandrel.Worst(ss)
	if worst.Overturning < *wanted {
		fmt.Fprintf(e.stdout, "the wall %s high at %s has only %.2f against overturning\n", units.Metres(worst.Height), units.Metres(worst.X), worst.Overturning)
		return errFindings
	}
	return nil
}
