package config

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/springline/units"
	"github.com/craftbyte-dev/springline/vehicles"
)

// Vehicle is one the bridge file adds: the lorry that uses the bridge every day, or the
// one the owner wants to know about.
type Vehicle struct {
	Name string `json:"name"`
	// Axles are the loads, front first, such as "7 t".
	Axles []string `json:"axles"`
	// Gaps are the distances from each axle to the next one behind it.
	Gaps []string `json:"gaps"`
}

func (f File) vehicles() ([]vehicles.Vehicle, error) {
	var out []vehicles.Vehicle
	seen := map[string]bool{}
	for i, in := range f.Vehicles {
		field := fmt.Sprintf("vehicles[%d]", i)
		key := strings.ToLower(strings.TrimSpace(in.Name))
		if _, err := vehicles.Lookup(in.Name); err == nil {
			return nil, fail(field+".name", "%q is a vehicle every bridge knows; give this one another name", in.Name)
		}
		if seen[key] {
			return nil, fail(field+".name", "%q is given twice", in.Name)
		}
		seen[key] = true
		axles := make([]float64, len(in.Axles))
		for j, text := range in.Axles {
			v, err := quantity(fmt.Sprintf("%s.axles[%d]", field, j), text, units.Force, 0, true)
			if err != nil {
				return nil, err
			}
			axles[j] = v
		}
		gaps := make([]float64, len(in.Gaps))
		for j, text := range in.Gaps {
			v, err := quantity(fmt.Sprintf("%s.gaps[%d]", field, j), text, units.Length, 0, true)
			if err != nil {
				return nil, err
			}
			gaps[j] = v
		}
		v, err := vehicles.New(in.Name, axles, gaps)
		if err != nil {
			return nil, fail(field, "%v", err)
		}
		out = append(out, v)
	}
	return out, nil
}
