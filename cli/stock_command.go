package cli

import (
	"fmt"
	"math"
	"sort"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("stock", command{
		summary: "a line for each of many bridges, the weakest first, to see where to look",
		usage:   "springline stock [--axle 11.5t | --vehicle NAME] [--step 0.5] [--csv] <bridge.json> <bridge.json> ...",
		run:     stockCommand,
	})
}

type stockRow struct {
	file string
	b    config.Bridge
	f    findings
	err  error
}

// rank orders the bridges worst first: those that could not be read, then those that
// cannot stand, then by collapse factor, and by file name for equal ones.
func rank(rows []stockRow) {
	key := func(r stockRow) float64 {
		switch {
		case r.err != nil:
			return math.Inf(-1)
		case math.IsNaN(r.f.collapse):
			return -1
		}
		return r.f.collapse
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if ki, kj := key(rows[i]), key(rows[j]); ki != kj {
			return ki < kj
		}
		return rows[i].file < rows[j].file
	})
}

func stockCommand(e env, args []string) error {
	fs := flags("stock")
	axleText := fs.String("axle", "11.5t", "the axle to assess each bridge for")
	vehicle := fs.String("vehicle", "", "a vehicle to assess each bridge for instead, known to every bridge")
	step := fs.Float64("step", 0.5, "move the axle this many metres at a time")
	asCSV := fs.Bool("csv", false, "write CSV")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return usagef("give the bridge files to sum up")
	}
	if load, err := units.Parse(*axleText, units.Force); err != nil || !(load > 0) {
		return usagef("--axle expects a load such as 11.5t, not %q", *axleText)
	}
	// a vehicle one bridge file adds is no use for the rest, so only the known ones
	v, err := vehicleOption(config.Bridge{}, *axleText, *vehicle)
	if err != nil {
		return err
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	rows := make([]stockRow, len(files))
	for i, path := range files {
		rows[i].file = path
		if rows[i].b, rows[i].err = config.Read(path); rows[i].err != nil {
			continue
		}
		rows[i].f, rows[i].err = assess(rows[i].b, v, *step)
	}
	rank(rows)
	num := func(v float64, format string) string {
		if math.IsNaN(v) {
			return ""
		}
		return fmt.Sprintf(format, v)
	}
	failed, wanting := 0, 0
	table := [][]string{{"bridge", "file", "span m", "mexe t", "collapse", "found wanting"}}
	for _, r := range rows {
		if r.err != nil {
			failed++
			table = append(table, []string{"", r.file, "", "", "", "cannot be read: " + r.err.Error()})
			continue
		}
		if len(r.f.wanting) > 0 {
			wanting++
		}
		verdict := fmt.Sprint(len(r.f.wanting))
		if math.IsNaN(r.f.collapse) {
			verdict += ", cannot stand"
		}
		table = append(table, []string{r.b.Name, r.file, fmt.Sprintf("%.2f", r.b.Shape.Span), num(r.f.mexe, "%.1f"), num(r.f.collapse, "%.2f"), verdict})
	}
	if *asCSV {
		if err := writeCSV(e, table); err != nil {
			return err
		}
	} else {
		what := "a " + units.Tonnes(v.Weight()) + " axle"
		if len(v.Axles) > 1 {
			what = "the " + v.Name
		}
		fmt.Fprintf(e.stdout, "%d bridges for %s, the weakest first\n", len(rows), what)
		w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
		for _, row := range table {
			for _, c := range row {
				fmt.Fprintf(w, "%s\t", c)
			}
			fmt.Fprintln(w)
		}
		if err := w.Flush(); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%d found wanting, %d could not be read\n", wanting, failed)
	}
	switch {
	case failed > 0:
		return fmt.Errorf("%d of %d bridge files could not be read", failed, len(rows))
	case wanting > 0:
		return errFindings
	}
	return nil
}
