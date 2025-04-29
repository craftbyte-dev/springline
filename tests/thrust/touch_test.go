package thrust_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/thrust"
)

func TestTouches(t *testing.T) {
	l := thrust.Line{Crossings: []thrust.Crossing{
		{Joint: 0, Fraction: 0.01}, {Joint: 1, Fraction: 0.03}, {Joint: 2, Fraction: 0.5},
		{Joint: 3, Fraction: 0.97}, {Joint: 4, Fraction: 0.99}, {Joint: 5, Fraction: 0.02},
		{Joint: 6, Fraction: math.NaN()},
	}}
	got := l.Touches(0.05)
	want := []thrust.Touch{{Joint: 0}, {Joint: 4, Outer: true}, {Joint: 5}}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestTheLeastThrustTouchesTheCrownBack(t *testing.T) {
	r := selfWeight(t, 1, 48)
	least, most, err := r.Extremes()
	if err != nil {
		t.Fatal(err)
	}
	crownBack := false
	for _, tc := range least.Touches(0.05) {
		if tc.Outer && tc.Joint >= 22 && tc.Joint <= 26 {
			crownBack = true
		}
	}
	if !crownBack {
		t.Errorf("the least thrust should touch the back at the crown: %+v", least.Touches(0.05))
	}
	// on a semicircle the greatest thrust reaches the back at both springings and the
	// soffit at the two haunches, not at the crown
	ts := most.Touches(0.05)
	if len(ts) != 4 || !ts[0].Outer || ts[1].Outer || ts[2].Outer || !ts[3].Outer || ts[0].Joint != 0 || ts[3].Joint != 48 {
		t.Errorf("the greatest thrust touches %+v", ts)
	}
	if ts[1].Joint+ts[2].Joint != 48 {
		t.Errorf("the haunch touches are not symmetrical: %+v", ts)
	}
}
