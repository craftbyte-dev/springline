package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/design"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("new", command{
		summary: "start a bridge file from the span and rise, the ring sized by Rankine's rule",
		usage:   "springline new --span 8 m [--rise 2 m] [--shape segmental] [--name NAME] [--thickness 450 mm] [--out FILE]",
		run:     newCommand,
	})
}

// newFile is the bridge file `new` writes: only the fields it fills in, in the order a
// person reads them.
type newFile struct {
	Name string `json:"name"`
	Arch struct {
		Shape string `json:"shape"`
		Span  string `json:"span"`
		Rise  string `json:"rise,omitempty"`
	} `json:"arch"`
	Ring struct {
		Thickness string `json:"thickness"`
		Width     string `json:"width"`
		Masonry   string `json:"masonry"`
	} `json:"ring"`
	Fill struct {
		Depth     string `json:"depth"`
		Material  string `json:"material"`
		Surfacing string `json:"surfacing"`
		Road      string `json:"road"`
	} `json:"fill"`
	Analysis struct {
		Voussoirs int `json:"voussoirs"`
	} `json:"analysis"`
}

func (n newFile) text() ([]byte, error) {
	data, err := json.MarshalIndent(n, "", "  ")
	return append(data, '\n'), err
}

func newCommand(e env, args []string) error {
	fset := flags("new")
	name := fset.String("name", "New Bridge", "the bridge's name")
	shape := fset.String("shape", "segmental", "the shape of the arch")
	spanText := fset.String("span", "", "the clear span")
	riseText := fset.String("rise", "", "the rise of the soffit, not for semicircular or pointed arches")
	thicknessText := fset.String("thickness", "", "the ring, sized by Rankine's rule if left out")
	width := fset.String("width", "6 m", "the width of the barrel")
	masonry := fset.String("masonry", "sandstone", "the masonry of the ring")
	out := fset.String("out", "", "write to this file, which must not be there already")
	files, err := manyFiles(fset, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("new takes no bridge file; give --out to write one")
	}
	if *spanText == "" {
		return usagef("give --span, the clear span of the arch")
	}
	var n newFile
	n.Name = *name
	n.Arch.Shape, n.Arch.Span, n.Arch.Rise = *shape, *spanText, *riseText
	n.Ring.Width, n.Ring.Masonry = *width, *masonry
	n.Fill.Depth, n.Fill.Material, n.Fill.Surfacing, n.Fill.Road = "500 mm", "granular", "100 mm", "asphalt"
	n.Analysis.Voussoirs = 24
	n.Ring.Thickness = *thicknessText
	if n.Ring.Thickness == "" {
		// read the shape first with a ring of a millimetre, to size the real one from it
		n.Ring.Thickness = "1 mm"
		data, err := n.text()
		if err != nil {
			return err
		}
		b, err := config.Parse(data, "new")
		if err != nil {
			return usagef("%v", err)
		}
		n.Ring.Thickness = units.Millimetres(design.RoundUp(design.Rankine(crownRadius(b)), 0.025))
	}
	data, err := n.text()
	if err != nil {
		return err
	}
	b, err := config.Parse(data, "new")
	if err != nil {
		return usagef("%v", err)
	}
	if *out == "" {
		_, err := e.stdout.Write(data)
		return err
	}
	f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s is there already; springline new will not write over it", *out)
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "wrote %s: a %s arch of %s with a %s ring\n", *out, b.Shape.Kind, units.Metres(b.Shape.Span), units.Millimetres(b.Loads.Ring.Thickness))
	return nil
}

// crownRadius is the radius of the soffit at the crown, which Rankine's rule sizes the
// ring by: the arcs' own for a pointed arch, whose crown is a corner, or else that of the
// circle through three points of the soffit close about the crown.
func crownRadius(b config.Bridge) float64 {
	s := b.Shape
	if s.Pointed {
		return s.Radius
	}
	const h = 1e-3
	p, q, r := s.Point(0.5-h), s.Point(0.5), s.Point(0.5+h)
	a, c, d := geom.Dist(p, q), geom.Dist(q, r), geom.Dist(p, r)
	twice := math.Abs(q.Sub(p).Cross(r.Sub(p)))
	if twice == 0 {
		return math.Inf(1)
	}
	return a * c * d / (2 * twice)
}
