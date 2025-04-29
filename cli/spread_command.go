package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("spread", command{
		summary: "where the ring cracks if its abutments spread apart or are pushed together",
		usage:   "springline spread [--near 0.05] <bridge.json>",
		run:     spreadCommand,
	})
}

func spreadCommand(e env, args []string) error {
	fs := flags("spread")
	near := fs.Float64("near", 0.05, "a line within this fraction of a face is taken to touch it")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*near > 0 && *near < 0.5) {
		return usagef("--near is a fraction between 0 and 0.5")
	}
	b, err := config.Read(path)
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
	show := func(title string, l thrust.Line) {
		fmt.Fprintf(e.stdout, "%s: thrust %s/m\n", title, units.Kilonewtons(l.H))
		for _, t := range l.Touches(*near) {
			j := ring.Joints[t.Joint]
			face, opens := "soffit", "back"
			at := j.Inner
			if t.Outer {
				face, opens, at = "back", "soffit", j.Outer
			}
			fmt.Fprintf(e.stdout, "  joint %d, %s along: the line touches the %s, a crack opens at the %s\n", t.Joint, units.Metres(at.X), face, opens)
		}
	}
	fmt.Fprintln(e.stdout, b.Name)
	show("abutments spreading, the least thrust", least)
	show("abutments closing, the greatest thrust", most)
	return nil
}
