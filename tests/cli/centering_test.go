package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestCentering(t *testing.T) {
	semi := `{"name": "Tunnel Arch", "arch": {"shape": "semicircular", "span": "6 m"}, "ring": {"thickness": "450 mm"}, "analysis": {"voussoirs": 18}}`
	r := run("centering", "--ribs", "1.5 m", bridgeFile(t, semi))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"beds slide above 30.0°", "4 voussoirs at each springing stand", "ribs at 1.500 m carry"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	if strings.Count(r.out, "\n") != 1+1+18+3 {
		t.Errorf("%s", r.out)
	}
	for _, bad := range [][]string{{"--ribs", "close"}, {"--ribs", "0"}, {"--friction", "95"}} {
		if r := run(append(append([]string{"centering"}, bad...), bridgeFile(t, semi))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
