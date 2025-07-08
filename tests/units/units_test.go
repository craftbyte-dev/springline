package units_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/units"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9*math.Max(1, math.Abs(b)) }

func TestParseLengths(t *testing.T) {
	cases := map[string]float64{
		"6.2":       6.2,
		"450 mm":    0.45,
		"45cm":      0.45,
		"1.5 km":    1500,
		"10 ft":     3.048,
		"10ft 6in":  3.2004,
		"18 in":     0.4572,
		"-0.3 m":    -0.3,
		"2e3 mm":    2,
		" 12 m ":    12,
		"3 yd":      2.7432,
		"0.25 m":    0.25,
		"1.2E-1 km": 120,
	}
	for text, want := range cases {
		got, err := units.Parse(text, units.Length)
		if err != nil || !near(got, want) {
			t.Errorf("Parse(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
}

func TestParseOtherKinds(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"11.5 t", units.Force, 11.5 * units.Gravity},
		{"200 kN", units.Force, 200},
		{"500 N", units.Force, 0.5},
		{"18 kN/m3", units.UnitWeight, 18},
		{"2.2 t/m3", units.UnitWeight, 2.2 * units.Gravity},
		{"2400 kg/m3", units.UnitWeight, 2400 * units.Gravity / 1000},
		{"30", units.Angle, 30},
		{"1 rad", units.Angle, 180 / math.Pi},
		{"5 N/mm2", units.Pressure, 5000},
		{"150 kPa", units.Pressure, 150},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil || !near(got, c.want) {
			t.Errorf("Parse(%q, %v) = %v, %v; want %v", c.text, c.kind, got, err, c.want)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	bad := []struct {
		text string
		kind units.Kind
	}{
		{"", units.Length}, {"far", units.Length}, {"3 furlongs", units.Length}, {"12 kN", units.Length},
		{"1e400 m", units.Length}, {"10ft 6", units.Length}, {"ft in", units.Length}, {"5 m", units.Force},
	}
	for _, c := range bad {
		if _, err := units.Parse(c.text, c.kind); !errors.Is(err, units.ErrUnit) {
			t.Errorf("Parse(%q, %v) gave %v; want ErrUnit", c.text, c.kind, err)
		}
	}
}

func TestMustParse(t *testing.T) {
	if units.MustParse("300 mm", units.Length) != 0.3 {
		t.Error("MustParse")
	}
	defer func() {
		if recover() == nil {
			t.Error("MustParse did not panic on a bad length")
		}
	}()
	units.MustParse("long", units.Length)
}

func TestFormatting(t *testing.T) {
	checks := map[string]string{
		units.Metres(6.12345):     "6.123 m",
		units.Metres(-0.0001):     "0.000 m",
		units.Millimetres(0.4504): "450 mm",
		units.Kilonewtons(123.45): "123.5 kN",
		units.Tonnes(98.0665):     "10.0 t",
		units.Degrees(29.96):      "30.0°",
	}
	for got, want := range checks {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if !near(units.DegreesOf(units.Radians(37)), 37) || units.Kind(99).String() != "" || units.Angle.String() != "angle" {
		t.Error("angle conversions or kind names")
	}
}

func TestFeetAndInches(t *testing.T) {
	good := map[string]float64{
		"10ft 6in":   3.2004,
		"10 ft 6 in": 3.2004,
		"10FT 6IN":   3.2004,
		"0ft 9in":    0.2286,
		"-10ft 6in":  -3.2004,
		"1in":        0.0254,
	}
	for text, want := range good {
		if got, err := units.Parse(text, units.Length); err != nil || math.Abs(got-want) > 1e-12 {
			t.Errorf("Parse(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	// the fuzzer found text whose part before "ft" holds "ft" and "in" again, which once
	// sent the reader round in circles until the stack ran out
	for _, text := range []string{"inft", "\xd9inftin\xb2", "inftinft", "6in 10ft", "10ft -6in", "10ft +6in", "2ft 1ft", "ftin", "10ft6in3in"} {
		if _, err := units.Parse(text, units.Length); !errors.Is(err, units.ErrUnit) {
			t.Errorf("Parse(%q) gave %v; want ErrUnit", text, err)
		}
	}
	if _, err := units.Parse("10ft 6in", units.Force); !errors.Is(err, units.ErrUnit) {
		t.Error("feet and inches are no force")
	}
}
