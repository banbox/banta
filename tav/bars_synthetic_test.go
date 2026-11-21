package tav

import (
	"math"
	"testing"
)

func TestTavSyntheticBarsCoreAndEdgeCases(t *testing.T) {
	// 1. RenkoFixed close-only with nil open/high/low/volume slices.
	closes := []float64{100, 105, 112, 123, 104, 100, 78}
	rk := RenkoFixed(nil, nil, nil, closes, nil, 10.0, false)
	// Expected bricks:
	// idx 2 (112): [100, 110] (+1)
	// idx 3 (123): [110, 120] (+1)
	// idx 4 (104): none (drop 16 < 20)
	// idx 5 (100): [110, 100] (-1)
	// idx 6 (78):  [100, 90] (-1), [90, 80] (-1)
	wantC := []float64{110, 120, 100, 90, 80}
	wantDir := []int{1, 1, -1, -1, -1}
	wantSrc := []int{2, 3, 5, 6, 6}
	if rk.Len() != len(wantC) {
		t.Fatalf("RenkoFixed len=%d, want %d", rk.Len(), len(wantC))
	}
	for i := range wantC {
		if math.Abs(rk.Closes[i]-wantC[i]) > 1e-12 || rk.Dirs[i] != wantDir[i] || rk.SrcIdx[i] != wantSrc[i] {
			t.Fatalf("brick %d: got C=%v dir=%d src=%d, want C=%v dir=%d src=%d",
				i, rk.Closes[i], rk.Dirs[i], rk.SrcIdx[i], wantC[i], wantDir[i], wantSrc[i])
		}
	}

	// 2. RenkoPct basic compounding & 2-brick reversal.
	pctCloses := []float64{100, 110.5, 122.0, 96.0}
	rp := RenkoPct(nil, nil, nil, pctCloses, nil, 0.10, false)
	// 100 -> 110 (+1, idx 1); next B=11 -> 121 (+1, idx 2); next B=12.1 -> rev at 121-24.2=96.8 -> [108.9, 96.8] (-1, idx 3)
	if rp.Len() != 3 || rp.Dirs[0] != 1 || rp.Dirs[1] != 1 || rp.Dirs[2] != -1 {
		t.Fatalf("RenkoPct unexpected dirs: %v (len=%d)", rp.Dirs, rp.Len())
	}
	if rp.SrcIdx[0] != 1 || rp.SrcIdx[1] != 2 || rp.SrcIdx[2] != 3 {
		t.Fatalf("RenkoPct unexpected SrcIdx: %v", rp.SrcIdx)
	}

	// 3. RenkoATR warmup & causal prior-ATR sizing.
	o := []float64{100, 100, 102, 104, 104, 120}
	h := []float64{102, 104, 106, 108, 106, 122}
	l := []float64{98, 99, 101, 103, 102, 104}
	c := []float64{100, 102, 104, 104, 105, 121}
	v := []float64{10, 20, 30, 40, 50, 60}
	ra := RenkoATR(o, h, l, c, v, 3, 1.0, false)
	if ra.Len() == 0 {
		t.Fatalf("expected RenkoATR to emit bricks on breakout bar")
	}
	for _, idx := range ra.SrcIdx {
		if idx <= 3 {
			t.Fatalf("RenkoATR emitted brick during warmup at srcIdx=%d", idx)
		}
	}

	// 4. RangeBars & RangeBarsPct height invariant.
	rb := RangeBars(o, h, l, c, v, 4.0)
	if rb.Len() == 0 {
		t.Fatalf("expected RangeBars to emit bars")
	}
	for i := 0; i < rb.Len(); i++ {
		if math.Abs((rb.Highs[i]-rb.Lows[i])-4.0) > 1e-12 {
			t.Fatalf("RangeBars[%d] height=%v, want 4.0", i, rb.Highs[i]-rb.Lows[i])
		}
	}
	rbp := RangeBarsPct(o, h, l, c, v, 0.03)
	if rbp.Len() == 0 {
		t.Fatalf("expected RangeBarsPct to emit bars")
	}

	// 5. VolumeBars & DollarBars (with nil quote fallback).
	vb := VolumeBars(o, h, l, c, v, 50.0)
	// Total volume = 10+20+30+40+50+60 = 210 -> 4 bars of 50.
	if vb.Len() != 4 {
		t.Fatalf("VolumeBars len=%d, want 4", vb.Len())
	}
	for i := 0; i < vb.Len(); i++ {
		if math.Abs(vb.Volumes[i]-50.0) > 1e-12 {
			t.Fatalf("VolumeBars[%d] vol=%v, want 50", i, vb.Volumes[i])
		}
	}
	db := DollarBars(o, h, l, c, v, nil, 5000.0)
	if db.Len() == 0 {
		t.Fatalf("expected DollarBars with nil quote fallback to emit bars")
	}

	// 6. Invalid parameters & NaN resilience return empty safely.
	if empty := RenkoFixed(o, h, l, c, v, 0, false); empty.Len() != 0 {
		t.Fatalf("expected 0 bricks for brickSize=0")
	}
	if empty := RangeBars(o, h, l, c, v, -1); empty.Len() != 0 {
		t.Fatalf("expected 0 bars for rangeSize=-1")
	}
	if empty := VolumeBars(o, h, l, c, v, math.NaN()); empty.Len() != 0 {
		t.Fatalf("expected 0 bars for NaN threshold")
	}
}
