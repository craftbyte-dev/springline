package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestThrustUnderTheDeadLoad(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("thrust", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "horizontal thrust") || strings.Count(r.out, "\n") != 2+1+25+1 {
		t.Errorf("%s", r.out)
	}
	if !strings.Contains(r.out, "inside") {
		t.Errorf("%s", r.out)
	}
}

func TestSafestLine(t *testing.T) {
	r := run("thrust", "--safest", bridgeFile(t, millLane))
	if r.code != cli.OK || !strings.Contains(r.out, "geometric factor of safety") {
		t.Errorf("%+v", r)
	}
}

func TestALineOutOfTheRing(t *testing.T) {
	r := run("thrust", "--through", "0,1.6,0", bridgeFile(t, millLane))
	if r.code != cli.Findings || !strings.Contains(r.out, "the line leaves the ring") {
		t.Errorf("%+v", r)
	}
}

func TestThrustWithAnAxle(t *testing.T) {
	path := bridgeFile(t, millLane)
	plain := run("thrust", path)
	axle := run("thrust", "--axle", "2:11.5t", "--factor", "2", path)
	if axle.code == cli.Usage || axle.out == plain.out {
		t.Errorf("%+v", axle)
	}
	for _, bad := range [][]string{
		{"--axle", "2"}, {"--axle", "far:1t"}, {"--axle", "2:heavy"},
		{"--through", "0.5,0.5"}, {"--through", "a,b,c"},
	} {
		if r := run(append(append([]string{"thrust"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
	if r := run("thrust", "--axle", "20:10t", path); r.code != cli.Failed || !strings.Contains(r.err, "off the span") {
		t.Errorf("%+v", r)
	}
}

func TestCrushing(t *testing.T) {
	weak := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "strength": "600 kPa"`, 1)
	r := run("thrust", bridgeFile(t, weak))
	if r.code != cli.Findings || !strings.Contains(r.out, "crushing") || !strings.Contains(r.out, "stressed past 200 kPa") {
		t.Errorf("%+v", r)
	}
	if r := run("thrust", "--strength-factor", "0.5", bridgeFile(t, millLane)); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	bad := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "strength": "0 kPa"`, 1)
	if r := run("thrust", bridgeFile(t, bad)); r.code != cli.Failed || !strings.Contains(r.err, "ring.strength") {
		t.Errorf("%+v", r)
	}
	odd := strings.Replace(millLane, `"masonry": "sandstone"`, `"masonry": "sandstone", "strength": "strong"`, 1)
	if r := run("thrust", bridgeFile(t, odd)); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
