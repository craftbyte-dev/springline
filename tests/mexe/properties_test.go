package mexe_test

import (
	"math/rand/v2"
	"testing"

	"github.com/craftbyte-dev/springline/mexe"
)

func TestProvisionalLoadFallsWithSpanAndRisesWithDepth(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 8))
	for i := 0; i < 500; i++ {
		span := 1 + rng.Float64()*20
		d, h := 0.2+rng.Float64()*0.8, rng.Float64()*1.5
		p := mexe.Provisional(span, d, h)
		if p <= 0 || p > mexe.Cap {
			t.Fatalf("%v %v %v: %v outside nought and the cap", span, d, h, p)
		}
		if longer := mexe.Provisional(span+0.5, d, h); longer > p {
			t.Errorf("a longer span carries more: %v > %v", longer, p)
		}
		if deeper := mexe.Provisional(span, d+0.05, h); deeper < p {
			t.Errorf("a deeper ring carries less: %v < %v", deeper, p)
		}
	}
}

func TestFactorsStayBetweenNoughtAndOne(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 21))
	for i := 0; i < 500; i++ {
		rise := 0.5 + rng.Float64()*5
		span := rise * (1 + rng.Float64()*20)
		if f := mexe.SpanRiseFactor(span, rise); f < 0.5 || f > 1 {
			t.Errorf("span %v rise %v: factor %v", span, rise, f)
		}
		quarter := rise * rng.Float64()
		if f := mexe.ProfileFactor(rise, quarter); f < 0 || f > 1 {
			t.Errorf("rise %v quarter %v: profile factor %v", rise, quarter, f)
		}
		// a fuller quarter rise never scores better
		if mexe.ProfileFactor(rise, quarter*1.01) > mexe.ProfileFactor(rise, quarter)+1e-12 && quarter*1.01 < rise {
			t.Errorf("rise %v: a fuller profile at %v scores more", rise, quarter)
		}
	}
}
