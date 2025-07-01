package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("loads", command{
		summary: "what bears on each voussoir: its own weight, the fill over it and any axles",
		usage:   "springline loads [--axle X:LOAD]... [--csv] <bridge.json>",
		run:     loadsCommand,
	})
}

func loadsCommand(e env, args []string) error {
	fs := flags("loads")
	var axles axleFlags
	fs.Var(&axles, "axle", "an axle as POSITION:LOAD, which may be given more than once")
	asCSV := fs.Bool("csv", false, "write CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	pieces := b.Loads.Pieces()
	dead, err := b.Loads.Dead()
	if err != nil {
		return err
	}
	live := make([]loads.Load, len(dead))
	if len(axles) > 0 {
		if live, err = b.Loads.Live(axles, b.EffectiveWidth); err != nil {
			return usagef("%v", err)
		}
	}
	r := b.Loads.Ring
	rows := [][]string{{"voussoir", "x m", "self kN/m", "fill kN/m", "live kN/m", "total kN/m"}}
	var self, fill, wheel float64
	for i, v := range pieces {
		own := v.Area * r.UnitWeight
		over := dead[i].V - own
		self, fill, wheel = self+own, fill+over, wheel+live[i].V
		rows = append(rows, []string{
			fmt.Sprint(i + 1), fmt.Sprintf("%.3f", dead[i].X), fmt.Sprintf("%.2f", own), fmt.Sprintf("%.2f", over),
			fmt.Sprintf("%.2f", live[i].V), fmt.Sprintf("%.2f", dead[i].V+live[i].V),
		})
	}
	if *asCSV {
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s, per metre of the barrel\n", b.Name)
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	for _, row := range rows {
		for _, c := range row {
			fmt.Fprintf(w, "%s\t", c)
		}
		fmt.Fprintln(w)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "the ring %s, the fill and road %s", units.Kilonewtons(self), units.Kilonewtons(fill))
	if len(axles) > 0 {
		fmt.Fprintf(e.stdout, ", the axles %s over a %s strip", units.Kilonewtons(wheel), units.Metres(b.EffectiveWidth))
	}
	fmt.Fprintln(e.stdout, ", each per metre")
	return nil
}
