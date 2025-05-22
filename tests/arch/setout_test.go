package arch_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func TestSettingOut(t *testing.T) {
	s := testkit.Must(arch.Semicircular(10))
	r, _ := arch.NewRing(s, 0.6, 1, 22)
	os := r.SetOut(1)
	if len(os) != 11 || os[0].X != 0 || os[10].X != 10 {
		t.Fatalf("%d ordinates from %v to %v", len(os), os[0].X, os[len(os)-1].X)
	}
	for _, o := range os {
		soffit := math.Sqrt(math.Max(0, 25-(o.X-5)*(o.X-5)))
		back := math.Sqrt(5.6*5.6 - (o.X-5)*(o.X-5))
		if !testkit.Within(o.Soffit, soffit, 1e-6) || !testkit.Within(o.Back, back, 1e-6) {
			t.Errorf("at %v: %v and %v, want %v and %v", o.X, o.Soffit, o.Back, soffit, back)
		}
	}
	if odd := r.SetOut(3); len(odd) != 5 || odd[4].X != 10 {
		t.Errorf("a step that does not divide the span ends at the springing: %+v", odd)
	}
	if len(r.SetOut(0)) != 11 {
		t.Error("a step of nought takes a tenth of the span")
	}
}
