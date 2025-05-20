package cli

import (
	"encoding/csv"
	"encoding/json"
	"math"

	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
	"github.com/craftbyte-dev/springline/vehicles"
)

// writeJSON writes a value as indented JSON.
func writeJSON(e env, v any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// finite keeps JSON writable: an infinite or missing number becomes null.
func finite(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}

type jointJSON struct {
	Joint    int      `json:"joint"`
	Fraction *float64 `json:"fraction"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	Force    float64  `json:"force"`
	Normal   float64  `json:"normal"`
	Shear    float64  `json:"shear"`
}

type thrustOut struct {
	Bridge    string      `json:"bridge"`
	H         float64     `json:"horizontalThrust"`
	Left      float64     `json:"leftReaction"`
	Right     float64     `json:"rightReaction"`
	Inside    bool        `json:"inside"`
	Geometric *float64    `json:"geometricFactor,omitempty"`
	Crossings []jointJSON `json:"joints"`
}

func thrustJSON(name string, l thrust.Line, _ thrust.Ring, gf float64) thrustOut {
	out := thrustOut{Bridge: name, H: l.H, Left: l.Left, Right: l.Right, Inside: l.Inside()}
	if gf > 0 {
		out.Geometric = finite(gf)
	}
	for _, c := range l.Crossings {
		out.Crossings = append(out.Crossings, jointJSON{
			Joint: c.Joint, Fraction: finite(c.Fraction), X: c.At.X, Y: c.At.Y,
			Force: c.Force, Normal: c.Normal, Shear: c.Shear,
		})
	}
	return out
}

type hingeJSON struct {
	Joint int     `json:"joint"`
	Face  string  `json:"face"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

type collapseOut struct {
	Bridge   string      `json:"bridge"`
	Vehicle  string      `json:"vehicle"`
	Weight   float64     `json:"weight"`
	Factor   float64     `json:"factor"`
	Position float64     `json:"frontAxleAt"`
	Hinges   []hingeJSON `json:"hinges"`
}

func collapseJSON(name string, v vehicles.Vehicle, m mechanism.Mechanism, at float64) collapseOut {
	out := collapseOut{Bridge: name, Vehicle: v.Name, Weight: v.Weight(), Factor: m.Factor, Position: at}
	for _, h := range m.Hinges {
		face := "soffit"
		if h.Outer {
			face = "back"
		}
		out.Hinges = append(out.Hinges, hingeJSON{Joint: h.Joint, Face: face, X: h.At.X, Y: h.At.Y})
	}
	return out
}

// writeCSV writes rows of cells as CSV.
func writeCSV(e env, rows [][]string) error {
	w := csv.NewWriter(e.stdout)
	if err := w.WriteAll(rows); err != nil {
		return err
	}
	return w.Error()
}
