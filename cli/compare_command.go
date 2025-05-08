package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/rating"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("compare", command{
		summary: "the axle the MEXE method allows beside the one the mechanism analysis allows",
		usage:   "springline compare [--step 0.5] <bridge.json>",
		run:     compareCommand,
	})
}

// allowedAxle is the axle in kN the mechanism analysis allows: the collapse load of a
// unit axle divided by the factors wanted.
func allowedAxle(b config.Bridge, step float64) (float64, error) {
	unit := units.Gravity // a one tonne axle; the analysis scales with it
	m, _, err := collapseOf(b, vehicles.Single(unit), step)
	if err != nil {
		return 0, err
	}
	need, _ := rating.Default.Required()
	return m.Factor * unit / need, nil
}

func compareCommand(e env, args []string) error {
	fs := flags("compare")
	step := fs.Float64("step", 0.5, "move the axle this many metres at a time")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	m, err := mexe.Assess(b.Mexe)
	if err != nil {
		return err
	}
	mech, err := allowedAxle(b, *step)
	if err != nil {
		return err
	}
	byMexe := m.Modified * units.Gravity
	fmt.Fprintf(e.stdout, "%s\n", b.Name)
	fmt.Fprintf(e.stdout, "MEXE allows an axle of %s\n", units.Tonnes(byMexe))
	fmt.Fprintf(e.stdout, "the mechanism analysis allows %s\n", units.Tonnes(mech))
	switch {
	case byMexe < mech:
		fmt.Fprintf(e.stdout, "MEXE is the more cautious by %.0f%%\n", 100*(mech-byMexe)/mech)
	case mech < byMexe:
		fmt.Fprintf(e.stdout, "the mechanism analysis is the more cautious by %.0f%%\n", 100*(byMexe-mech)/byMexe)
	default:
		fmt.Fprintln(e.stdout, "the two agree")
	}
	return nil
}
