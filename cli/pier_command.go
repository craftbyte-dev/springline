package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/pier"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("pier", command{
		summary: "the pier between two spans, under a load on the left span",
		usage:   "springline pier --height H --width W [--axle X:LOAD]... [--bearing 500 kPa] <left.json> <right.json>",
		run:     pierCommand,
	})
}

// twoFiles reads options and the two bridge files named among them.
func twoFiles(fs interface {
	Parse([]string) error
	Args() []string
}, args []string) (string, string, error) {
	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			return "", "", usagef("%v", err)
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		files = append(files, args[0])
		args = args[1:]
	}
	if len(files) != 2 {
		return "", "", usagef("give the bridge files of the spans left and right of the pier, not %d files", len(files))
	}
	return files[0], files[1], nil
}

func pierCommand(e env, args []string) error {
	fs := flags("pier")
	height := fs.String("height", "", "height of the pier to the springings")
	width := fs.String("width", "", "width of the pier along the viaduct")
	bearing := fs.String("bearing", "500 kPa", "the pressure the ground may take")
	friction := fs.Float64("friction", 0.6, "friction between the pier's base and the ground")
	overturn := fs.Float64("overturn", 1.5, "the margin wanted against overturning")
	var axles axleFlags
	fs.Var(&axles, "axle", "an axle on the left span as POSITION:LOAD")
	leftPath, rightPath, err := twoFiles(fs, args)
	if err != nil {
		return err
	}
	var p pier.Pier
	for _, o := range []struct {
		name, text string
		kind       units.Kind
		to         *float64
	}{{"height", *height, units.Length, &p.Height}, {"width", *width, units.Length, &p.Width}, {"bearing", *bearing, units.Pressure, &p.Bearing}} {
		v, err := units.Parse(o.text, o.kind)
		if err != nil {
			return usagef("--%s: %v", o.name, err)
		}
		*o.to = v
	}
	p.Friction = *friction
	left, err := config.Read(leftPath)
	if err != nil {
		return err
	}
	right, err := config.Read(rightPath)
	if err != nil {
		return err
	}
	p.UnitWeight = left.Loads.Ring.UnitWeight
	ls, err := ringLoads(left, axles, 1)
	if err != nil {
		return err
	}
	rs, err := ringLoads(right, nil, 1)
	if err != nil {
		return err
	}
	ll, err := ls.Through(0.5, 0.5, 0.5)
	if err != nil {
		return err
	}
	rl, err := rs.Through(0.5, 0.5, 0.5)
	if err != nil {
		return err
	}
	// the pier carries the left span's right springing and the right span's left one
	c, err := p.Stability(pier.Side{H: ll.H, V: ll.Right}, pier.Side{H: rl.H, V: rl.Left})
	if err != nil {
		return usagef("%v", err)
	}
	fmt.Fprintf(e.stdout, "pier %s high, %s wide, between %s and %s\n", units.Metres(p.Height), units.Metres(p.Width), left.Name, right.Name)
	fmt.Fprintf(e.stdout, "thrusts %s/m and %s/m, %s/m out of balance\n", units.Kilonewtons(ll.H), units.Kilonewtons(rl.H), units.Kilonewtons(c.Net))
	fmt.Fprintf(e.stdout, "overturning %s, sliding %s, base pressure %.0f kPa", ratio(c.Overturning), ratio(c.Sliding), c.Pressure)
	if c.MiddleThird {
		fmt.Fprintln(e.stdout, " within the middle third")
	} else {
		fmt.Fprintln(e.stdout, " outside the middle third")
	}
	if !c.Safe(p, *overturn, 1.5) {
		fmt.Fprintln(e.stdout, "the pier fails")
		return errFindings
	}
	return nil
}
