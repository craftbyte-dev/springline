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
}
