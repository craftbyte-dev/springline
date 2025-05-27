package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/mexe"
	"github.com/craftbyte-dev/springline/thrust"
)

func init() {
	register("shapes", command{
		summary: "every shape of arch on the bridge's span and rise, side by side",
		usage:   "springline shapes <bridge.json>",
		run:     shapesCommand,
	})
}

// shapesFor are the shapes that can be drawn on a span and rise.
func shapesFor(span, rise float64) []*arch.Shape {
	var out []*arch.Shape
	try := func(s *arch.Shape, err error) {
		if err == nil {
			out = append(out, s)
		}
	}
	try(arch.Segmental(span, rise))
	try(arch.Elliptical(span, rise))
	try(arch.Parabolic(span, rise))
	try(arch.Catenary(span, rise))
	try(arch.ThreeCentred(span, rise, 60))
	// the pointed arch whose crown reaches the rise: radius from the half span and rise
	if rise > span/2 {
		half := span / 2
		try(arch.Pointed(span, (half*half+rise*rise)/(2*half)))
	}
	return out
}

func shapesCommand(e env, args []string) error {
	fs := flags("shapes")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	span, rise := b.Shape.Span, b.Shape.Rise
	fmt.Fprintf(e.stdout, "%s: shapes on a %.3f m span rising %.3f m, ring and fill as given\n", b.Name, span, rise)
	w := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "shape\tquarter rise\tsoffit m\tring m2\tprofile factor\tgeometric factor\t")
	for _, s := range shapesFor(span, rise) {
		ring, err := arch.NewRing(s, b.Loads.Ring.Thickness, b.Loads.Ring.Width, b.Loads.Ring.UnitWeight)
		if err != nil {
			continue
		}
		lb := b.Loads
		lb.Ring = ring
		quarter, _ := s.HeightAt(span / 4)
		gf := "-"
		if dead, err := lb.Dead(); err == nil {
			if _, g, err := thrust.FromBridge(ring, lb.Pieces(), dead).Safest(); err == nil {
				gf = fmt.Sprintf("%.2f", g)
			}
		}
		fmt.Fprintf(w, "%s\t%.3f\t%.3f\t%.3f\t%.2f\t%s\t\n", s.Kind, quarter, s.Length(), ring.Area(), mexe.ProfileFactor(rise, quarter), gf)
	}
	return w.Flush()
}
