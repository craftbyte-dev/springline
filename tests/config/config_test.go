package config_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

const millLane = `{
  "name": "Mill Lane Bridge",
  "arch": {"shape": "segmental", "span": "8 m", "rise": "2 m"},
  "ring": {"thickness": "450 mm", "width": "6 m", "masonry": "sandstone"},
  "fill": {"depth": "500 mm", "material": "granular", "surfacing": "100 mm", "road": "asphalt"},
  "analysis": {"voussoirs": 30}
}`

func TestReadingABridge(t *testing.T) {
	b, err := config.Parse([]byte(millLane), "mill.json")
	if err != nil {
		t.Fatal(err)
	}
	if b.Name != "Mill Lane Bridge" || b.Shape.Kind != "segmental" || !testkit.Close(b.Shape.Span, 8) || !testkit.Close(b.Shape.Rise, 2) {
		t.Errorf("%+v", b)
	}
	l := b.Loads
	if !testkit.Close(l.Ring.Thickness, 0.45) || !testkit.Close(l.Ring.Width, 6) || l.Ring.UnitWeight != 23 || l.Voussoirs != 30 {
		t.Errorf("ring %+v", l.Ring)
	}
	if !testkit.Close(l.FillAtCrown, 0.5) || l.FillWeight != 20 || !testkit.Close(l.Surfacing, 0.1) || l.SurfacingWeight != 23 || !testkit.Close(l.Dispersal, 26.6) {
		t.Errorf("fill %+v", l)
	}
	if !testkit.Close(b.EffectiveWidth, 2.3) {
		t.Errorf("effective width %v", b.EffectiveWidth)
	}
}

func TestDefaultsAndOtherShapes(t *testing.T) {
	semi := `{"arch": {"shape": "semicircular", "span": "6 m"}, "ring": {"thickness": "0.5"}}`
	b, err := config.Parse([]byte(semi), "s.json")
	if err != nil || b.Shape.Kind != "semicircular" || b.Name != "arch" || b.Loads.Voussoirs != 24 || !testkit.Close(b.EffectiveWidth, 1) {
		t.Errorf("%+v %v", b, err)
	}
	for _, shape := range []string{"pointed", "elliptical", "parabolic", "catenary", "three-centred"} {
		text := `{"arch": {"shape": "` + shape + `", "span": "6 m", "rise": "2 m"}, "ring": {"thickness": "0.5", "width": "4 m"}}`
		if b, err := config.Parse([]byte(text), "x.json"); err != nil || b.Shape.Kind != shape {
			t.Errorf("%s: %v", shape, err)
		}
	}
	gothic := `{"arch": {"shape": "pointed", "span": "6 m", "radius": "4 m"}, "ring": {"thickness": "0.5"}}`
	if b, err := config.Parse([]byte(gothic), "g.json"); err != nil || !testkit.Close(b.Shape.Radius, 4) {
		t.Errorf("gothic %v", err)
	}
}

func TestComplaintsNameTheField(t *testing.T) {
	cases := map[string]string{
		`{"arch": {"span": "8 m", "rise": "2 m"}}`:                                                                                "ring.thickness: is needed",
		`{"arch": {"span": "far"}}`:                                                                                               "arch.span:",
		`{"arch": {"shape": "horseshoe", "span": "8", "rise": "2"}}`:                                                              `arch.shape: "horseshoe" is not`,
		`{"arch": {"span": "8", "rise": "5"}, "ring": {"thickness": "0.4"}}`:                                                      "arch: arch shape: a segmental arch",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4", "masonry": "marble"}}`:                                 "ring.masonry: no masonry",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"material": "peat"}}`:                        "fill.material: no fill",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"road": "grass"}}`:                           "fill.road: no surfacing",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "-1"}}`:                                                       "ring: arch shape",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"depth": "0.2", "surfacing": "0.3"}}`:        "fill: load",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4", "width": "3"}, "analysis": {"effectiveWidth": "4 m"}}`: "analysis.effectiveWidth: 4 m is not within",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "colour": "grey"}`:                                    "colour: is not a field",
		`{"arch": {"span": 8}}`: "arch.span: expected string",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4", "width": "x"}}`:                           "ring.width:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4", "unitWeight": "heavy"}}`:                  "ring.unitWeight:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"depth": "deep"}}`:              "fill.depth:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"unitWeight": "1 m"}}`:          "fill.unitWeight:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"surfacing": "thin"}}`:          "fill.surfacing:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "fill": {"dispersal": "steep"}}`:         "fill.dispersal:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "analysis": {"effectiveWidth": "wide"}}`: "analysis.effectiveWidth:",
		`{"arch": {"shape": "pointed", "span": "8", "radius": "x"}, "ring": {"thickness": "0.4"}}`:                   "arch.radius:",
		`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}} trailing`:                                "b.json:1:68: something follows",
	}
	for text, want := range cases {
		_, err := config.Parse([]byte(text), "b.json")
		if !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  gave %v, want %q", text, err, want)
		}
	}
}

func TestSyntaxErrorsGiveLineAndColumn(t *testing.T) {
	text := "{\n  \"name\": \"x\",\n  \"arch\": {\"span\" \"8 m\"}\n}"
	_, err := config.Parse([]byte(text), "b.json")
	if err == nil || !strings.Contains(err.Error(), "b.json:3:19:") {
		t.Errorf("%v", err)
	}
	if _, err := config.Parse([]byte("\xef\xbb\xbf"+millLane), "bom.json"); err != nil {
		t.Errorf("a byte order mark: %v", err)
	}
}

func TestReadingFromDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mill.json")
	if err := os.WriteFile(path, []byte(millLane), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := config.Read(path); err != nil || b.Name != "Mill Lane Bridge" {
		t.Errorf("%v", err)
	}
	if _, err := config.Read(filepath.Join(t.TempDir(), "none.json")); !errors.Is(err, config.ErrConfig) {
		t.Errorf("a missing file: %v", err)
	}
}

func TestStrengthFromUnitsAndMortar(t *testing.T) {
	text := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "engineering brick", "unitStrength": "50 N/mm2", "mortarStrength": "5 N/mm2"`, 1)
	b, err := config.Parse([]byte(text), "b.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := 0.55 * math.Pow(50, 0.7) * math.Pow(5, 0.3) * 1000; math.Abs(b.Masonry.Strength-want) > 1e-6 {
		t.Errorf("%v, want %v", b.Masonry.Strength, want)
	}
	given := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "strength": "12 MPa"`, 1)
	if b, _ := config.Parse([]byte(given), "b.json"); b.Masonry.Strength != 12000 {
		t.Errorf("given strength %v", b.Masonry.Strength)
	}
	for _, bad := range []string{`"unitStrength": "50 N/mm2"`, `"mortarStrength": "5 N/mm2"`, `"unitStrength": "hard", "mortarStrength": "5 N/mm2"`} {
		text := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", `+bad, 1)
		if _, err := config.Parse([]byte(text), "b.json"); !errors.Is(err, config.ErrConfig) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestSkewArches(t *testing.T) {
	skewed := func(angle string) string {
		return strings.Replace(millLane, `"rise": "2 m"`, `"rise": "2 m", "skew": "`+angle+`"`, 1)
	}
	b, err := config.Parse([]byte(skewed("30 deg")), "b.json")
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Close(b.Skew, 30) || math.Abs(b.SkewSpan()-8/math.Cos(math.Pi/6)) > 1e-9 || b.MexeSpan() != b.SkewSpan() || b.Mexe.Span != b.SkewSpan() {
		t.Errorf("skew %v, span on the skew %v, MEXE span %v", b.Skew, b.SkewSpan(), b.Mexe.Span)
	}
	slight, _ := config.Parse([]byte(skewed("10")), "b.json")
	if slight.MexeSpan() != 8 {
		t.Errorf("a slight skew keeps the square span: %v", slight.MexeSpan())
	}
	for _, bad := range []string{"70", "-5", "oblique"} {
		if _, err := config.Parse([]byte(skewed(bad)), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), "arch.skew") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestBackingFromTheFile(t *testing.T) {
	text := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "backing": "1.5 m"`, 1)
	b, err := config.Parse([]byte(text), "b.json")
	if err != nil || !testkit.Close(b.Loads.Backing, 1.5) || b.Loads.BackingWeight != 23 {
		t.Errorf("%+v %v", b.Loads, err)
	}
	bad := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "backing": "solid"`, 1)
	if _, err := config.Parse([]byte(bad), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), "fill.backing") {
		t.Errorf("%v", err)
	}
}

func TestMortarLoss(t *testing.T) {
	lost := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "mortarLoss": "50 mm"`, 1)
	b, err := config.Parse([]byte(lost), "b.json")
	if err != nil {
		t.Fatal(err)
	}
	whole, _ := config.Parse([]byte(millLane), "b.json")
	if !testkit.Close(b.Loads.Ring.Thickness, 0.4) || !testkit.Close(b.MortarLoss, 0.05) || !testkit.Close(b.Loads.RoadLevel(), whole.Loads.RoadLevel()) {
		t.Errorf("ring %v, loss %v, road %v against %v", b.Loads.Ring.Thickness, b.MortarLoss, b.Loads.RoadLevel(), whole.Loads.RoadLevel())
	}
	for _, bad := range []string{"300 mm", "-1 mm", "deep"} {
		text := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "mortarLoss": "`+bad+`"`, 1)
		if _, err := config.Parse([]byte(text), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), "ring.mortarLoss") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestRoadDispersal(t *testing.T) {
	text := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "roadDispersal": "45 deg"`, 1)
	b, err := config.Parse([]byte(text), "b.json")
	if err != nil || b.Loads.SurfacingDispersal != 45 {
		t.Errorf("%v %v", b.Loads.SurfacingDispersal, err)
	}
	bad := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "roadDispersal": "steep"`, 1)
	if _, err := config.Parse([]byte(bad), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), "fill.roadDispersal") {
		t.Errorf("%v", err)
	}
	steep := strings.Replace(millLane, `"surfacing": "100 mm"`, `"surfacing": "100 mm", "roadDispersal": "89"`, 1)
	if _, err := config.Parse([]byte(steep), "b.json"); !errors.Is(err, config.ErrConfig) {
		t.Errorf("%v", err)
	}
}

func TestVehiclesInTheFile(t *testing.T) {
	text := strings.Replace(millLane, `"analysis": {"voussoirs": 30}`, `"analysis": {"voussoirs": 30},
  "vehicles": [
    {"name": "milk tanker", "axles": ["7 t", "11.5 t", "8 t"], "gaps": ["3.4 m", "1.35 m"]},
    {"name": "tractor", "axles": ["40 kN", "60 kN"], "gaps": ["2.6 m"]}
  ]`, 1)
	b, err := config.Parse([]byte(text), "b.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Vehicles) != 2 || b.Vehicles[1].Name != "tractor" || b.Vehicles[1].Weight() != 100 {
		t.Fatalf("%+v", b.Vehicles)
	}
	if !testkit.Within(b.Vehicles[0].Weight(), 26.5*9.80665, 1e-9) || b.Vehicles[0].Length() != 4.75 {
		t.Errorf("%+v", b.Vehicles[0])
	}
	plain, _ := config.Parse([]byte(millLane), "b.json")
	if len(plain.Vehicles) != 0 {
		t.Errorf("a file with no vehicles: %v", plain.Vehicles)
	}
	bad := map[string]string{
		`{"name": "44T artic", "axles": ["7 t"], "gaps": []}`:                                            `vehicles[0].name: "44T artic" is a vehicle every bridge knows`,
		`{"name": "cart", "axles": ["heavy"], "gaps": []}`:                                               "vehicles[0].axles[0]:",
		`{"name": "cart", "axles": ["1 t", "1 t"], "gaps": ["far"]}`:                                     "vehicles[0].gaps[0]:",
		`{"name": "cart", "axles": ["1 t", "1 t"], "gaps": []}`:                                          "vehicles[0]: the cart has 2 axles",
		`{"name": "cart", "axles": ["1 t"], "gaps": []}, {"name": "Cart", "axles": ["2 t"], "gaps": []}`: `vehicles[1].name: "Cart" is given twice`,
		`{"name": "cart", "axles": ["1 t"], "wheels": 4}`:                                                "wheels: is not a field",
	}
	for v, want := range bad {
		text := strings.Replace(millLane, `"analysis": {"voussoirs": 30}`, `"analysis": {"voussoirs": 30}, "vehicles": [`+v+`]`, 1)
		if _, err := config.Parse([]byte(text), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  gave %v, want %q", v, err, want)
		}
	}
}

func TestAnInspectionInTheFile(t *testing.T) {
	text := strings.Replace(millLane, `"analysis": {"voussoirs": 30}`, `"analysis": {"voussoirs": 30},
  "inspection": {"date": "2025-03-04", "by": " A. Mason ", "cracks": ["4 m:soffit", "1200 mm:back"], "notes": "spalling at the left haunch"}`, 1)
	b, err := config.Parse([]byte(text), "b.json")
	if err != nil {
		t.Fatal(err)
	}
	in := b.Inspection
	if in == nil || in.Date.Format("2006-01-02") != "2025-03-04" || in.By != "A. Mason" || len(in.Cracks) != 2 || !in.Cracks[0].Soffit || in.Cracks[1].X != 1.2 {
		t.Fatalf("%+v", in)
	}
	if s := in.Summary(); s != "inspected 2025-03-04 by A. Mason: 2 cracks recorded" {
		t.Errorf("%q", s)
	}
	plain, _ := config.Parse([]byte(millLane), "b.json")
	if plain.Inspection != nil {
		t.Error("a file with no inspection")
	}
	bad := map[string]string{
		`{"by": "me"}`:                                  "inspection.date: is needed",
		`{"date": "4 March 2025"}`:                      `inspection.date: "4 March 2025" is not a date`,
		`{"date": "2025-03-04", "cracks": ["4 m"]}`:     "inspection.cracks[0]: survey",
		`{"date": "2025-03-04", "cracks": ["30:back"]}`: "inspection.cracks[0]: 30 m is off a span of 8 m",
		`{"date": "2025-03-04", "weather": "wet"}`:      "weather: is not a field",
	}
	for v, want := range bad {
		text := strings.Replace(millLane, `"analysis": {"voussoirs": 30}`, `"analysis": {"voussoirs": 30}, "inspection": `+v, 1)
		if _, err := config.Parse([]byte(text), "b.json"); !errors.Is(err, config.ErrConfig) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  gave %v, want %q", v, err, want)
		}
	}
	for n, want := range map[int]string{0: ": no cracks recorded", 1: ": 1 crack recorded"} {
		one := config.Inspected{Date: in.Date, Cracks: in.Cracks[:n]}
		if s := one.Summary(); s != "inspected 2025-03-04"+want {
			t.Errorf("%q", s)
		}
	}
}
