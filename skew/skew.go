// Package skew sets out the courses of a skew arch by the helicoidal method, the one most
// skew bridges of brick and stone were built to: the soffit is laid flat as a rectangle,
// the length of the soffit round by the length of the barrel, and the bed joints are drawn
// straight across it square to the line joining the springings of each face, so that the
// thrust runs square to the beds where it matters, across the middle of the ring.
package skew

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
)

// ErrSkew is wrapped by every error from a skew arch that cannot be set out.
var ErrSkew = errors.New("skew")

// Hard is the skew past which the helicoidal method's courses twist so much across the
// ring that the beds at the springings lean far from square to the thrust, degrees.
const Hard = 45

// Setting is the setting out of the courses.
type Setting struct {
	// Angle is the skew, degrees: between the road and the square across the span.
	Angle float64
	// Square is the span square across, and Along the span measured along the road.
	Square, Along float64
	// Offset is how far along the barrel one springing of a face lies from the other.
	Offset float64
	// Soffit is the length of the soffit round the arch, the width of the development.
	Soffit float64
	// Coursing is the angle of the bed joints to the springing line, degrees.
	Coursing float64
	// Face is the length of the face line on the development, and Courses how many
	// courses of the given width meet it.
	Face    float64
	Courses int
}

// SetOut works out the courses of an arch skewed by `angle` degrees, laid in courses
// `course` wide, a brick or a stone and its joint.
func SetOut(s *arch.Shape, angle, course float64) (Setting, error) {
	switch {
	case s == nil:
		return Setting{}, fmt.Errorf("%w: no arch", ErrSkew)
	case !(angle >= 0 && angle < 90):
		return Setting{}, fmt.Errorf("%w: a skew of %g degrees", ErrSkew, angle)
	case !(course > 0) || math.IsInf(course, 0):
		return Setting{}, fmt.Errorf("%w: courses %g m wide", ErrSkew, course)
	}
	a := angle * math.Pi / 180
	out := Setting{Angle: angle, Square: s.Span, Along: s.Span / math.Cos(a), Offset: s.Span * math.Tan(a), Soffit: s.Length()}
	// the beds run square to the face line, which climbs Offset along the barrel while it
	// crosses Soffit round the arch
	out.Coursing = math.Atan2(out.Offset, out.Soffit) * 180 / math.Pi
	out.Face = math.Hypot(out.Soffit, out.Offset)
	out.Courses = int(math.Round(out.Face / course))
	return out, nil
}

// Hard is true for a skew past Hard, which wants an engineer who has built one.
func (s Setting) Hard() bool { return s.Angle > Hard }
