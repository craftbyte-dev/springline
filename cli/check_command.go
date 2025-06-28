package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("check", command{
		summary: "read bridge files and say what is wrong with them, before working anything out",
		usage:   "springline check [--quiet] <bridge.json> ...",
		run:     checkCommand,
	})
}

func checkCommand(e env, args []string) error {
	fs := flags("check")
	quiet := fs.Bool("quiet", false, "say nothing of the files that are in order")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return usagef("give the bridge files to check")
	}
	bad := 0
	for _, path := range files {
		b, err := config.Read(path)
		if err != nil {
			bad++
			fmt.Fprintf(e.stdout, "%s: %v\n", path, err)
			continue
		}
		notes := b.Loads.Warnings()
		if *quiet && len(notes) == 0 {
			continue
		}
		fmt.Fprintf(e.stdout, "%s: %s, a %s arch of %s with a %s ring\n", path, b.Name, b.Shape.Kind, units.Metres(b.Shape.Span), units.Millimetres(b.Loads.Ring.Thickness))
		for _, n := range notes {
			fmt.Fprintf(e.stdout, "  note: %s\n", n)
		}
		if len(b.Vehicles) > 0 {
			fmt.Fprintf(e.stdout, "  adds %d vehicles\n", len(b.Vehicles))
		}
		if b.Inspection != nil {
			fmt.Fprintf(e.stdout, "  %s\n", b.Inspection.Summary())
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d of %d bridge files cannot be read", bad, len(files))
	}
	return nil
}
