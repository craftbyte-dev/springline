package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/dxf"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("dxf", command{
		summary: "the elevation as a DXF drawing for CAD, with the line of thrust",
		usage:   "springline dxf [--thrust middle|safest|none] [--collapse] [--axle LOAD | --vehicle NAME] [--out FILE] <bridge.json>",
		run:     dxfCommand,
	})
}

func dxfCommand(e env, args []string) error {
	fs := flags("dxf")
	out := fs.String("out", "", "write to this file instead of the terminal")
	which := fs.String("thrust", "middle", "the line of thrust to draw: middle, safest or none")
	collapse := fs.Bool("collapse", false, "draw the collapse mechanism on layers of its own")
	axle := fs.String("axle", "11.5t", "the axle for --collapse")
	vehicle := fs.String("vehicle", "", "a vehicle for --collapse instead of one axle")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *which != "middle" && *which != "safest" && *which != "none" {
		return usagef("--thrust is middle, safest or none, not %q", *which)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	d := dxf.New()
	d.Ring(b.Loads.Ring, b.Loads.Pieces(), b.Loads.RoadLevel())
	span, th := b.Shape.Span, b.Loads.Ring.Thickness
	d.Text("TITLE", geom.P(0, b.Loads.RoadLevel()+th), th/2, b.Name)
	dead, err := b.Loads.Dead()
	if err != nil {
		return err
	}
	ring := thrust.FromBridge(b.Loads.Ring, b.Loads.Pieces(), dead)
	if *which != "none" {
		if line, err := chosenLine(ring, *which); err == nil {
			d.Polyline("THRUST", line.Points)
		}
	}
	if *collapse {
		v, err := vehicleOption(b, *axle, *vehicle)
		if err != nil {
			return err
		}
		c, err := collapseDrawing(b, ring, dead, v)
		if err != nil {
			return err
		}
		if c.ok {
			d.Polyline("COLLAPSE", c.line.Points)
		}
		for i, h := range c.m.Hinges {
			d.Circle("HINGES", h.At, span/80)
			d.Text("HINGES", h.At.Add(geom.P(span/60, span/60)), span/60, fmt.Sprint(i+1))
		}
		for _, a := range c.axles {
			d.Circle("AXLES", a, span/120)
		}
		d.Text("COLLAPSE", geom.P(0, -th), th/3, fmt.Sprintf("%s of %s fails the ring %.2f times over", v.Name, units.Tonnes(v.Weight()), c.m.Factor))
	}
	if *out == "" {
		_, err := fmt.Fprint(e.stdout, d.String())
		return err
	}
	if err := os.WriteFile(*out, []byte(d.String()), 0o644); err != nil {
		return err
	}
	n, layers := d.Entities()
	fmt.Fprintf(e.stdout, "wrote %s: %d entities on %d layers\n", *out, n, layers)
	return nil
}
