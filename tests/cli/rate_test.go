package cli_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestRate(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("rate", "--step", "1", path)
	if r.code != cli.OK || !strings.Contains(r.out, "fails at 3.30 times") || !strings.Contains(r.out, "the heaviest allowed is the") {
		t.Fatalf("%+v", r)
	}
	if strings.Count(r.out, " allowed")+strings.Count(r.out, "not allowed") < 6 {
		t.Errorf("%s", r.out)
	}
	strict := run("rate", "--step", "1", "--masonry", "50", path)
	if strict.code != cli.Findings || !strings.Contains(strict.out, "no vehicle in the list may cross") {
		t.Errorf("%+v", strict)
	}
	for _, bad := range [][]string{{"--live", "0.5"}, {"--step", "0"}} {
		if r := run(append(append([]string{"rate"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestRateQueues(t *testing.T) {
	long := strings.Replace(strings.Replace(millLane, `"span": "8 m"`, `"span": "16 m"`, 1), `"rise": "2 m"`, `"rise": "4 m"`, 1)
	one := run("rate", "--step", "2", bridgeFile(t, long))
	queue := run("rate", "--step", "2", "--convoy", "3", "--gap", "1 m", bridgeFile(t, long))
	if one.code == cli.Usage || queue.code == cli.Usage || one.out == queue.out {
		t.Errorf("one %+v\nqueue %+v", one, queue)
	}
	for _, bad := range [][]string{{"--convoy", "0"}, {"--gap", "x"}} {
		if r := run(append(append([]string{"rate"}, bad...), bridgeFile(t, long))...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestDeadLoadFactor(t *testing.T) {
	path := bridgeFile(t, millLane)
	plain := run("collapse", "--axle", "11.5t", "--step", "1", path)
	heavier := run("collapse", "--axle", "11.5t", "--dead", "1.5", "--step", "1", path)
	// more weight over Mill Lane steadies the ring, so it takes a bigger axle to fail it
	if plain.code != cli.OK || heavier.code != cli.OK || !strings.Contains(heavier.out, "with the dead load multiplied by 1.50") ||
		collapseFactor(t, heavier.out) <= collapseFactor(t, plain.out) {
		t.Errorf("%s\n%s", plain.out, heavier.out)
	}
	// so the rating keeps the unfactored dead load and says nothing of the factor
	rated, unfactored := run("rate", "--step", "1", path), run("rate", "--step", "1", "--dead", "1", path)
	if rated.out != unfactored.out || strings.Contains(rated.out, "factored by") {
		t.Errorf("%s\n%s", rated.out, unfactored.out)
	}
	for _, bad := range [][]string{{"rate", "--dead", "0.8", path}, {"collapse", "--dead", "0", path}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func collapseFactor(t *testing.T, out string) float64 {
	t.Helper()
	var f float64
	for _, line := range strings.Split(out, "\n") {
		if _, err := fmt.Sscanf(line, "collapse factor %f", &f); err == nil {
			return f
		}
	}
	t.Fatalf("no collapse factor in %q", out)
	return 0
}

const withTanker = `"analysis": {"voussoirs": 24},
  "vehicles": [{"name": "milk tanker", "axles": ["7 t", "11.5 t", "8 t"], "gaps": ["3.4 m", "1.35 m"]}]`

func TestVehiclesTheBridgeFileAdds(t *testing.T) {
	text := strings.Replace(millLane, `"analysis": {"voussoirs": 24}`, withTanker, 1)
	if text == millLane {
		t.Fatal("the fixture has changed")
	}
	path := bridgeFile(t, text)
	c := run("collapse", "--vehicle", "Milk Tanker", "--step", "1", path)
	if c.code != cli.OK || !strings.Contains(c.out, "under a milk tanker of 26.5 t") {
		t.Errorf("%+v", c)
	}
	r := run("rate", "--step", "1", path)
	if !strings.Contains(r.out, "milk tanker  26.5 t") {
		t.Errorf("%+v", r)
	}
	if r := run("collapse", "--vehicle", "milk tanker", bridgeFile(t, millLane)); r.code != cli.Usage || !strings.Contains(r.err, "no vehicle") {
		t.Errorf("a bridge that does not add it: %+v", r)
	}
}
