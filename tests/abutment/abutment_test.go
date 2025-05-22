package abutment_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/abutment"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

var block = abutment.Abutment{Height: 3, Base: 2, Top: 2, UnitWeight: 20, Friction: 0.6, Bearing: 400}

func TestARectangularBlock(t *testing.T) {
	// weight 3 x 2 x 20 = 120 kN/m at the middle of the base
	c, err := block.Stability(30, 60)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Close(c.Weight, 120) {
		t.Errorf("weight %v", c.Weight)
	}
	// about the toe: weight 120 at 1 m, reaction 60 at 2 m, against 30 x 3
	if !testkit.Close(c.Overturning, (120*1+60*2)/90.0) {
		t.Errorf("overturning %v", c.Overturning)
	}
	if !testkit.Close(c.Sliding, 0.6*180/30) {
		t.Errorf("sliding %v", c.Sliding)
	}
	// the resultant lands (240 - 90) / 180 from the toe
	if !testkit.Close(c.Eccentricity, 1-150.0/180) || !c.MiddleThird {
		t.Errorf("eccentricity %v", c.Eccentricity)
	}
	if !testkit.Close(c.Pressure, 180/2.0*(1+6*c.Eccentricity/2)) {
		t.Errorf("pressure %v", c.Pressure)
	}
	if !c.Safe(block, 1.5, 1.5) {
		t.Errorf("%+v", c)
	}
}

func TestABatteredBlock(t *testing.T) {
	battered := block
	battered.Base = 3
	battered.Top = 1.5
	c, _ := battered.Stability(30, 60)
	// a rectangle 1.5 wide and a triangle 1.5 wide on a 3 m height
	if !testkit.Close(c.Weight, 1.5*3*20+1.5*3/2*20) {
		t.Errorf("weight %v", c.Weight)
	}
	plain, _ := block.Stability(30, 60)
	if c.Overturning <= plain.Overturning {
		t.Errorf("battering the back to a wider base helps: %v against %v", c.Overturning, plain.Overturning)
	}
}

func TestOutsideTheMiddleThirdAndOverturning(t *testing.T) {
	// 50 x 3 against 160 about the toe leaves the resultant just inside the toe
	c, _ := block.Stability(50, 20)
	if c.MiddleThird {
		t.Errorf("a large thrust pushes the resultant out of the middle third: %+v", c)
	}
	near := 2.0/2 - c.Eccentricity
	if math.Abs(c.Pressure-2*(120+20)/(3*near)) > 1e-9 {
		t.Errorf("triangular pressure %v", c.Pressure)
	}
	over, _ := block.Stability(200, 0)
	if over.Overturning >= 1 || !math.IsInf(over.Pressure, 1) || over.Safe(block, 1, 1) {
		t.Errorf("an abutment that turns over: %+v", over)
	}
	none, _ := block.Stability(0, 60)
	if !math.IsInf(none.Overturning, 1) || !math.IsInf(none.Sliding, 1) {
		t.Errorf("no thrust: %+v", none)
	}
}

func TestBackingHolds(t *testing.T) {
	backed := block
	backed.Backing = 50
	a, _ := block.Stability(40, 50)
	b, _ := backed.Stability(40, 50)
	if b.Overturning <= a.Overturning || b.Sliding <= a.Sliding {
		t.Errorf("backing should help: %+v against %+v", b, a)
	}
}

func TestBadAbutments(t *testing.T) {
	bad := []abutment.Abutment{
		{Height: 0, Base: 2, Top: 2, UnitWeight: 20, Friction: 0.6, Bearing: 400},
		{Height: 3, Base: 2, Top: 3, UnitWeight: 20, Friction: 0.6, Bearing: 400},
		{Height: 3, Base: 2, Top: 2, UnitWeight: 0, Friction: 0.6, Bearing: 400},
		{Height: 3, Base: 2, Top: 2, UnitWeight: 20, Friction: 0.6, Bearing: 400, Backing: -1},
	}
	for i, a := range bad {
		if _, err := a.Stability(10, 10); !errors.Is(err, abutment.ErrAbutment) {
			t.Errorf("case %d: %v", i, err)
		}
	}
	if _, err := block.Stability(-1, 10); !errors.Is(err, abutment.ErrAbutment) {
		t.Error("a pull on the abutment")
	}
}
