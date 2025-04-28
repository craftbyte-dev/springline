package config

import (
	"errors"
	"strings"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/units"
)

func (f File) shape(span float64) (*arch.Shape, error) {
	kind := strings.ToLower(orDefault(f.Arch.Shape, "segmental"))
	rise, err := quantity("arch.rise", f.Arch.Rise, units.Length, 0, kind != "semicircular" && kind != "pointed")
	if err != nil {
		return nil, err
	}
	var s *arch.Shape
	switch kind {
	case "segmental":
		s, err = arch.Segmental(span, rise)
	case "semicircular":
		s, err = arch.Semicircular(span)
	case "pointed":
		var radius float64
		radius, err = quantity("arch.radius", f.Arch.Radius, units.Length, span, false)
		if err == nil {
			s, err = arch.Pointed(span, radius)
		}
	case "elliptical":
		s, err = arch.Elliptical(span, rise)
	case "parabolic":
		s, err = arch.Parabolic(span, rise)
	case "catenary":
		s, err = arch.Catenary(span, rise)
	case "three-centred", "three-centered", "basket":
		s, err = arch.ThreeCentred(span, rise, 60)
	default:
		return nil, fail("arch.shape", "%q is not segmental, semicircular, pointed, elliptical, parabolic, three-centred or catenary", f.Arch.Shape)
	}
	if err != nil {
		var ce interface{ Unwrap() error }
		if errors.As(err, &ce) && errors.Is(err, ErrConfig) {
			return nil, err
		}
		return nil, fail("arch", "%v", err)
	}
	return s, nil
}
