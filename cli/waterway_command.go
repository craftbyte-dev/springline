package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/waterway"
)

func init() {
	register("waterway", command{
		summary: "the area of river the arch lets through at a flood, and the air left under it",
		usage:   "springline waterway --springing 1.2 m [--flood 2.5 m] [--headroom 2 m] <bridge.json>",
		run:     waterwayCommand,
	})
}

func waterwayCommand(e env, args []string) error {
	fs := flags("waterway")
	springingText := fs.String("springing", "", "the height of the springings above the river bed")
	floodText := fs.String("flood", "", "a flood level above the bed to measure at")
	headroomText := fs.String("headroom", "", "the clear width for this height above the flood")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	length := func(name, text string) (float64, error) {
		v, err := units.Parse(text, units.Length)
		if err != nil || v < 0 {
			return 0, usagef("--%s expects a length such as 1.2 m, not %q", name, text)
		}
		return v, nil
	}
	if *springingText == "" {
		return usagef("give --springing, the height of the springings above the bed")
	}
	springing, err := length("springing", *springingText)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	o, err := waterway.New(b.Shape, springing)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "%s: the soffit of the crown is %s above the bed\n", b.Name, units.Metres(o.Soffit()))
	fmt.Fprintf(e.stdout, "full opening %.2f m2\n", o.Full())
	if *floodText == "" {
		return nil
	}
	flood, err := length("flood", *floodText)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "at a flood %s above the bed: %.2f m2 of water, %s wide at the surface\n",
		units.Metres(flood), o.Area(flood), units.Metres(o.Width(flood)))
	if *headroomText != "" {
		headroom, err := length("headroom", *headroomText)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%s clear width with %s of headroom\n", units.Metres(o.Clear(flood, headroom)), units.Metres(headroom))
	}
	free := o.Freeboard(flood)
	if free <= 0 {
		fmt.Fprintf(e.stdout, "the arch is drowned %s deep at the crown\n", units.Metres(-free))
		return errFindings
	}
	fmt.Fprintf(e.stdout, "%s of air under the crown\n", units.Metres(free))
	return nil
}
