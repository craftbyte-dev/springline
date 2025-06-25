package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/survey"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("cracks", command{
		summary: "which cause best explains the cracks found on an inspection",
		usage:   "springline cracks [--crack 2.1:soffit ...] [--tolerance 0.5 m] [--axle 11.5t] <bridge.json>",
		run:     cracksCommand,
	})
}

type crackFlags []survey.Crack

func (c *crackFlags) String() string { return fmt.Sprint(*c) }

func (c *crackFlags) Set(text string) error {
	k, err := survey.ParseCrack(text, func(s string) (float64, error) { return units.Parse(s, units.Length) })
	if err != nil {
		return err
	}
	*c = append(*c, k)
	return nil
}

func cracksCommand(e env, args []string) error {
	fs := flags("cracks")
	var found crackFlags
	fs.Var(&found, "crack", "a crack found, as POSITION:FACE, which may be given more than once")
	tolText := fs.String("tolerance", "", "how far a crack may be from one a cause opens, a tenth of the span if left")
	axle := fs.String("axle", "11.5t", "the axle whose collapse is one of the causes")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	// the cracks of the last inspection, and any found since
	if b.Inspection != nil {
		found = append(append(crackFlags(nil), b.Inspection.Cracks...), found...)
	}
	if len(found) == 0 {
		return usagef("give the cracks found with --crack, such as --crack 2.1:soffit, or record them in the bridge file")
	}
	tolerance := b.Shape.Span / 10
	if *tolText != "" {
		if tolerance, err = units.Parse(*tolText, units.Length); err != nil || !(tolerance > 0) {
			return usagef("--tolerance expects a length such as 0.5 m, not %q", *tolText)
		}
	}
	v, err := vehicleOption(b, *axle, "")
	if err != nil {
		return err
	}
	ring, err := ringLoads(b, nil, 1)
	if err != nil {
		return err
	}
	least, most, err := ring.Extremes()
	if err != nil {
		return err
	}
	// a hinge on the back of the ring opens a crack in the soffit, and the other way about
	fromLine := func(cause string, l thrust.Line) survey.Pattern {
		p := survey.Pattern{Cause: cause}
		for _, t := range l.Touches(0.05) {
			j := ring.Joints[t.Joint]
			at := j.Inner
			if t.Outer {
				at = j.Outer
			}
			p.Cracks = append(p.Cracks, survey.Crack{X: at.X, Soffit: t.Outer})
		}
		return p
	}
	patterns := []survey.Pattern{fromLine("the abutments spreading apart", least), fromLine("the abutments pushed together", most)}
	if m, _, err := collapseOf(b, v, 0.25); err == nil {
		p := survey.Pattern{Cause: fmt.Sprintf("an axle of %s failing the ring", units.Tonnes(v.Weight()))}
		for _, h := range m.Hinges {
			p.Cracks = append(p.Cracks, survey.Crack{X: h.At.X, Soffit: h.Outer})
		}
		patterns = append(patterns, p)
	}
	fits, err := survey.Best(found, patterns, tolerance)
	if err != nil {
		return err
	}
	list := func(cs []survey.Crack) string {
		parts := make([]string, len(cs))
		for i, c := range cs {
			parts[i] = c.String()
		}
		return strings.Join(parts, ", ")
	}
	fmt.Fprintf(e.stdout, "%s: %d cracks found, matched within %s\n", b.Name, len(found), units.Metres(tolerance))
	if b.Inspection != nil {
		fmt.Fprintf(e.stdout, "%s\n", b.Inspection.Summary())
	}
	for _, f := range fits {
		fmt.Fprintf(e.stdout, "%s: explains %d of %d\n", f.Pattern.Cause, len(f.Explained), len(found))
		if len(f.Missing) > 0 {
			fmt.Fprintf(e.stdout, "  would also crack %s\n", list(f.Missing))
		}
	}
	best := fits[0]
	if len(best.Explained) == 0 {
		fmt.Fprintln(e.stdout, "no cause here explains the cracks; look for settlement, frost or a ring coming apart")
		return errFindings
	}
	fmt.Fprintf(e.stdout, "the likeliest cause is %s\n", best.Pattern.Cause)
	if len(best.Unexplained) > 0 {
		fmt.Fprintf(e.stdout, "left unexplained: %s\n", list(best.Unexplained))
	}
	return nil
}
