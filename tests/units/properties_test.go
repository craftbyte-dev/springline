package units_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/units"
)

// Old drawings give spans in feet and inches written every way a clerk could; each reads
// as the feet and the inches added, the inches never taken for another pair.
func TestFeetAndInchesWrittenAnyWay(t *testing.T) {
	rng := rand.New(rand.NewPCG(10, 6))
	forms := []string{"%dft %gin", "%d ft %g in", "%dFT %gIN", "%dft%gin", " %d ft  %g in "}
	for i := 0; i < 400; i++ {
		feet := rng.IntN(120)
		inches := math.Round(rng.Float64()*1190) / 100 // under a foot, to a hundredth
		form := forms[i%len(forms)]
		text := fmt.Sprintf(form, feet, inches)
		want := float64(feet)*0.3048 + inches*0.0254
		got, err := units.Parse(text, units.Length)
		if err != nil || math.Abs(got-want) > 1e-9 {
			t.Errorf("Parse(%q) = %v, %v; want %v", text, got, err, want)
		}
		// and backwards the inches come first, which is not how anyone writes it
		back := strings.TrimSpace(fmt.Sprintf("%gin %dft", inches, feet))
		if _, err := units.Parse(back, units.Length); err == nil {
			t.Errorf("Parse(%q) read inches before feet", back)
		}
	}
}
