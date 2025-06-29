package survey_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/survey"
)

// FuzzParseCrack throws any text at the crack reader: it reads a crack or says why not,
// never both, and a crack it reads is on one face at a finite place.
func FuzzParseCrack(f *testing.F) {
	for _, s := range []string{"2.1:soffit", "4 m:back", "1200 mm:Extrados", ":", "2.1", "x:soffit", "1e400:back", "-3:intrados"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		c, err := survey.ParseCrack(text, length)
		if err != nil {
			if !errors.Is(err, survey.ErrSurvey) {
				t.Fatalf("%q: an error that is not a survey error: %v", text, err)
			}
			if c != (survey.Crack{}) {
				t.Fatalf("%q: a crack and an error both: %+v", text, c)
			}
			return
		}
		if math.IsNaN(c.X) || math.IsInf(c.X, 0) {
			t.Fatalf("%q: a crack at %v", text, c.X)
		}
		_, face, _ := strings.Cut(text, ":")
		face = strings.ToLower(strings.TrimSpace(face))
		if c.Soffit != (face == "soffit" || face == "intrados") {
			t.Fatalf("%q: read as soffit %v", text, c.Soffit)
		}
	})
}
