package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("ring", command{
		summary: "the shape and size of the arch, its ring and what it weighs",
		usage:   "springline ring [--voussoirs] <bridge.json>",
		run:     ringCommand,
	})
}

func ringCommand(e env, args []string) error {
	fs := flags("ring")
	list := fs.Bool("voussoirs", false, "list every voussoir")
	asCSV := fs.Bool("csv", false, "with --voussoirs, write the list as CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	s, r := b.Shape, b.Loads.Ring
	dead, err := b.Loads.Dead()
	if err != nil {
		return err
	}
	if *asCSV && !*list {
		return usagef("--csv goes with --voussoirs")
	}
	if *asCSV {
		rows := [][]string{{"voussoir", "centre x", "centre y", "area m2", "self kN/m", "with fill kN/m"}}
		for i, v := range b.Loads.Pieces() {
			rows = append(rows, []string{fmt.Sprint(i + 1), fmt.Sprintf("%.4f", v.Centroid.X), fmt.Sprintf("%.4f", v.Centroid.Y),
				fmt.Sprintf("%.5f", v.Area), fmt.Sprintf("%.3f", v.Area*r.UnitWeight), fmt.Sprintf("%.3f", dead[i].V)})
		}
		return writeCSV(e, rows)
	}
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "%s\n", b.Name)
	fmt.Fprintf(w, "shape\t%s\n", s.Kind)
	fmt.Fprintf(w, "span\t%s\n", units.Metres(s.Span))
	if b.Skew > 0 {
		fmt.Fprintf(w, "skew\t%s\t%s along the road\n", units.Degrees(b.Skew), units.Metres(b.SkewSpan()))
	}
	fmt.Fprintf(w, "rise\t%s\t1 in %.1f of the span\n", units.Metres(s.Rise), s.Span/s.Rise)
	if s.Radius > 0 && s.Kind != "catenary" {
		fmt.Fprintf(w, "radius\t%s\n", units.Metres(s.Radius))
	}
	fmt.Fprintf(w, "ring\t%s\t1 in %.0f of the span\n", units.Millimetres(r.Thickness), 1/r.ThicknessRatio())
	if b.MortarLoss > 0 {
		fmt.Fprintf(w, "mortar lost\t%s at the soffit\tthe ring above it is analysed\n", units.Millimetres(b.MortarLoss))
	}
	fmt.Fprintf(w, "barrel\t%s wide\n", units.Metres(r.Width))
	fmt.Fprintf(w, "masonry\t%s\t%.1f kN/m3\n", b.Masonry.Name, r.UnitWeight)
	fmt.Fprintf(w, "soffit\t%s long\n", units.Metres(s.Length()))
	fmt.Fprintf(w, "road\t%s above the springings\n", units.Metres(b.Loads.RoadLevel()))
	if b.Loads.Backing > 0 {
		fmt.Fprintf(w, "backing\tsolid to %s above the springings\t%.1f kN/m3\n", units.Metres(b.Loads.Backing), b.Loads.BackingWeight)
	}
	fmt.Fprintf(w, "ring weight\t%s\t%s\n", units.Kilonewtons(r.Weight()), units.Tonnes(r.Weight()))
	whole := loads.Total(dead) * r.Width
	fmt.Fprintf(w, "with fill\t%s\t%s\n", units.Kilonewtons(whole), units.Tonnes(whole))
	for _, note := range b.Loads.Warnings() {
		fmt.Fprintf(w, "note\t%s\n", note)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if !*list {
		return nil
	}
	fmt.Fprintln(e.stdout)
	w = tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "voussoir\tcentre x\tcentre y\tarea m2\tself kN/m\twith fill kN/m\t")
	for i, v := range b.Loads.Pieces() {
		fmt.Fprintf(w, "%d\t%.3f\t%.3f\t%.4f\t%.2f\t%.2f\t\n", i+1, v.Centroid.X, v.Centroid.Y, v.Area, v.Area*r.UnitWeight, dead[i].V)
	}
	return w.Flush()
}
