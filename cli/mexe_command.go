package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("mexe", command{
		summary: "the MEXE assessment: provisional and modified axle loads with every factor",
		usage:   "springline mexe [--required TONNES] <bridge.json>",
		run:     mexeCommand,
	})
}

func mexeCommand(e env, args []string) error {
	fs := flags("mexe")
	required := fs.Float64("required", 0, "the axle load in tonnes the bridge must carry")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	r, err := mexe.Assess(b.Mexe)
	if err != nil {
		return err
	}
	a := b.Mexe
	fmt.Fprintf(e.stdout, "%s\n", b.Name)
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "span, ring, fill\t%s, %s, %s\n", units.Metres(a.Span), units.Millimetres(a.Ring), units.Millimetres(a.Fill))
	if b.Skew > 15 {
		fmt.Fprintf(w, "skew\t%s\tthe span is taken along the road, %s square\n", units.Degrees(b.Skew), units.Metres(b.Shape.Span))
	} else if b.Skew > 0 {
		fmt.Fprintf(w, "skew\t%s\tslight enough to take the square span\n", units.Degrees(b.Skew))
	}
	fmt.Fprintf(w, "rise at crown and quarter\t%s, %s\n", units.Metres(a.RiseCrown), units.Metres(a.RiseQuarter))
	fmt.Fprintf(w, "provisional axle load\t%.1f t\n", r.Provisional)
	fmt.Fprintf(w, "span and rise factor\t%.2f\n", r.SpanRise)
	fmt.Fprintf(w, "profile factor\t%.2f\n", r.Profile)
	fmt.Fprintf(w, "material factor\t%.2f\tbarrel %.2f, fill %.2f\n", r.Material, a.Barrel, a.FillFactor)
	fmt.Fprintf(w, "joint factor\t%.2f\t%s mortar\n", r.Joint, a.Joints.Mortar)
	fmt.Fprintf(w, "condition factor\t%.2f\n", r.Condition)
	fmt.Fprintf(w, "modified axle load\t%.1f t\n", r.Modified)
	if err := w.Flush(); err != nil {
		return err
	}
	if *required > 0 && r.Modified < *required {
		fmt.Fprintf(e.stdout, "below the %.1f t required\n", *required)
		return errFindings
	}
	return nil
}
