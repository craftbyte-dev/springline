package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/svg"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("draw", command{
		summary: "the elevation as SVG, with a line of thrust or the collapse mechanism",
		usage:   "springline draw [--thrust middle|safest|none] [--collapse] [--axle LOAD | --vehicle NAME] [--out FILE] <bridge.json>",
		run:     drawCommand,
	})
}

func drawCommand(e env, args []string) error {
	fs := flags("draw")
	which := fs.String("thrust", "middle", "the line of thrust to draw: middle, safest or none")
	collapse := fs.Bool("collapse", false, "draw the collapse mechanism and its line of thrust")
	axle := fs.String("axle", "11.5t", "the axle for --collapse")
	vehicle := fs.String("vehicle", "", "a vehicle for --collapse instead of one axle")
	out := fs.String("out", "", "write to this file instead of the terminal")
	width := fs.Float64("width", 900, "width in pixels")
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
	pieces := b.Loads.Pieces()
	d := svg.New(b.Name, *width)
	d.Ring(b.Loads.Ring, pieces, b.Loads.RoadLevel())
	dead, err := b.Loads.Dead()
	if err != nil {
		return err
	}
	ring := thrust.FromBridge(b.Loads.Ring, pieces, dead)
	switch {
	case *collapse:
		var v vehicles.Vehicle
		if *vehicle != "" {
			if v, err = vehicles.Lookup(*vehicle); err != nil {
				return usagef("%v", err)
			}
		} else {
			load, err := units.Parse(*axle, units.Force)
			if err != nil {
				return usagef("--axle: %v", err)
			}
			v = vehicles.Single(load)
		}
		m, at, err := collapseOf(b, v, 0.25)
		if err != nil {
			return err
		}
		live, err := b.Loads.Live(v.At(at, b.Shape.Span), b.EffectiveWidth)
		if err != nil {
			return err
		}
		r := ring
		r.Loads = loads.Add(dead, live, m.Factor)
		frac := func(outer bool) float64 {
			if outer {
				return 1
			}
			return 0
		}
		h := m.Hinges
		if line, err := r.Between(h[0].Joint, frac(h[0].Outer), h[1].Joint, frac(h[1].Outer), h[3].Joint, frac(h[3].Outer)); err == nil {
			d.Line(line.Points, "fill:none;stroke:#c0392b;stroke-width:2")
		}
		for i, hinge := range h {
			d.Dot(hinge.At, 5, "fill:#c0392b")
			d.Label(hinge.At, fmt.Sprint(i+1), "font-size:12px;fill:#c0392b")
		}
		for _, a := range v.At(at, b.Shape.Span) {
			d.Dot(a.Point(b.Loads.RoadLevel()), 4, "fill:#2c3e50")
		}
	case *which != "none":
		var line thrust.Line
		if *which == "safest" {
			line, _, err = ring.Safest()
		} else {
			line, err = ring.Through(0.5, 0.5, 0.5)
		}
		if err != nil {
			return err
		}
		d.Line(line.Points, "fill:none;stroke:#c0392b;stroke-width:2")
	}
	doc := d.String()
	if *out == "" {
		_, err := fmt.Fprint(e.stdout, doc)
		return err
	}
	if err := os.WriteFile(*out, []byte(doc), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "wrote %s\n", *out)
	return nil
}
