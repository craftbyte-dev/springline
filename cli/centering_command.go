package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/centering"
	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("centering", command{
		summary: "what the centering carries as the ring is laid, voussoir by voussoir",
		usage:   "springline centering [--friction 30] [--ribs SPACING] <bridge.json>",
		run:     centeringCommand,
	})
}

func centeringCommand(e env, args []string) error {
	fs := flags("centering")
	friction := fs.Float64("friction", 30, "angle of friction on a bed of wet mortar, degrees")
	ribs := fs.String("ribs", "1.2 m", "spacing of the centering's ribs across the barrel")
	asCSV := fs.Bool("csv", false, "write the voussoirs as CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	spacing, err := units.Parse(*ribs, units.Length)
	if err != nil || !(spacing > 0) {
		return usagef("--ribs expects a spacing such as 1.2 m, not %q", *ribs)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	r := b.Loads.Ring
	ps, err := centering.Loads(r, b.Loads.Pieces(), *friction)
	if err != nil {
		return usagef("%v", err)
	}
	if *asCSV {
		rows := [][]string{{"voussoir", "bed degrees", "weight kN/m", "on centering kN/m", "vertical kN/m"}}
		for _, p := range ps {
			rows = append(rows, []string{fmt.Sprint(p.Index + 1), fmt.Sprintf("%.2f", p.Slope), fmt.Sprintf("%.3f", p.Weight), fmt.Sprintf("%.3f", p.Load), fmt.Sprintf("%.3f", p.Vertical)})
		}
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s: ring of %s on a %s span, beds slide above %s\n", b.Name, units.Millimetres(r.Thickness), units.Metres(b.Shape.Span), units.Degrees(*friction))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "voussoir\tbed\tweight kN/m\ton centering kN/m\tvertical kN/m\t")
	for _, p := range ps {
		fmt.Fprintf(w, "%d\t%s\t%.2f\t%.2f\t%.2f\t\n", p.Index+1, units.Degrees(p.Slope), p.Weight, p.Load, p.Vertical)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	s := centering.Sum(ps)
	fmt.Fprintf(e.stdout, "%d voussoirs at each springing stand on their beds\n", s.Free)
	fmt.Fprintf(e.stdout, "the centering carries %.0f%% of the ring, %s/m down on its supports\n", 100*s.Load/s.Weight, units.Kilonewtons(s.Vertical))
	fmt.Fprintf(e.stdout, "ribs at %s carry %s each\n", units.Metres(spacing), units.Kilonewtons(centering.PerRib(s, spacing)))
	return nil
}
