package tav

import (
	"math"
	"testing"
)

func TestTA01VectorEdgeCases(t *testing.T) {
	c := []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19}
	h := []float64{11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	l := []float64{9, 10, 11, 12, 13, 14, 15, 16, 17, 18}
	v := []float64{5, 6, 7, 8, 9, 10, 11, 12, 13, 14}

	mama, fama := EhlersMAMA(c, 0.5, 0.05)
	if len(mama) != len(c) || len(fama) != len(c) || !math.IsNaN(mama[0]) || math.IsNaN(mama[6]) {
		t.Fatalf("EhlersMAMA unexpected output: mama=%v", mama)
	}
	fish, trig := FisherTransform(h, l, 4)
	if len(fish) != len(c) || !math.IsNaN(fish[2]) || math.IsNaN(fish[3]) || !math.IsNaN(trig[3]) || trig[4] != fish[3] {
		t.Fatalf("FisherTransform warmup/trigger mismatch: fish=%v trig=%v", fish, trig)
	}
	wdx := WilderDX(h, l, c, 3)
	if len(wdx) != len(c) || !math.IsNaN(wdx[2]) || math.Abs(wdx[3]-100) > 1e-12 {
		t.Fatalf("WilderDX monotonic uptrend expected 100, got %v", wdx)
	}
	vpci := StandardVPCI(c, v, 2, 4)
	if len(vpci) != len(c) || !math.IsNaN(vpci[2]) || math.IsNaN(vpci[3]) {
		t.Fatalf("StandardVPCI warmup mismatch: %v", vpci)
	}
	stLine, stDir := SupertrendDir(h, l, c, 3, 2.0)
	if len(stLine) != len(c) || len(stDir) != len(c) || stDir[len(c)-1] != 1 {
		t.Fatalf("SupertrendDir uptrend expected +1, got %v", stDir)
	}
	if len(WillRHL(h, l, c, 0)) != len(c) || !math.IsNaN(WillRHL(h, l, c, 0)[0]) {
		t.Fatal("WillRHL invalid period should return NaNs of input length")
	}
	if len(MFIHLCV(h, l, c, v, 0)) != len(c) || len(CHOPHLC(h, l, c, 1)) != len(c) || len(CMFHLCV(h, l, c, v, 0)) != len(c) || len(ADLHLCV(h, l, c, v)) != len(c) || len(EFICV(c, v, 0)) != len(c) {
		t.Fatal("convenience vector helpers length mismatch")
	}
}
