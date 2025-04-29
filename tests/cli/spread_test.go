package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestSpread(t *testing.T) {
	r := run("spread", bridgeFile(t, millLane))
	if r.code != cli.OK || !strings.Contains(r.out, "abutments spreading, the least thrust") || !strings.Contains(r.out, "a crack opens at the soffit") {
		t.Fatalf("%+v", r)
	}
	if r := run("spread", "--near", "0.7", bridgeFile(t, millLane)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
