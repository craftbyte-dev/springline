package survey_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/survey"
	"github.com/craftbyte-dev/springline/units"
)

func length(s string) (float64, error) { return units.Parse(s, units.Length) }

func TestReadingCracks(t *testing.T) {
	c, err := survey.ParseCrack("2100 mm:Soffit", length)
	if err != nil || c != (survey.Crack{X: 2.1, Soffit: true}) {
		t.Errorf("%+v %v", c, err)
	}
	if c, _ := survey.ParseCrack("4:extrados", length); c != (survey.Crack{X: 4}) || c.String() != "4.00 m in the back" {
		t.Errorf("%+v %s", c, c)
	}
	for _, bad := range []string{"2.1", "far:soffit", "2:side"} {
		if _, err := survey.ParseCrack(bad, length); !errors.Is(err, survey.ErrSurvey) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

var spreading = survey.Pattern{Cause: "spreading", Cracks: []survey.Crack{{X: 0.6}, {X: 4, Soffit: true}, {X: 7.4}}}
var traffic = survey.Pattern{Cause: "traffic", Cracks: []survey.Crack{{X: 0.3}, {X: 2, Soffit: true}, {X: 5}, {X: 7.8, Soffit: true}}}

func TestMatchingAPattern(t *testing.T) {
	found := []survey.Crack{{X: 3.8, Soffit: true}, {X: 4.3, Soffit: true}, {X: 6, Soffit: true}}
	f := survey.Match(found, spreading, 0.5)
	// one pattern crack answers for one found crack only, the nearer
	if len(f.Explained) != 1 || f.Explained[0].X != 3.8 || len(f.Unexplained) != 2 || len(f.Missing) != 2 {
		t.Errorf("%+v", f)
	}
	if !(f.Distance > 0.19 && f.Distance < 0.21) {
		t.Errorf("distance %v", f.Distance)
	}
	// a crack on the other face does not answer
	if f := survey.Match([]survey.Crack{{X: 4}}, spreading, 0.5); len(f.Explained) != 0 || len(f.Missing) != 3 {
		t.Errorf("%+v", f)
	}
}

func TestTheBestFitComesFirst(t *testing.T) {
	found := []survey.Crack{{X: 2.2, Soffit: true}, {X: 7.6, Soffit: true}}
	fits, err := survey.Best(found, []survey.Pattern{spreading, traffic}, 0.5)
	if err != nil || fits[0].Pattern.Cause != "traffic" || len(fits[0].Explained) != 2 {
		t.Fatalf("%+v %v", fits, err)
	}
	// with one crack each, the pattern leaving fewer of its own cracks unanswered wins
	fits, _ = survey.Best([]survey.Crack{{X: 4.1, Soffit: true}, {X: 2.1, Soffit: true}}, []survey.Pattern{traffic, spreading}, 0.3)
	if fits[0].Pattern.Cause != "spreading" {
		t.Errorf("%+v", fits)
	}
	if _, err := survey.Best(nil, []survey.Pattern{spreading}, 0.5); err == nil || !strings.Contains(err.Error(), "no cracks") {
		t.Error("no cracks")
	}
	if _, err := survey.Best(found, nil, 0); !errors.Is(err, survey.ErrSurvey) {
		t.Error("no tolerance")
	}
}
