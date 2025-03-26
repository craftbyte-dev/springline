package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/bricks"
	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("bricks", command{
		summary: "the ring set out in half-brick rings, with its joints and the bricks it takes",
		usage:   "springline bricks [--joint 3 mm] [--max-joint 15 mm] [--collar 10 mm] <bridge.json>",
		run:     bricksCommand,
	})
}

func bricksCommand(e env, args []string) error {
	fs := flags("bricks")
	joint := fs.String("joint", "3 mm", "the bed joint at the soffit of each ring")
	most := fs.String("max-joint", "15 mm", "the widest bed joint allowed at the back")
	collar := fs.String("collar", "10 mm", "the joint between rings")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	s := bricks.Default
	for _, o := range []struct {
		name, text string
		to         *float64
	}{{"joint", *joint, &s.Joint}, {"max-joint", *most, &s.MaxJoint}, {"collar", *collar, &s.Collar}} {
		v, err := units.Parse(o.text, units.Length)
		if err != nil {
			return usagef("--%s: %v", o.name, err)
		}
		*o.to = v
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	r := b.Loads.Ring
	cs, err := bricks.SetOut(r, s)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "%s: %d half-brick rings in %s\n", b.Name, len(cs), units.Millimetres(r.Thickness))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "ring\tbricks round\tsoffit joint mm\tback joint mm\t\t")
	wide := 0
	for _, c := range cs {
		note := ""
		if c.TooWide {
			note = "needs tapered bricks"
			wide++
		}
		fmt.Fprintf(w, "%d\t%d\t%.1f\t%.1f\t%s\t\n", c.Ring, c.Bricks, c.SoffitJoint*1000, c.BackJoint*1000, note)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	n, mortar := bricks.Count(r, cs, s)
	fmt.Fprintf(e.stdout, "%d bricks and %.2f m3 of mortar across the %s barrel\n", n, mortar, units.Metres(r.Width))
	if wide > 0 {
		return errFindings
	}
	return nil
}
