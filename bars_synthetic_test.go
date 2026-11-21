package banta

import (
	"math"
	"math/rand"
	"testing"

	"github.com/banbox/banta/tav"
)

type syntheticCandleGen struct {
	ts      int64
	open    float64
	high    float64
	low     float64
	close   float64
	volume  float64
	quote   float64
	buyVol  float64
	trades  int64
}

func generateVolatileSourceBars(n int, seed int64) []syntheticCandleGen {
	rng := rand.New(rand.NewSource(seed))
	out := make([]syntheticCandleGen, n)
	price := 1000.0
	baseTS := int64(1_700_000_000_000)
	for i := 0; i < n; i++ {
		shockMult := 1.0
		if i%37 == 0 {
			// Inject high-volatility multi-brick candles.
			shockMult = 6.5
		}
		o := price
		ret := rng.NormFloat64() * 0.006 * shockMult
		c := max(50.0, o*(1.0+ret))
		upWick := math.Abs(rng.NormFloat64()) * 0.004 * shockMult * o
		dnWick := math.Abs(rng.NormFloat64()) * 0.004 * shockMult * o
		h := max(o, c) + upWick
		l := max(25.0, min(o, c)-dnWick)
		vol := (80.0 + rng.Float64()*220.0) * shockMult
		quote := ((o + h + l + c) * 0.25) * vol
		if i%19 == 0 {
			// Exercise DollarBarBuilder quote<=0 fallback to close*volume.
			quote = 0
		}
		buyVol := vol * (0.25 + 0.5*rng.Float64())
		trades := int64(10 + rng.Intn(200))
		out[i] = syntheticCandleGen{
			ts:     baseTS + int64(i)*60_000,
			open:   o,
			high:   h,
			low:    l,
			close:  c,
			volume: vol,
			quote:  quote,
			buyVol: buyVol,
			trades: trades,
		}
		price = c
	}
	return out
}

func extractTavSlices(bars []syntheticCandleGen) (o, h, l, c, v, q []float64) {
	n := len(bars)
	o = make([]float64, n)
	h = make([]float64, n)
	l = make([]float64, n)
	c = make([]float64, n)
	v = make([]float64, n)
	q = make([]float64, n)
	for i, b := range bars {
		o[i] = b.open
		h[i] = b.high
		l[i] = b.low
		c[i] = b.close
		v[i] = b.volume
		q[i] = b.quote
	}
	return
}

func assertFloatNear(t *testing.T, got, want, tol float64, label string, idx int) {
	t.Helper()
	if math.IsNaN(got) && math.IsNaN(want) {
		return
	}
	if math.IsNaN(got) != math.IsNaN(want) || math.Abs(got-want) > tol {
		t.Fatalf("%s[%d]: got %.12f, want %.12f (tol=%g)", label, idx, got, want, tol)
	}
}

func TestRenkoContinuationReversalAndMultiBrick(t *testing.T) {
	rb := NewRenkoFixed(10.0)
	if rb.BrickDir() != 0 || rb.BrickSize() != 10.0 {
		t.Fatalf("unexpected initial state: dir=%d size=%v", rb.BrickDir(), rb.BrickSize())
	}

	var prevStart, prevStop int64
	checkMonotonic := func(re *BarEnv) {
		if prevStop > 0 && re.TimeStart < prevStop {
			t.Fatalf("non-monotonic TimeStart: %d < prevStop %d", re.TimeStart, prevStop)
		}
		if re.TimeStop <= re.TimeStart {
			t.Fatalf("invalid brick span: [%d, %d]", re.TimeStart, re.TimeStop)
		}
		prevStart, prevStop = re.TimeStart, re.TimeStop
		_ = prevStart
	}

	// Bar 0: anchor at 100 -> 0 bricks.
	if n := rb.Update(1000, 100, 100, 100, 100, 50, 5000, 25, 5, checkMonotonic); n != 0 {
		t.Fatalf("anchor bar emitted %d bricks, want 0", n)
	}
	// Bar 1: 109 (< 110) -> 0 bricks.
	if n := rb.Update(2000, 100, 109, 100, 109, 60, 6000, 30, 6, checkMonotonic); n != 0 {
		t.Fatalf("sub-brick move emitted %d bricks, want 0", n)
	}
	// Bar 2: 110 -> 1 up brick [100, 110].
	if n := rb.Update(3000, 109, 110, 109, 110, 80, 8800, 40, 8, checkMonotonic); n != 1 {
		t.Fatalf("continuation emitted %d bricks, want 1", n)
	}
	if rb.BrickDir() != 1 || rb.Env().Open.Get(0) != 100 || rb.Env().Close.Get(0) != 110 {
		t.Fatalf("unexpected brick #1: dir=%d O=%v C=%v", rb.BrickDir(), rb.Env().Open.Get(0), rb.Env().Close.Get(0))
	}
	// Bar 3: 125 -> 1 up brick [110, 120].
	if n := rb.Update(4000, 110, 125, 110, 125, 90, 11000, 50, 9, checkMonotonic); n != 1 {
		t.Fatalf("continuation #2 emitted %d bricks, want 1", n)
	}
	if rb.Env().Open.Get(0) != 110 || rb.Env().Close.Get(0) != 120 {
		t.Fatalf("unexpected brick #2: O=%v C=%v", rb.Env().Open.Get(0), rb.Env().Close.Get(0))
	}
	// Bar 4: pullback to 101 (drop of 19 from 120 < 2*10) -> 0 bricks!
	if n := rb.Update(5000, 125, 125, 101, 101, 100, 11000, 30, 10, checkMonotonic); n != 0 {
		t.Fatalf("1.9-brick pullback emitted %d bricks, want 0 (2-brick reversal rule)", n)
	}
	if rb.BrickDir() != 1 {
		t.Fatalf("direction changed prematurely to %d", rb.BrickDir())
	}
	// Bar 5: drop to 100 (drop of 20 == 2*B from 120) -> 1 reversal brick [110, 100].
	if n := rb.Update(6000, 101, 101, 100, 100, 120, 12000, 40, 12, checkMonotonic); n != 1 {
		t.Fatalf("exact 2-brick reversal emitted %d bricks, want 1", n)
	}
	if rb.BrickDir() != -1 || rb.Env().Open.Get(0) != 110 || rb.Env().Close.Get(0) != 100 {
		t.Fatalf("unexpected reversal brick: dir=%d O=%v C=%v", rb.BrickDir(), rb.Env().Open.Get(0), rb.Env().Close.Get(0))
	}
	// Bar 6: multi-brick crash to 65 -> 3 down bricks [100,90], [90,80], [80,70] on same barMS=7000.
	var multiStarts []int64
	n := rb.Update(7000, 100, 100, 65, 65, 300, 24000, 90, 31, func(re *BarEnv) {
		checkMonotonic(re)
		multiStarts = append(multiStarts, re.TimeStart)
	})
	if n != 3 || len(multiStarts) != 3 {
		t.Fatalf("multi-brick crash emitted %d (cb=%d), want 3", n, len(multiStarts))
	}
	if !(multiStarts[0] == 7000 && multiStarts[1] == 7001 && multiStarts[2] == 7002) {
		t.Fatalf("unexpected synthetic timestamps on multi-brick bar: %v", multiStarts)
	}
	re := rb.Env()
	wantOpens := []float64{100, 110, 110, 100, 90, 80}
	wantCloses := []float64{110, 120, 100, 90, 80, 70}
	for i := range wantCloses {
		assertFloatNear(t, re.Open.Data[i], wantOpens[i], 1e-12, "renko.open", i)
		assertFloatNear(t, re.Close.Data[i], wantCloses[i], 1e-12, "renko.close", i)
	}
	for i := 3; i < 6; i++ {
		assertFloatNear(t, re.Volume.Data[i], 100.0, 1e-12, "renko.vol", i)
		assertFloatNear(t, re.Quote.Data[i], 8000.0, 1e-12, "renko.quote", i)
		assertFloatNear(t, re.BuyVolume.Data[i], 30.0, 1e-12, "renko.buyVol", i)
	}

	// Verify WithWicks(true) records adverse excursion without leaking overshoot to earlier bricks.
	rbWick := NewRenkoFixed(10.0).WithWicks(true)
	// Bar 0 (bullish close>=open): open=100 -> low=94 -> high=126 -> close=118.
	// Should emit [100, 110] with low=94, high=110, then [110, 120] with low=110, high=120.
	if got := rbWick.Update(1000, 100, 126, 94, 118, 200, 20000, 100, 20, nil); got != 2 {
		t.Fatalf("wick bar 0 emitted %d bricks, want 2", got)
	}
	we := rbWick.Env()
	assertFloatNear(t, we.Low.Data[0], 94, 1e-12, "wick0.low", 0)
	assertFloatNear(t, we.High.Data[0], 110, 1e-12, "wick0.high", 0)
	assertFloatNear(t, we.Low.Data[1], 110, 1e-12, "wick1.low", 1)
	assertFloatNear(t, we.High.Data[1], 120, 1e-12, "wick1.high", 1)
	// Next bar reverses down to 98: brick [110, 100] should carry upper wick 126 from prior overshoot!
	if got := rbWick.Update(2000, 118, 121, 98, 99, 100, 10000, 40, 10, nil); got != 1 {
		t.Fatalf("wick bar 1 emitted %d bricks, want 1", got)
	}
	assertFloatNear(t, we.Open.Data[2], 110, 1e-12, "wick2.open", 2)
	assertFloatNear(t, we.Close.Data[2], 100, 1e-12, "wick2.close", 2)
	assertFloatNear(t, we.High.Data[2], 126, 1e-12, "wick2.high", 2)
	assertFloatNear(t, we.Low.Data[2], 100, 1e-12, "wick2.low", 2)
}

func TestRangeVolumeAndDollarBarSemantics(t *testing.T) {
	// 1. RangeBarBuilder exact height and intrabar path order.
	rbb := NewRangeBarBuilder(5.0)
	// Bar 0: O=100, L=98, H=109, C=107 (close>=open -> 100 -> 98 -> 109 -> 107).
	// Low=98 -> breaches 98+5=103 -> [100, 103, 98, 103], then 103+5=108 -> [103, 108, 103, 108]; leaves active [108, 109, 107, 107].
	if got := rbb.Update(1000, 100, 109, 98, 107, 120, 12000, 60, 12, nil); got != 2 {
		t.Fatalf("range bar 0 emitted %d bars, want 2", got)
	}
	re := rbb.Env()
	assertFloatNear(t, re.Open.Data[0], 100, 1e-12, "range.open", 0)
	assertFloatNear(t, re.High.Data[0], 103, 1e-12, "range.high", 0)
	assertFloatNear(t, re.Low.Data[0], 98, 1e-12, "range.low", 0)
	assertFloatNear(t, re.Close.Data[0], 103, 1e-12, "range.close", 0)
	assertFloatNear(t, re.High.Data[1]-re.Low.Data[1], 5.0, 1e-12, "range.height", 1)

	// 2. VolumeBarBuilder exact multi-threshold splitting and remainder carry.
	vb := NewVolumeBarBuilder(1000.0)
	if got := vb.Update(1000, 100, 102, 99, 101, 400, 40400, 200, 40, nil); got != 0 {
		t.Fatalf("vol bar 0 emitted %d, want 0", got)
	}
	assertFloatNear(t, vb.PendingVolume(), 400, 1e-12, "pendingVol0", 0)
	// Bar 1 adds 2500 -> total 2900 -> emits 2 bars of 1000 each, carries 900 remainder!
	if got := vb.Update(2000, 101, 106, 100, 105, 2500, 260000, 1250, 250, nil); got != 2 {
		t.Fatalf("vol bar 1 emitted %d, want 2", got)
	}
	assertFloatNear(t, vb.PendingVolume(), 900, 1e-9, "pendingVol1", 1)
	assertFloatNear(t, vb.Env().Open.Data[0], 100, 1e-12, "vol0.open", 0)
	assertFloatNear(t, vb.Env().High.Data[0], 106, 1e-12, "vol0.high", 0)
	assertFloatNear(t, vb.Env().Low.Data[0], 99, 1e-12, "vol0.low", 0)
	assertFloatNear(t, vb.Env().Close.Data[0], 105, 1e-12, "vol0.close", 0)
	assertFloatNear(t, vb.Env().Volume.Data[0], 1000, 1e-12, "vol0.vol", 0)
	assertFloatNear(t, vb.Env().Volume.Data[1], 1000, 1e-12, "vol1.vol", 1)
	// Bar 2 adds 100 -> completes exact 3rd bar of 1000, leaving 0 remainder!
	if got := vb.Update(3000, 105, 108, 104, 107, 100, 10700, 60, 10, nil); got != 1 {
		t.Fatalf("vol bar 2 emitted %d, want 1", got)
	}
	assertFloatNear(t, vb.PendingVolume(), 0, 1e-9, "pendingVol2", 2)

	// 3. DollarBarBuilder quote<=0 fallback to close*volume.
	db := NewDollarBarBuilder(10_000.0)
	// quote=0, close=100, volume=150 -> fallback quote = 15,000 -> 1 bar emitted + 5,000 remainder.
	if got := db.Update(1000, 99, 101, 98, 100, 150, 0, 75, 15, nil); got != 1 {
		t.Fatalf("dollar fallback bar emitted %d, want 1", got)
	}
	assertFloatNear(t, db.PendingQuote(), 5000, 1e-9, "pendingQuote", 0)
	assertFloatNear(t, db.Env().Quote.Data[0], 10_000, 1e-9, "dollar0.quote", 0)
}

type builderCase struct {
	name    string
	runTav  func(o, h, l, c, v, q []float64) tav.SyntheticBarSlice
	makeBld func() syntheticRunner
}

type syntheticRunner interface {
	Env() *BarEnv
	Step(barMS int64, o, h, l, c, v, q, bv float64, tn int64, cb func(*BarEnv)) int
	StepEnv(src *BarEnv, cb func(*BarEnv)) int
	CloneRunner() syntheticRunner
}

type renkoWrap struct{ *RenkoBuilder }

func (w renkoWrap) Step(ts int64, o, h, l, c, v, q, bv float64, tn int64, cb func(*BarEnv)) int {
	return w.Update(ts, o, h, l, c, v, q, bv, tn, cb)
}
func (w renkoWrap) StepEnv(src *BarEnv, cb func(*BarEnv)) int { return w.UpdateFromEnv(src, cb) }
func (w renkoWrap) CloneRunner() syntheticRunner              { return renkoWrap{w.Clone()} }

type rangeWrap struct{ *RangeBarBuilder }

func (w rangeWrap) Step(ts int64, o, h, l, c, v, q, bv float64, tn int64, cb func(*BarEnv)) int {
	return w.Update(ts, o, h, l, c, v, q, bv, tn, cb)
}
func (w rangeWrap) StepEnv(src *BarEnv, cb func(*BarEnv)) int { return w.UpdateFromEnv(src, cb) }
func (w rangeWrap) CloneRunner() syntheticRunner              { return rangeWrap{w.Clone()} }

type volWrap struct{ *VolumeBarBuilder }

func (w volWrap) Step(ts int64, o, h, l, c, v, q, bv float64, tn int64, cb func(*BarEnv)) int {
	return w.Update(ts, o, h, l, c, v, q, bv, tn, cb)
}
func (w volWrap) StepEnv(src *BarEnv, cb func(*BarEnv)) int { return w.UpdateFromEnv(src, cb) }
func (w volWrap) CloneRunner() syntheticRunner              { return volWrap{w.Clone()} }

type dollarWrap struct{ *DollarBarBuilder }

func (w dollarWrap) Step(ts int64, o, h, l, c, v, q, bv float64, tn int64, cb func(*BarEnv)) int {
	return w.Update(ts, o, h, l, c, v, q, bv, tn, cb)
}
func (w dollarWrap) StepEnv(src *BarEnv, cb func(*BarEnv)) int { return w.UpdateFromEnv(src, cb) }
func (w dollarWrap) CloneRunner() syntheticRunner              { return dollarWrap{w.Clone()} }

func allBuilderCases() []builderCase {
	return []builderCase{
		{
			name: "RenkoFixed_CloseOnly",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RenkoFixed(o, h, l, c, v, 8.0, false)
			},
			makeBld: func() syntheticRunner { return renkoWrap{NewRenkoFixed(8.0)} },
		},
		{
			name: "RenkoFixed_Wicks",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RenkoFixed(o, h, l, c, v, 8.0, true)
			},
			makeBld: func() syntheticRunner { return renkoWrap{NewRenkoFixed(8.0).WithWicks(true)} },
		},
		{
			name: "RenkoPct_Wicks",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RenkoPct(o, h, l, c, v, 0.008, true)
			},
			makeBld: func() syntheticRunner { return renkoWrap{NewRenkoPct(0.008).WithWicks(true)} },
		},
		{
			name: "RenkoATR_CloseOnly",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RenkoATR(o, h, l, c, v, 14, 1.1, false)
			},
			makeBld: func() syntheticRunner { return renkoWrap{NewRenkoATR(14, 1.1)} },
		},
		{
			name: "RenkoATR_Wicks",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RenkoATR(o, h, l, c, v, 14, 1.1, true)
			},
			makeBld: func() syntheticRunner { return renkoWrap{NewRenkoATR(14, 1.1).WithWicks(true)} },
		},
		{
			name: "RangeBars_Fixed",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RangeBars(o, h, l, c, v, 10.0)
			},
			makeBld: func() syntheticRunner { return rangeWrap{NewRangeBarBuilder(10.0)} },
		},
		{
			name: "RangeBars_Pct",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.RangeBarsPct(o, h, l, c, v, 0.01)
			},
			makeBld: func() syntheticRunner { return rangeWrap{NewRangeBarPct(0.01)} },
		},
		{
			name: "VolumeBars",
			runTav: func(o, h, l, c, v, _ []float64) tav.SyntheticBarSlice {
				return tav.VolumeBars(o, h, l, c, v, 450.0)
			},
			makeBld: func() syntheticRunner { return volWrap{NewVolumeBarBuilder(450.0)} },
		},
		{
			name: "DollarBars",
			runTav: func(o, h, l, c, v, q []float64) tav.SyntheticBarSlice {
				return tav.DollarBars(o, h, l, c, v, q, 400_000.0)
			},
			makeBld: func() syntheticRunner { return dollarWrap{NewDollarBarBuilder(400_000.0)} },
		},
	}
}

func TestSyntheticBuilders3500BarsStreamingParityAndZeroCutDrift(t *testing.T) {
	bars := generateVolatileSourceBars(3500, 42)
	oArr, hArr, lArr, cArr, vArr, qArr := extractTavSlices(bars)

	for _, tc := range allBuilderCases() {
		t.Run(tc.name, func(t *testing.T) {
			vec := tc.runTav(oArr, hArr, lArr, cArr, vArr, qArr)
			if vec.Len() < 200 {
				t.Fatalf("expected >= 200 synthetic bricks over 3500 bars, got %d", vec.Len())
			}

			wantEMA := tav.EMA(vec.Closes, 14)
			wantRSI := tav.RSI(vec.Closes, 14)
			wantSTLine, wantSTDir := tav.SupertrendDir(vec.Highs, vec.Lows, vec.Closes, 10, 3.0)

			for _, maxCache := range []int{64, 1500} {
				bld := tc.makeBld()
				bld.Env().MaxCache = maxCache

				srcEnv, err := NewBarEnv("binance", "swap", "BTC/USDT", "1m")
				if err != nil {
					t.Fatal(err)
				}
				srcEnv.MaxCache = maxCache

				var gotO, gotH, gotL, gotC, gotV []float64
				var gotSrcIdx []int
				var gotEMA, gotRSI, gotSTLine, gotSTDir []float64

				for srcIdx, b := range bars {
					if err := srcEnv.OnBar(b.ts, b.open, b.high, b.low, b.close, b.volume, b.quote, b.buyVol, b.trades); err != nil {
						t.Fatal(err)
					}
					curSrcIdx := srcIdx
					cb := func(re *BarEnv) {
						gotO = append(gotO, re.Open.Get(0))
						gotH = append(gotH, re.High.Get(0))
						gotL = append(gotL, re.Low.Get(0))
						gotC = append(gotC, re.Close.Get(0))
						gotV = append(gotV, re.Volume.Get(0))
						gotSrcIdx = append(gotSrcIdx, curSrcIdx)

						gotEMA = append(gotEMA, EMA(re.Close, 14).Get(0))
						gotRSI = append(gotRSI, RSI(re.Close, 14).Get(0))
						stL, stD := SupertrendDir(re.High, re.Low, re.Close, 10, 3.0)
						gotSTLine = append(gotSTLine, stL.Get(0))
						gotSTDir = append(gotSTDir, stD.Get(0))
					}
					if srcIdx%2 == 0 {
						bld.Step(b.ts, b.open, b.high, b.low, b.close, b.volume, b.quote, b.buyVol, b.trades, cb)
					} else {
						bld.StepEnv(srcEnv, cb)
					}
				}

				if len(gotC) != vec.Len() {
					t.Fatalf("MaxCache=%d brick count mismatch: got %d, want %d", maxCache, len(gotC), vec.Len())
				}
				if maxCache == 64 && bld.Env().Close.Len() > 100 {
					t.Fatalf("expected TrimOverflow to cap Close.Len() near 64, got %d", bld.Env().Close.Len())
				}
				for i := 0; i < vec.Len(); i++ {
					if gotSrcIdx[i] != vec.SrcIdx[i] {
						t.Fatalf("MaxCache=%d SrcIdx[%d]: got %d, want %d", maxCache, i, gotSrcIdx[i], vec.SrcIdx[i])
					}
					assertFloatNear(t, gotO[i], vec.Opens[i], 1e-9, "Open", i)
					assertFloatNear(t, gotH[i], vec.Highs[i], 1e-9, "High", i)
					assertFloatNear(t, gotL[i], vec.Lows[i], 1e-9, "Low", i)
					assertFloatNear(t, gotC[i], vec.Closes[i], 1e-9, "Close", i)
					assertFloatNear(t, gotV[i], vec.Volumes[i], 1e-7, "Volume", i)

					assertFloatNear(t, gotEMA[i], wantEMA[i], 1e-9, "EMA14", i)
					assertFloatNear(t, gotRSI[i], wantRSI[i], 1e-9, "RSI14", i)
					assertFloatNear(t, gotSTLine[i], wantSTLine[i], 1e-9, "SupertrendLine", i)
					assertFloatNear(t, gotSTDir[i], wantSTDir[i], 1e-9, "SupertrendDir", i)
				}
			}
		})
	}
}

func TestSyntheticBuildersStrictNoLookaheadAndCloneIsolation(t *testing.T) {
	bars := generateVolatileSourceBars(600, 99)
	splitAt := 320

	// Mutate all future bars [splitAt+1 .. end] violently.
	mutBars := make([]syntheticCandleGen, len(bars))
	copy(mutBars, bars)
	for i := splitAt + 1; i < len(mutBars); i++ {
		mutBars[i].open *= 4.5
		mutBars[i].high *= 6.0
		mutBars[i].low *= 0.2
		mutBars[i].close *= 5.0
		mutBars[i].volume *= 20.0
		mutBars[i].quote *= 50.0
	}

	o1, h1, l1, c1, v1, q1 := extractTavSlices(bars)
	o2, h2, l2, c2, v2, q2 := extractTavSlices(mutBars)

	for _, tc := range allBuilderCases() {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Vector no-lookahead check up through splitAt.
			vec1 := tc.runTav(o1, h1, l1, c1, v1, q1)
			vec2 := tc.runTav(o2, h2, l2, c2, v2, q2)
			prefixCount1 := 0
			for _, idx := range vec1.SrcIdx {
				if idx <= splitAt {
					prefixCount1++
				}
			}
			prefixCount2 := 0
			for _, idx := range vec2.SrcIdx {
				if idx <= splitAt {
					prefixCount2++
				}
			}
			if prefixCount1 == 0 || prefixCount1 != prefixCount2 {
				t.Fatalf("prefix brick count mismatch: %d vs %d", prefixCount1, prefixCount2)
			}
			for i := 0; i < prefixCount1; i++ {
				if vec1.Closes[i] != vec2.Closes[i] || vec1.Highs[i] != vec2.Highs[i] || vec1.Lows[i] != vec2.Lows[i] || vec1.Opens[i] != vec2.Opens[i] {
					t.Fatalf("tav lookahead leak at brick %d", i)
				}
			}

			// 2. Streaming no-lookahead + Clone() isolation check.
			orig := tc.makeBld()
			orig.Env().MaxCache = 64
			var origPrefixEMA []float64
			var clonedGood, clonedCorrupt syntheticRunner

			var origTailEMA, clonedGoodTailEMA []float64

			for i, b := range bars {
				cb := func(re *BarEnv) {
					val := EMA(re.Close, 14).Get(0)
					_ = RSI(re.Close, 14).Get(0)
					SupertrendDir(re.High, re.Low, re.Close, 10, 3.0)
					if i <= splitAt {
						origPrefixEMA = append(origPrefixEMA, val)
					} else {
						origTailEMA = append(origTailEMA, val)
					}
				}
				orig.Step(b.ts, b.open, b.high, b.low, b.close, b.volume, b.quote, b.buyVol, b.trades, cb)

				if i == splitAt {
					clonedGood = orig.CloneRunner()
					clonedCorrupt = orig.CloneRunner()
					// Feed extreme shocks to clonedCorrupt right away to verify zero shared state with orig & clonedGood.
					for j := splitAt + 1; j < len(mutBars); j++ {
						mb := mutBars[j]
						clonedCorrupt.Step(mb.ts, mb.open, mb.high, mb.low, mb.close, mb.volume, mb.quote, mb.buyVol, mb.trades, func(re *BarEnv) {
							_ = EMA(re.Close, 14).Get(0)
							_ = RSI(re.Close, 14).Get(0)
							SupertrendDir(re.High, re.Low, re.Close, 10, 3.0)
						})
					}
				} else if i > splitAt {
					clonedGood.Step(b.ts, b.open, b.high, b.low, b.close, b.volume, b.quote, b.buyVol, b.trades, func(re *BarEnv) {
						val := EMA(re.Close, 14).Get(0)
						_ = RSI(re.Close, 14).Get(0)
						SupertrendDir(re.High, re.Low, re.Close, 10, 3.0)
						clonedGoodTailEMA = append(clonedGoodTailEMA, val)
					})
				}
			}

			// Run a second builder on mutBars and confirm bit-identical prefix through splitAt.
			mutBld := tc.makeBld()
			mutBld.Env().MaxCache = 64
			var mutPrefixEMA []float64
			for i := 0; i <= splitAt; i++ {
				mb := mutBars[i]
				mutBld.Step(mb.ts, mb.open, mb.high, mb.low, mb.close, mb.volume, mb.quote, mb.buyVol, mb.trades, func(re *BarEnv) {
					val := EMA(re.Close, 14).Get(0)
					_ = RSI(re.Close, 14).Get(0)
					SupertrendDir(re.High, re.Low, re.Close, 10, 3.0)
					mutPrefixEMA = append(mutPrefixEMA, val)
				})
			}

			if len(origPrefixEMA) != len(mutPrefixEMA) {
				t.Fatalf("streaming prefix len mismatch: %d vs %d", len(origPrefixEMA), len(mutPrefixEMA))
			}
			for i := range origPrefixEMA {
				if math.Float64bits(origPrefixEMA[i]) != math.Float64bits(mutPrefixEMA[i]) {
					t.Fatalf("streaming bit mismatch at prefix %d: %v vs %v", i, origPrefixEMA[i], mutPrefixEMA[i])
				}
			}
			if len(origTailEMA) == 0 || len(origTailEMA) != len(clonedGoodTailEMA) {
				t.Fatalf("clone tail len mismatch: %d vs %d", len(origTailEMA), len(clonedGoodTailEMA))
			}
			for i := range origTailEMA {
				if math.Float64bits(origTailEMA[i]) != math.Float64bits(clonedGoodTailEMA[i]) {
					t.Fatalf("clone tail bit mismatch at %d: %v vs %v", i, origTailEMA[i], clonedGoodTailEMA[i])
				}
			}
		})
	}
}
