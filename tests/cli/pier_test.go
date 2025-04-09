package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestPierBetweenTwoSpans(t *testing.T) {
	left, right := bridgeFile(t, millLane), bridgeFile(t, millLane)
	r := run("pier", "--height", "3 m", "--width", "1.8 m", left, right)
	if r.code != cli.OK || !strings.Contains(r.out, "0.0 kN/m out of balance") || !strings.Contains(r.out, "no load") {
		t.Fatalf("%+v", r)
	}
	loaded := run("pier", "--height", "3 m", "--width", "1.8 m", "--axle", "6:11.5t", left, right)
	if loaded.code == cli.Usage || strings.Contains(loaded.out, " 0.0 kN/m out of balance") {
		t.Errorf("%+v", loaded)
	}
	slender := run("pier", "--height", "8 m", "--width", "0.6 m", "--axle", "6:20t", left, right)
	if slender.code != cli.Findings || !strings.Contains(slender.out, "the pier fails") {
		t.Errorf("%+v", slender)
	}
}

func TestPierMistakes(t *testing.T) {
	left := bridgeFile(t, millLane)
	if r := run("pier", "--height", "3 m", "--width", "1 m", left); r.code != cli.Usage || !strings.Contains(r.err, "not 1 files") {
		t.Errorf("%+v", r)
	}
	if r := run("pier", "--width", "1 m", left, left); r.code != cli.Usage {
		t.Errorf("no height: %+v", r)
	}
	if r := run("pier", "--height", "3 m", "--width", "1 m", "--friction", "0", left, left); r.code != cli.Usage {
		t.Errorf("no friction: %+v", r)
	}
	if r := run("pier", "--colour", "x", left, left); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("pier", "--height", "3 m", "--width", "1 m", left, "none.json"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
