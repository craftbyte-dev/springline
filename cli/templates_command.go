package cli

import (
	"encoding/csv"
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/templates"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("templates", command{
		summary: "the mason's cutting templates for each voussoir and the stone to win",
		usage:   "springline templates [--course 0.6 m] [--crane 2t] [--csv] <bridge.json>",
		run:     templatesCommand,
	})
}

func templatesCommand(e env, args []string) error {
	fs := flags("templates")
	courseText := fs.String("course", "0.6 m", "length of each stone across the barrel")
	asCSV := fs.Bool("csv", false, "write CSV")
	craneText := fs.String("crane", "", "the heaviest stone the lifting gear may take, such as 2t")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	course, err := units.Parse(*courseText, units.Length)
	if err != nil || !(course > 0) {
		return usagef("--course expects a length such as 0.6 m, not %q", *courseText)
	}
	crane := 0.0
	if *craneText != "" {
		crane, err = units.Parse(*craneText, units.Force)
		if err != nil || !(crane > 0) {
			return usagef("--crane expects a load such as 2t, not %q", *craneText)
		}
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	ring, vs := b.Loads.Ring, b.Loads.Pieces()
	ts := templates.For(ring, vs)
	kg := func(kn float64) string { return fmt.Sprintf("%.0f", kn/units.Gravity*1000) }
	mm := func(v float64) string { return fmt.Sprintf("%.0f", v*1000) }
	deg := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	head := []string{"voussoir", "same as", "soffit mm", "back mm", "lower bed mm", "upper bed mm", "lower bevel", "upper bevel", "sweep mm", "block mm", "stone m3", "lift kg"}
	rows := make([][]string, len(ts))
	total := 0.0
	for i, tp := range ts {
		stone := templates.Stone(tp, course)
		total += stone
		same := ""
		if tp.Pair < tp.Index {
			same = fmt.Sprint(tp.Pair + 1)
		}
		rows[i] = []string{
			fmt.Sprint(i + 1), same, mm(tp.Soffit), mm(tp.Back), mm(tp.Lower), mm(tp.Upper),
			deg(tp.LowerAngle), deg(tp.UpperAngle), mm(tp.Sweep), mm(tp.BlockLength) + " x " + mm(tp.BlockHeight), fmt.Sprintf("%.3f", stone),
			kg(templates.Lift(vs[i], course, ring.UnitWeight)),
		}
	}
	if *asCSV {
		w := csv.NewWriter(e.stdout)
		if err := w.Write(head); err != nil {
			return err
		}
		if err := w.WriteAll(rows); err != nil {
			return err
		}
		return nil
	}
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	for _, row := range append([][]string{head}, rows...) {
		for _, c := range row {
			fmt.Fprintf(tw, "%s\t", c)
		}
		fmt.Fprintln(tw)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	perRing := total * b.Loads.Ring.Width / course
	fmt.Fprintf(e.stdout, "%d templates for %d voussoirs; %.2f m3 of stone across the %s barrel\n",
		templates.Distinct(ts), len(ts), perRing, units.Metres(b.Loads.Ring.Width))
	n, last := templates.Courses(ring.Width, course)
	if last < course {
		fmt.Fprintf(e.stdout, "%d stones across the barrel, the closing one %s long\n", n, units.Millimetres(last))
	} else {
		fmt.Fprintf(e.stdout, "%d stones across the barrel\n", n)
	}
	heaviest := 0
	for i := range vs {
		if templates.Lift(vs[i], course, ring.UnitWeight) > templates.Lift(vs[heaviest], course, ring.UnitWeight) {
			heaviest = i
		}
	}
	fmt.Fprintf(e.stdout, "the heaviest stone, voussoir %d, weighs %s kg\n", heaviest+1, kg(templates.Lift(vs[heaviest], course, ring.UnitWeight)))
	if crane == 0 {
		return nil
	}
	heavy := templates.Heavy(ts, vs, course, ring.UnitWeight, crane)
	if len(heavy) == 0 {
		return nil
	}
	fmt.Fprintf(e.stdout, "too heavy for a %s lift:", units.Tonnes(crane))
	for _, i := range heavy {
		fmt.Fprintf(e.stdout, " %d", i+1)
	}
	fmt.Fprintln(e.stdout, "; shorten the course or split the stones")
	return errFindings
}
