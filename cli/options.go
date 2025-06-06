package cli

// Options several commands share, and how their values are written out.

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

// axleFlags collects --axle options of the form 3.2:11.5t or 3.2m:100kN.
type axleFlags []loads.Axle

func (a *axleFlags) String() string { return fmt.Sprint(*a) }

func (a *axleFlags) Set(text string) error {
	at, load, ok := strings.Cut(text, ":")
	if !ok {
		return fmt.Errorf("an axle is written POSITION:LOAD, such as 2.5:11.5t")
	}
	x, err := units.Parse(at, units.Length)
	if err != nil {
		return err
	}
	w, err := units.Parse(load, units.Force)
	if err != nil {
		return err
	}
	*a = append(*a, loads.Axle{X: x, Load: w})
	return nil
}

// fractions reads three comma separated fractions.
func fractions(text string) ([3]float64, error) {
	var out [3]float64
	parts := strings.Split(text, ",")
	if len(parts) != 3 {
		return out, usagef("--through takes three fractions across the joints, such as 0.5,0.5,0.5")
	}
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return out, usagef("--through: %q is not a fraction", p)
		}
		out[i] = v
	}
	return out, nil
}

// vehicleOption is the vehicle named by --vehicle, among those the bridge file adds and
// those every bridge knows, or else a single axle of --axle.
func vehicleOption(b config.Bridge, axle, vehicle string) (vehicles.Vehicle, error) {
	if vehicle != "" {
		v, err := vehicles.Find(b.Vehicles, vehicle)
		if err != nil {
			return vehicles.Vehicle{}, usagef("%v", err)
		}
		return v, nil
	}
	load, err := units.Parse(axle, units.Force)
	if err != nil {
		return vehicles.Vehicle{}, usagef("--axle: %v", err)
	}
	return vehicles.Single(load), nil
}

// whole writes a number to the nearest whole, never as -0.
func whole(v float64) string {
	r := math.Round(v)
	if r == 0 {
		return "0"
	}
	return strconv.FormatFloat(r, 'f', 0, 64)
}

// ratio writes a margin, or says there is no load to resist.
func ratio(v float64) string {
	if math.IsInf(v, 1) {
		return "no load"
	}
	return fmt.Sprintf("%.2f", v)
}
