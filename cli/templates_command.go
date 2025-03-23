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
		usage:   "springline templates [--course 0.6 m] [--csv] <bridge.json>",
		run:     templatesCommand,
	})
}

func templatesCommand(e env, args []string) error {
	fs := flags("templates")
	courseText := fs.String("course", "0.6 m", "length of each stone across the barrel")
	asCSV := fs.Bool("csv", false, "write CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	course, err := units.Parse(*courseText, units.Length)
	if err != nil || !(course > 0) {
		return usagef("--course expects a length such as 0.6 m, not %q", *courseText)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	ts := templates.For(b.Loads.Ring, b.Loads.Pieces())
	mm := func(v float64) string { return fmt.Sprintf("%.0f", v*1000) }
	deg := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	head := []string{"voussoir", "same as", "soffit mm", "back mm", "lower bed mm", "upper bed mm", "lower bevel", "upper bevel", "sweep mm", "block mm", "stone m3"}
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
	return nil
}
