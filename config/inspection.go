package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/springline/survey"
	"github.com/craftbyte-dev/springline/units"
)

// Inspection is the record of the last visit, as the bridge file gives it.
type Inspection struct {
	// Date is the day of the visit, written 2025-03-04.
	Date string `json:"date"`
	By   string `json:"by"`
	// Cracks are written POSITION:FACE, such as "2.1 m:soffit".
	Cracks []string `json:"cracks"`
	Notes  string   `json:"notes"`
}

// Inspected is the visit read and checked.
type Inspected struct {
	Date   time.Time
	By     string
	Cracks []survey.Crack
	Notes  string
}

func (in Inspection) read(span float64) (*Inspected, error) {
	out := &Inspected{By: strings.TrimSpace(in.By), Notes: strings.TrimSpace(in.Notes)}
	if strings.TrimSpace(in.Date) == "" {
		return nil, fail("inspection.date", "is needed, written 2025-03-04")
	}
	d, err := time.Parse(time.DateOnly, strings.TrimSpace(in.Date))
	if err != nil {
		return nil, fail("inspection.date", "%q is not a date written 2025-03-04", in.Date)
	}
	out.Date = d
	length := func(s string) (float64, error) { return units.Parse(s, units.Length) }
	for i, text := range in.Cracks {
		c, err := survey.ParseCrack(text, length)
		if err != nil {
			return nil, fail(fmt.Sprintf("inspection.cracks[%d]", i), "%v", err)
		}
		// a crack in the ring lies over the span, or the back of a springing just past it
		if c.X < -span/4 || c.X > span*5/4 {
			return nil, fail(fmt.Sprintf("inspection.cracks[%d]", i), "%g m is off a span of %g m", c.X, span)
		}
		out.Cracks = append(out.Cracks, c)
	}
	return out, nil
}

// Summary is the visit in a line.
func (in Inspected) Summary() string {
	s := "inspected " + in.Date.Format(time.DateOnly)
	if in.By != "" {
		s += " by " + in.By
	}
	switch len(in.Cracks) {
	case 0:
		s += ": no cracks recorded"
	case 1:
		s += ": 1 crack recorded"
	default:
		s += fmt.Sprintf(": %d cracks recorded", len(in.Cracks))
	}
	return s
}
