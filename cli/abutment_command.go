package cli

import (
	"fmt"
	"math"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("abutment", command{
		summary: "overturning, sliding and bearing of the abutments under the arch's thrust",
		usage:   "springline abutment [--line middle|least|most] [--axle X:LOAD]... [--overturn 2] [--slide 1.5] <bridge.json>",
		run:     abutmentCommand,
	})
}

func ratio(v float64) string {
	if math.IsInf(v, 1) {
		return "no load"
	}
	return fmt.Sprintf("%.2f", v)
}

func abutmentCommand(e env, args []string) error {
	fs := flags("abutment")
	which := fs.String("line", "most", "the thrust line to take: middle, least or most thrust")
	overturn := fs.Float64("overturn", 2, "the margin wanted against overturning")
	slide := fs.Float64("slide", 1.5, "the margin wanted against sliding")
	var axles axleFlags
	fs.Var(&axles, "axle", "an axle as POSITION:LOAD, which may be given more than once")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	if b.Abutment == nil {
		return fmt.Errorf("%s describes no abutment", path)
	}
	r, err := ringLoads(b, axles, 1)
	if err != nil {
		return err
	}
	var line thrust.Line
	switch *which {
	case "middle":
		line, err = r.Through(0.5, 0.5, 0.5)
	case "least", "most":
		var least, most thrust.Line
		least, most, err = r.Extremes()
		line = most
		if *which == "least" {
			line = least
		}
	default:
		return usagef("--line is middle, least or most, not %q", *which)
	}
	if err != nil {
		return err
	}
	a := *b.Abutment
	fmt.Fprintf(e.stdout, "%s: abutments %s high on a %s base\n", b.Name, units.Metres(a.Height), units.Metres(a.Base))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "springing\tthrust kN/m\treaction kN/m\toverturning\tsliding\toff centre\tpressure kPa\t")
	safe := true
	for _, side := range []struct {
		name string
		v    float64
	}{{"left", line.Left}, {"right", line.Right}} {
		c, err := a.Stability(line.H, side.v)
		if err != nil {
			return err
		}
		ok := c.Safe(a, *overturn, *slide)
		safe = safe && ok
		note := ""
		if !ok {
			note = "fails"
		}
		third := "within the middle third"
		if !c.MiddleThird {
			third = "outside the middle third"
		}
		fmt.Fprintf(w, "%s\t%.1f\t%.1f\t%s\t%s\t%s\t%.0f\t%s\n", side.name, line.H, side.v, ratio(c.Overturning), ratio(c.Sliding), third, c.Pressure, note)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if !safe {
		fmt.Fprintf(e.stdout, "wanted %.2f against overturning, %.2f against sliding and at most %.0f kPa\n", *overturn, *slide, a.Bearing)
		return errFindings
	}
	return nil
}
