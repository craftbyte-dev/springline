package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestTemplates(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("templates", path)
	if r.code != cli.OK || !strings.Contains(r.out, "12 templates for 24 voussoirs") {
		t.Fatalf("%+v", r)
	}
	c := run("templates", "--csv", "--course", "750 mm", path)
	lines := strings.Split(strings.TrimSpace(c.out), "\n")
	if len(lines) != 25 || !strings.HasPrefix(lines[0], "voussoir,same as,soffit mm") || !strings.HasPrefix(lines[24], "24,1,") {
		t.Errorf("%v", lines)
	}
	if r := run("templates", "--course", "long", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, "stones across the barrel") || !strings.Contains(r.out, "the heaviest stone, voussoir") {
		t.Errorf("no lifting: %s", r.out)
	}
	if strings.Count(lines[1], ",") != 11 || !strings.HasSuffix(lines[0], ",lift kg") {
		t.Errorf("no lift column: %s", lines[1])
	}
	light := run("templates", "--crane", "20t", path)
	heavy := run("templates", "--crane", "0.05t", path)
	if light.code != cli.OK || heavy.code != cli.Findings || !strings.Contains(heavy.out, "too heavy for a ") {
		t.Errorf("%+v\n%+v", light, heavy)
	}
	if r := run("templates", "--crane", "heavy", path); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
