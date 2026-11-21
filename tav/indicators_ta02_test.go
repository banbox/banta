package tav

import (
	"math"
	"testing"
)

func TestTA02VectorEdgeCasesAndImmutability(t *testing.T) {
	// Empty inputs must return empty slices without panic.
	if len(BarsSince(nil)) != 0 || len(Cum(nil)) != 0 || len(Rising(nil, 2)) != 0 || len(Falling(nil, 2)) != 0 {
		t.Fatal("expected empty output on nil input")
	}
	if v, u, l := SessionVWAPBands(nil, nil, nil, nil, nil, 0, 2.0); len(v) != 0 || len(u) != 0 || len(l) != 0 {
		t.Fatal("SessionVWAPBands nil expected empty")
	}
	if p, _, _, _, _, _, _ := DailyPivotPoints(nil, nil, nil, nil, nil, "classic", 0); len(p) != 0 {
		t.Fatal("DailyPivotPoints nil expected empty")
	}

	// Short secondary slices and invalid parameters must return NaNs of primary length without mutating inputs.
	orig := []float64{100, 102, 101, 105, 103}
	cp := append([]float64(nil), orig...)
	short := []float64{1}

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

	checkAllNaN("SessionVWAP short", SessionVWAP([]int64{1}, orig, orig, orig, orig, 0), len(orig))
	sv, su, sl := SessionVWAPBands([]int64{1, 2, 3, 4, 5}, orig, orig, orig, orig, 0, -1.0)
	checkAllNaN("SessionVWAPBands neg mult", sv, len(orig))
	checkAllNaN("SessionVWAPBands neg mult u", su, len(orig))
	checkAllNaN("SessionVWAPBands neg mult l", sl, len(orig))
	checkAllNaN("WeeklyVWAP short", WeeklyVWAP([]int64{1}, orig, orig, orig, orig), len(orig))
	checkAllNaN("ValueWhen neg occ", ValueWhen(orig, orig, -1), len(orig))
	checkAllNaN("ValueWhen short", ValueWhen(short, orig, 0), len(orig))
	checkAllNaN("Rising 0", Rising(orig, 0), len(orig))
	checkAllNaN("Falling 0", Falling(orig, 0), len(orig))

	dp, _, _, _, _, _, _ := DailyPivotPoints([]int64{0, 86400000, 172800000, 259200000, 345600000}, orig, orig, orig, orig, "unknown_method", 0)
	checkAllNaN("DailyPivotPoints unknown method", dp, len(orig))

	ceL, _, _ := ChandelierExit(orig, orig, orig, 0, 3.0)
	checkAllNaN("ChandelierExit period 0", ceL, len(orig))
	sqM, _ := SqueezeMomentum(orig, orig, orig, 0, 2.0, 5, 1.5)
	checkAllNaN("SqueezeMomentum bbLen 0", sqM, len(orig))
	alJ, _, _ := Alligator(orig, 13, 8, 5, -1, 5, 3)
	checkAllNaN("Alligator neg offset", alJ, len(orig))
	frU, _ := Fractals(orig, orig, 0)
	checkAllNaN("Fractals n=0", frU, len(orig))
	vxP, _ := Vortex(orig, short, orig, 3)
	checkAllNaN("Vortex short", vxP, len(orig))
	ppoL, _, _ := PPO(orig, 0, 5, 2)
	checkAllNaN("PPO fast=0", ppoL, len(orig))
	wt1, _ := WaveTrend(orig, orig, orig, 0, 5, 3)
	checkAllNaN("WaveTrend chLen=0", wt1, len(orig))
	qqeRM, _, _ := QQE(orig, 5, 2, -1.0)
	checkAllNaN("QQE wp<0", qqeRM, len(orig))
	sslD, _ := SSLChannel(orig, orig, orig, 0)
	checkAllNaN("SSLChannel period=0", sslD, len(orig))
	waT, _ := WaddahAttar(orig, 0, 5, 5, 2.0, 150)
	checkAllNaN("WaddahAttar fast=0", waT, len(orig))
	checkAllNaN("McGinleyDynamic period=0", McGinleyDynamic(orig, 0), len(orig))
	erB, _ := ElderRay(orig, orig, orig, 0)
	checkAllNaN("ElderRay period=0", erB, len(orig))
	rvpP, _, _ := RollingVolumeProfile(orig, orig, orig, orig, 3, 5, 1.5)
	checkAllNaN("RollingVolumeProfile vaPct>1", rvpP, len(orig))

	// Input slice immutability check.
	for i := range orig {
		if orig[i] != cp[i] {
			t.Fatalf("caller slice mutated at %d: %v != %v", i, orig[i], cp[i])
		}
	}
}
