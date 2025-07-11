package units_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/units"
)

// FuzzParse checks that any text either reads as a finite quantity or is refused with
// ErrUnit, and that a length read back from its own writing is the same to the mm.
func FuzzParse(f *testing.F) {
	// the last of these, found by the fuzzer, once overflowed the stack reading feet and
	// inches; it is kept here rather than in a corpus file
	for _, s := range []string{"450 mm", "6.2", "10ft 6in", "11.5 t", "-0.3 m", "1e3", "", "ft", "3 furlongs", "2e", "1e400", "\xd9inftin\xb2"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for _, kind := range []units.Kind{units.Length, units.Force, units.UnitWeight, units.Angle, units.Pressure} {
			v, err := units.Parse(text, kind)
			if err != nil {
				if !errors.Is(err, units.ErrUnit) {
					t.Fatalf("Parse(%q) failed without ErrUnit: %v", text, err)
				}
				continue
			}
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("Parse(%q) = %v", text, v)
			}
		}
		if v, err := units.Parse(text, units.Length); err == nil && math.Abs(v) < 1e9 {
			back, err := units.Parse(units.Metres(v), units.Length)
			if err != nil || math.Abs(back-v) > 0.0005+1e-12*math.Abs(v) {
				t.Fatalf("%q read %v, wrote %q, read back %v %v", text, v, units.Metres(v), back, err)
			}
		}
	})
}
