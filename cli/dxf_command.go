package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/dxf"
)

func init() {
	register("dxf", command{
		summary: "the elevation as a DXF drawing for CAD, with the line of thrust",
		usage:   "springline dxf [--out FILE] <bridge.json>",
		run:     dxfCommand,
	})
}

func dxfCommand(e env, args []string) error {
	fs := flags("dxf")
	out := fs.String("out", "", "write to this file instead of the terminal")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	d := dxf.New()
	d.Ring(b.Loads.Ring, b.Loads.Pieces(), b.Loads.RoadLevel())
	ring, err := ringLoads(b, nil, 1)
	if err != nil {
		return err
	}
	if line, err := ring.Through(0.5, 0.5, 0.5); err == nil {
		d.Polyline("THRUST", line.Points)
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
