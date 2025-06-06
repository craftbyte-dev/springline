package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

func init() {
	register("collapse", command{
		summary: "the load that fails the ring by four hinges, rolled across the span",
		usage:   "springline collapse [--axle LOAD | --vehicle NAME] [--convoy N --gap 5 m] [--step 0.25] [--required F] [--separated N] [--dead 1.0] <bridge.json>",
		run:     collapseCommand,
	})
}

// standsAlone says so and returns errFindings when the ring cannot hold up its own
// weight: such a ring has no collapse load to speak of.
func standsAlone(e env, b config.Bridge) error {
	dead, err := ringLoads(b, nil, 1)
	if err != nil {
		return err
	}
	if _, gf, err := dead.Safest(); err != nil || gf < 1 {
		fmt.Fprintf(e.stdout, "%s cannot stand under its own weight: no line of thrust fits in the ring (factor %.2f)\n", b.Name, gf)
		return errFindings
	}
	return nil
}

// collapseOf rolls the vehicle over the bridge and finds the mechanism needing the
// least multiple of it.
func collapseOf(b config.Bridge, v vehicles.Vehicle, step float64) (mechanism.Mechanism, float64, error) {
	return collapseAt(b, v, step, 1)
}

// collapseAt is the collapse with the dead load multiplied by a factor.
func collapseAt(b config.Bridge, v vehicles.Vehicle, step, deadFactor float64) (mechanism.Mechanism, float64, error) {
	dead, err := b.Loads.Dead()
	if err != nil {
		return mechanism.Mechanism{}, 0, err
	}
	if deadFactor != 1 {
		dead = loads.Scale(dead, deadFactor)
	}
	ring := thrust.FromBridge(b.Loads.Ring, b.Loads.Pieces(), dead)
	span := b.Shape.Span
	liveAt := func(x float64) ([]loads.Load, error) {
		return b.Loads.Live(v.At(x, span), b.EffectiveWidth)
	}
	return mechanism.Scan(ring.Joints, dead, v.Positions(span, step), liveAt)
}

func collapseCommand(e env, args []string) error {
	fs := flags("collapse")
	axle := fs.String("axle", "11.5t", "a single axle of this load")
	vehicle := fs.String("vehicle", "", "a vehicle by name: "+fmt.Sprint(vehicles.Names())+", or one the bridge file adds")
	step := fs.Float64("step", 0.25, "move the load this many metres at a time")
	required := fs.Float64("required", 1, "the factor the ring must reach")
	separated := fs.Int("separated", 1, "analyse the innermost of this many rings that have come apart")
	asJSON := fs.Bool("json", false, "write the mechanism as JSON")
	convoy := fs.Int("convoy", 1, "this many of the vehicle in a line")
	gapText := fs.String("gap", "5 m", "the gap between vehicles in a convoy")
	deadFactor := fs.Float64("dead", 1, "multiply the dead load by this")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*step > 0) {
		return usagef("--step must be above nought")
	}
	gap, err := units.Parse(*gapText, units.Length)
	if err != nil {
		return usagef("--gap: %v", err)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	v, err := vehicleOption(b, *axle, *vehicle)
	if err != nil {
		return err
	}
	if v, err = vehicles.Convoy(v, *convoy, gap); err != nil {
		return usagef("%v", err)
	}
	if *separated < 1 {
		return usagef("--separated counts the rings, one or more")
	}
	if *separated > 1 {
		if b.Loads, err = b.Loads.Separated(*separated); err != nil {
			return err
		}
		if !*asJSON {
			fmt.Fprintf(e.stdout, "the innermost of %d rings apart, %s thick\n", *separated, units.Millimetres(b.Loads.Ring.Thickness))
		}
	}
	if err := standsAlone(e, b); err != nil {
		return err
	}
	if !(*deadFactor > 0) {
		return usagef("--dead multiplies the dead load and must be above nought")
	}
	m, at, err := collapseAt(b, v, *step, *deadFactor)
	if err != nil {
		return err
	}
	if *asJSON {
		if err := writeJSON(e, collapseJSON(b.Name, v, m, at)); err != nil {
			return err
		}
		if m.Factor < *required {
			return errFindings
		}
		return nil
	}
	fmt.Fprintf(e.stdout, "%s under a %s of %s\n", b.Name, v.Name, units.Tonnes(v.Weight()))
	if *deadFactor != 1 {
		fmt.Fprintf(e.stdout, "with the dead load multiplied by %.2f\n", *deadFactor)
	}
	fmt.Fprintf(e.stdout, "collapse factor %.2f with the front axle %s from the left springing\n", m.Factor, units.Metres(at))
	fmt.Fprintf(e.stdout, "the ring fails under %s\n", units.Tonnes(m.Factor*v.Weight()))
	for i, h := range m.Hinges {
		face := "soffit"
		if h.Outer {
			face = "back"
		}
		fmt.Fprintf(e.stdout, "hinge %d at joint %d on the %s, %s along and %s up\n", i+1, h.Joint, face, units.Metres(h.At.X), units.Metres(h.At.Y))
	}
	if m.Factor < *required {
		fmt.Fprintf(e.stdout, "below the %.2f required\n", *required)
		return errFindings
	}
	return nil
}
