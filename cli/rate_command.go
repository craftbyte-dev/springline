package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/rating"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("rate", command{
		summary: "which lorries may cross: each one's collapse factor against the factors wanted",
		usage:   "springline rate [--live 1.5] [--analysis 1.1] [--masonry 2.0] [--dead 1.2] [--convoy N --gap 5 m] [--step 0.25] <bridge.json>",
		run:     rateCommand,
	})
}

func rateCommand(e env, args []string) error {
	fs := flags("rate")
	f := rating.Default
	fs.Float64Var(&f.Live, "live", f.Live, "partial factor on the live load")
	fs.Float64Var(&f.Analysis, "analysis", f.Analysis, "partial factor on the analysis")
	fs.Float64Var(&f.Masonry, "masonry", f.Masonry, "partial factor on the masonry")
	fs.Float64Var(&f.Dead, "dead", f.Dead, "partial factor on the dead load, used where it is the worse")
	step := fs.Float64("step", 0.25, "move the vehicles this many metres at a time")
	convoy := fs.Int("convoy", 1, "rate each vehicle as a queue of this many")
	gapText := fs.String("gap", "5 m", "the gap between vehicles in a queue")
	asCSV := fs.Bool("csv", false, "write the table as CSV")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	need, err := f.Required()
	if err != nil {
		return usagef("%v", err)
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	gap, err := units.Parse(*gapText, units.Length)
	if err != nil || *convoy < 1 || gap < 0 {
		return usagef("--convoy counts vehicles from one, --gap is a length")
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	if err := standsAlone(e, b); err != nil {
		return err
	}
	names := vehicles.NamesWith(b.Vehicles)
	worseFactored := false
	weights := make([]float64, len(names))
	factors := make([]float64, len(names))
	for i, n := range names {
		one, _ := vehicles.Find(b.Vehicles, n)
		v, _ := vehicles.Convoy(one, *convoy, gap)
		cases := f.DeadCases()
		found := make([]float64, len(cases))
		for k, d := range cases {
			m, _, err := collapseAt(b, v, *step, d)
			if err != nil {
				return err
			}
			found[k] = m.Factor
		}
		factor, at, _ := rating.Worst(found, cases)
		weights[i], factors[i] = v.Weight(), factor
		if at != 1 {
			worseFactored = true
		}
	}
	rs, _ := rating.Rate(names, weights, factors, f)
	if *asCSV {
		rows := [][]string{{"vehicle", "weight t", "collapse factor", "allowed"}}
		for _, r := range rs {
			rows = append(rows, []string{r.Vehicle, fmt.Sprintf("%.1f", r.Weight/units.Gravity), fmt.Sprintf("%.3f", r.Factor), fmt.Sprint(r.Allowed)})
		}
		return writeCSV(e, rows)
	}
	fmt.Fprintf(e.stdout, "%s: a vehicle crosses when the ring fails at %.2f times it or more\n", b.Name, need)
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "vehicle\tweight\tcollapse factor\t\t")
	for _, r := range rs {
		verdict := "not allowed"
		if r.Allowed {
			verdict = "allowed"
		}
		fmt.Fprintf(w, "%s\t%s\t%.2f\t%s\t\n", r.Vehicle, units.Tonnes(r.Weight), r.Factor, verdict)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if worseFactored {
		fmt.Fprintf(e.stdout, "the dead load factored by %.2f is the worse for some vehicles, and is used for them\n", f.Dead)
	}
	h, ok := rating.Heaviest(rs)
	if !ok {
		fmt.Fprintln(e.stdout, "no vehicle in the list may cross")
		return errFindings
	}
	fmt.Fprintf(e.stdout, "the heaviest allowed is the %s\n", h.Vehicle)
	return nil
}
