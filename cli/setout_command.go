package cli

import (
	"encoding/csv"
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("setout", command{
		summary: "a setting out table of the soffit and back heights across the span",
		usage:   "springline setout [--step 0.5 m] [--csv] <bridge.json>",
		run:     setoutCommand,
	})
}

func setoutCommand(e env, args []string) error {
	fs := flags("setout")
	stepText := fs.String("step", "0.5 m", "distance between ordinates")
	asCSV := fs.Bool("csv", false, "write CSV in millimetres")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	step, err := units.Parse(*stepText, units.Length)
	if err != nil || !(step > 0) {
		return usagef("--step expects a length such as 0.5 m, not %q", *stepText)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	os := b.Loads.Ring.SetOut(step)
	if *asCSV {
		w := csv.NewWriter(e.stdout)
		_ = w.Write([]string{"x mm", "soffit mm", "back mm"})
		for _, o := range os {
			_ = w.Write([]string{fmt.Sprintf("%.0f", o.X*1000), fmt.Sprintf("%.0f", o.Soffit*1000), fmt.Sprintf("%.0f", o.Back*1000)})
		}
		w.Flush()
		return w.Error()
	}
	fmt.Fprintf(e.stdout, "%s: heights above the springing line\n", b.Name)
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "along\tsoffit\tback\t")
	for _, o := range os {
		fmt.Fprintf(tw, "%s\t%s\t%s\t\n", units.Metres(o.X), units.Metres(o.Soffit), units.Metres(o.Back))
	}
	return tw.Flush()
}
