package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func withAbutment(abutment string) string {
	return strings.Replace(millLane, `"analysis"`, `"abutment": `+abutment+`, "analysis"`, 1)
}

func TestAbutmentChecks(t *testing.T) {
	path := bridgeFile(t, withAbutment(`{"height": "2.5 m", "base": "3 m", "top": "2 m", "friction": 0.75, "bearing": "400 kPa", "backing": "30 kN"}`))
	r := run("abutment", path)
	if r.code != cli.OK || strings.Count(r.out, "springing") != 1 || !strings.Contains(r.out, "left") || !strings.Contains(r.out, "right") {
		t.Fatalf("%+v", r)
	}
	for _, line := range []string{"middle", "least"} {
		if r := run("abutment", "--line", line, path); r.code != cli.OK {
			t.Errorf("%s: %+v", line, r)
		}
	}
	// an axle on the span pushes harder, and this abutment then falls short on sliding
	if r := run("abutment", "--axle", "2:11.5t", path); r.code != cli.Findings || strings.Count(r.out, "fails") != 2 {
		t.Errorf("with an axle: %+v", r)
	}
}

func TestAThinAbutmentFails(t *testing.T) {
	path := bridgeFile(t, withAbutment(`{"height": "4 m", "base": "0.6 m", "friction": 0.5}`))
	r := run("abutment", path)
	if r.code != cli.Findings || !strings.Contains(r.out, "fails") || !strings.Contains(r.out, "wanted 2.00 against overturning") {
		t.Errorf("%+v", r)
	}
}

func TestAbutmentMistakes(t *testing.T) {
	if r := run("abutment", bridgeFile(t, millLane)); r.code != cli.Failed || !strings.Contains(r.err, "describes no abutment") {
		t.Errorf("%+v", r)
	}
	ok := bridgeFile(t, withAbutment(`{"height": "2.5 m", "base": "3 m"}`))
	if r := run("abutment", "--line", "sideways", ok); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	cases := map[string]string{
		`{"base": "3 m"}`: "abutment.height: is needed",
		`{"height": "2 m", "base": "3 m", "masonry": "ice"}`:  "abutment.masonry",
		`{"height": "2 m", "base": "3 m", "top": "4 m"}`:      "abutment: abutment",
		`{"height": "2 m", "base": "3 m", "bearing": "firm"}`: "abutment.bearing",
	}
	for abut, want := range cases {
		if r := run("abutment", bridgeFile(t, withAbutment(abut))); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", abut, r)
		}
	}
}
