package cli

import (
	"fmt"
	"math"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/material"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("thrust", command{
		summary: "the line of thrust under the dead load and any axles, joint by joint",
		usage:   "springline thrust [--through LEFT,CROWN,RIGHT | --safest] [--axle X:LOAD]... [--factor F] <bridge.json>",
		run:     thrustCommand,
	})
}

// ringLoads is the analysis ring with the dead load and any axles, these times factor.
func ringLoads(b config.Bridge, axles []loads.Axle, factor float64) (thrust.Ring, error) {
	dead, err := b.Loads.Dead()
	if err != nil {
		return thrust.Ring{}, err
	}
	total := dead
	if len(axles) > 0 {
		live, err := b.Loads.Live(axles, b.EffectiveWidth)
		if err != nil {
			return thrust.Ring{}, err
		}
		total = loads.Add(dead, live, factor)
	}
	return thrust.FromBridge(b.Loads.Ring, b.Loads.Pieces(), total), nil
}

func thrustCommand(e env, args []string) error {
	fs := flags("thrust")
	through := fs.String("through", "0.5,0.5,0.5", "fractions across the left springing, crown and right springing")
	safest := fs.Bool("safest", false, "the line keeping closest to the middle of the ring")
	asJSON := fs.Bool("json", false, "write the line as JSON")
	asCSV := fs.Bool("csv", false, "write the joints as CSV")
	strengthFactor := fs.Float64("strength-factor", 3, "divide the masonry's crushing strength by this")
	factor := fs.Float64("factor", 1, "multiply the axle loads by this")
	var axles axleFlags
	fs.Var(&axles, "axle", "an axle as POSITION:LOAD, which may be given more than once")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, err := fractions(*through)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	r, err := ringLoads(b, axles, *factor)
	if err != nil {
		return err
	}
	var line thrust.Line
	var gf float64
	if *safest {
		line, gf, err = r.Safest()
	} else {
		line, err = r.Through(f[0], f[1], f[2])
	}
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(e, thrustJSON(b.Name, line, r, gf))
	}
	if *asCSV {
		rows := [][]string{{"joint", "fraction", "x", "y", "force kN/m", "normal kN/m", "shear kN/m"}}
		for _, c := range line.Crossings {
			rows = append(rows, []string{
				fmt.Sprint(c.Joint), fmt.Sprintf("%.4f", c.Fraction), fmt.Sprintf("%.4f", c.At.X), fmt.Sprintf("%.4f", c.At.Y),
				fmt.Sprintf("%.3f", c.Force), fmt.Sprintf("%.3f", c.Normal), fmt.Sprintf("%.3f", c.Shear),
			})
		}
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s\n", b.Name)
	fmt.Fprintf(e.stdout, "horizontal thrust %s/m, reactions %s/m and %s/m\n",
		units.Kilonewtons(line.H), units.Kilonewtons(line.Left), units.Kilonewtons(line.Right))
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "joint\tacross\toff centre mm\tthrust kN/m\tmean kPa\tpeak kPa\t\t")
	if !(*strengthFactor >= 1) {
		return usagef("--strength-factor must be at least 1")
	}
	allowed := b.Masonry.Strength / *strengthFactor
	outside, outsideThird, crushing := 0, 0, 0
	for i, c := range line.Crossings {
		depth := r.Joints[i].Depth()
		ecc := (c.Fraction - 0.5) * depth
		mean, peak := material.Stress(c.Normal, depth, ecc)
		note := ""
		switch {
		case math.IsNaN(c.Fraction) || c.Fraction < 0 || c.Fraction > 1:
			note = "outside the ring"
			outside++
		case peak > allowed:
			note = "crushing"
			crushing++
		case c.Fraction < 1.0/3 || c.Fraction > 2.0/3:
			note = "outside the middle third"
			outsideThird++
		}
		fmt.Fprintf(w, "%d\t%.2f\t%s\t%.1f\t%.0f\t%.0f\t%s\t\n", i, c.Fraction, whole(ecc*1000), c.Force, mean, peak, note)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if *safest {
		fmt.Fprintf(e.stdout, "geometric factor of safety %.2f\n", gf)
	}
	switch {
	case outside > 0:
		fmt.Fprintf(e.stdout, "the line leaves the ring at %d joints\n", outside)
		return errFindings
	case crushing > 0:
		fmt.Fprintf(e.stdout, "the masonry is stressed past %.0f kPa at %d joints\n", allowed, crushing)
		return errFindings
	case outsideThird > 0:
		fmt.Fprintf(e.stdout, "inside the ring; outside the middle third at %d joints\n", outsideThird)
	default:
		fmt.Fprintln(e.stdout, "inside the middle third at every joint")
	}
	return nil
}
