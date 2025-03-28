package svg_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/svg"
)

// wellFormed parses the document and counts its elements by name.
func wellFormed(t *testing.T, doc string) map[string]int {
	t.Helper()
	counts := map[string]int{}
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				return counts
			}
			t.Fatalf("%v\n%s", err, doc)
		}
		if s, ok := tok.(xml.StartElement); ok {
			counts[s.Name.Local]++
		}
	}
}

func TestDrawingARing(t *testing.T) {
	s, _ := arch.Segmental(8, 2)
	r, _ := arch.NewRing(s, 0.45, 6, 22)
	d := svg.New("Mill Lane <Bridge>", 800)
	d.Ring(r, r.Voussoirs(12), 2.95)
	d.Line([]geom.Point{geom.P(0, 0.2), geom.P(4, 2.2), geom.P(8, 0.2)}, "stroke:red")
	d.Dot(geom.P(4, 2.4), 4, "fill:blue")
	d.Label(geom.P(4, 3), "crown & key", "font-size:12px")
	doc := d.String()
	counts := wellFormed(t, doc)
	if counts["polygon"] != 12 || counts["polyline"] != 3 || counts["circle"] != 1 || counts["text"] != 1 {
		t.Errorf("%v", counts)
	}
	if !strings.Contains(doc, "<title>Mill Lane &lt;Bridge&gt;</title>") || !strings.Contains(doc, "crown &amp; key") {
		t.Errorf("%s", doc[:200])
	}
	if !strings.Contains(doc, `width="800.0"`) {
		t.Error("width")
	}
}

func TestAnEmptyDrawing(t *testing.T) {
	counts := wellFormed(t, svg.New("nothing", 100).String())
	if counts["svg"] != 1 || counts["title"] != 1 {
		t.Errorf("%v", counts)
	}
}
