package tav

import (
	"math"
	"testing"
)

func TestTA04VectorEdgeCasesAndImmutability(t *testing.T) {
	// Empty/nil inputs must return empty slices without panic.
	if len(Kalman1D(nil, 0.1, 1.0)) != 0 ||
		len(LaguerreFilter(nil, 0.5)) != 0 ||
		len(LaguerreRSI(nil, 0.5)) != 0 ||
		len(Butterworth2(nil, 10)) != 0 ||
		len(GaussianFilter(nil, 10, 2)) != 0 ||
		len(ZScore(nil, 10)) != 0 ||
		len(Skew(nil, 10)) != 0 ||
		len(Kurt(nil, 10)) != 0 ||
		len(RollingQuantile(nil, 10, 0.5)) != 0 ||
		len(RSquare(nil, 10)) != 0 ||
		len(Hurst(nil, 16)) != 0 ||
		len(FDI(nil, 10)) != 0 ||
		len(ShannonEntropy(nil, 10, 4)) != 0 ||
		len(ParkinsonVol(nil, nil, 10)) != 0 ||
		len(GarmanKlassVol(nil, nil, nil, nil, 10)) != 0 ||
		len(YangZhangVol(nil, nil, nil, nil, 10)) != 0 ||
		len(LorentzianKNN(nil, nil, nil, nil, nil, 20, 5, 4, 1)) != 0 {
		t.Fatal("expected empty slice on nil input")
	}
	if kl, kv := KalmanTrend(nil, 0.1, 1.0); len(kl) != 0 || len(kv) != 0 {
		t.Fatal("KalmanTrend nil expected empty")
	}
	if b, a := RollingBeta(nil, nil, 5); len(b) != 0 || len(a) != 0 {
		t.Fatal("RollingBeta nil expected empty")
	}
	if c, l, m, h := RollingKMeans3(nil, 5, 10); len(c) != 0 || len(l) != 0 || len(m) != 0 || len(h) != 0 {
		t.Fatal("RollingKMeans3 nil expected empty")
	}

	orig := []float64{105, 102, 108, 101, 110, 107, 103, 109, 104, 112}
	cp := append([]float64(nil), orig...)
	short := []float64{100}

	checkAllNaN := func(name string, got []float64, wantLen int) {
		t.Helper()
		if len(got) != wantLen {
			t.Fatalf("%s len = %d, want %d", name, len(got), wantLen)
		}
		for i, x := range got {
			if !math.IsNaN(x) {
				t.Fatalf("%s[%d] = %v, want NaN", name, i, x)
			}
		}
	}

	checkAllNaN("Kalman1D q<=0", Kalman1D(orig, 0, 1.0), len(orig))
	checkAllNaN("LaguerreFilter gamma>=1", LaguerreFilter(orig, 1.0), len(orig))
	checkAllNaN("LaguerreRSI gamma<0", LaguerreRSI(orig, -0.2), len(orig))
	checkAllNaN("Butterworth2 p=0", Butterworth2(orig, 0), len(orig))
	checkAllNaN("GaussianFilter poles=5", GaussianFilter(orig, 5, 5), len(orig))
	checkAllNaN("ZScore p=0", ZScore(orig, 0), len(orig))
	checkAllNaN("Skew p=2", Skew(orig, 2), len(orig))
	checkAllNaN("Kurt p=3", Kurt(orig, 3), len(orig))
	checkAllNaN("RollingQuantile q<0", RollingQuantile(orig, 4, -0.1), len(orig))
	rb, ra := RollingBeta(orig, short, 4)
	checkAllNaN("RollingBeta short", rb, len(orig))
	checkAllNaN("RollingBeta short alpha", ra, len(orig))
	checkAllNaN("RSquare p=1", RSquare(orig, 1), len(orig))
	checkAllNaN("Hurst p=7", Hurst(orig, 7), len(orig))
	checkAllNaN("FDI p=1", FDI(orig, 1), len(orig))
	checkAllNaN("ShannonEntropy bins=1", ShannonEntropy(orig, 5, 1), len(orig))
	checkAllNaN("ParkinsonVol short", ParkinsonVol(orig, short, 3), len(orig))
	checkAllNaN("GarmanKlassVol short", GarmanKlassVol(short, orig, orig, orig, 3), len(orig))
	checkAllNaN("YangZhangVol p=1", YangZhangVol(orig, orig, orig, orig, 1), len(orig))
	checkAllNaN("LorentzianKNN 1feat", LorentzianKNN(orig, orig, nil, nil, nil, 5, 2, 2, 1), len(orig))
	checkAllNaN("LorentzianKNN short feat", LorentzianKNN(orig, orig, short, nil, nil, 5, 2, 2, 1), len(orig))
	kmC, _, _, _ := RollingKMeans3(orig, 2, 10)
	checkAllNaN("RollingKMeans3 p=2", kmC, len(orig))

	// Execute valid calls that sort/bin internally and verify caller slice was NOT mutated.
	_ = RollingQuantile(orig, 5, 0.5)
	_, _, _, _ = RollingKMeans3(orig, 5, 10)
	_ = ShannonEntropy(orig, 5, 4)
	_ = Hurst(orig, 8)
	_ = FDI(orig, 5)
	for i := range orig {
		if orig[i] != cp[i] {
			t.Fatalf("caller input slice mutated at %d: got %v, want %v", i, orig[i], cp[i])
		}
	}
}
