package banta

import (
	"fmt"
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

// TestTA04SignalFiltersOracle verifies Kalman1D, KalmanTrend, LaguerreFilter,
// LaguerreRSI, Butterworth2, and GaussianFilter against closed-form/hand-calculated oracles.
func TestTA04SignalFiltersOracle(t *testing.T) {
	nan := math.NaN()

	// 1. Kalman1D manual 3-step trace with leading & middle NaN:
	// q = 0.25, r = 1.0, input = [NaN, 10, 14, NaN, 12]
	// idx 0: NaN -> NaN
	// idx 1: init x=10, p=1.0 -> 10
	// idx 2: pPred=1.25, k=1.25/2.25=5/9, x=10 + (5/9)*4 = 110/9, p=(4/9)*1.25=5/9
	// idx 3: NaN -> NaN (state unchanged)
	// idx 4: pPred=5/9+1/4=29/36, k=(29/36)/(65/36)=29/65, x=110/9 + (29/65)*(12 - 110/9)
	inK := []float64{nan, 10.0, 14.0, nan, 12.0}
	x2 := 10.0 + (5.0/9.0)*4.0
	x4 := x2 + (29.0/65.0)*(12.0-x2)
	wantK1 := []float64{nan, 10.0, x2, nan, x4}
	assertExactOrTol(t, "tav.Kalman1D hand", tav.Kalman1D(inK, 0.25, 1.0), wantK1, 1e-13)

	// Faster Q/R adapts more strongly to a step jump than slower Q/R.
	stepIn := make([]float64, 20)
	for i := range stepIn {
		if i < 5 {
			stepIn[i] = 100.0
		} else {
			stepIn[i] = 200.0
		}
	}
	kFast := tav.Kalman1D(stepIn, 1.0, 1.0)
	kSlow := tav.Kalman1D(stepIn, 0.01, 1.0)
	if !(kFast[6] > kSlow[6] && kFast[4] == 100.0 && kSlow[4] == 100.0) {
		t.Fatalf("Kalman1D step response unexpected: fast=%v slow=%v", kFast[6], kSlow[6])
	}

	// 2. KalmanTrend on pure linear ramp y_t = 100 + 2.5*t converges to zero lag and velocity +2.5.
	ramp := make([]float64, 80)
	for i := range ramp {
		ramp[i] = 100.0 + 2.5*float64(i)
	}
	ktLvl, ktVel := tav.KalmanTrend(ramp, 0.1, 0.5)
	if math.Abs(ktVel[len(ramp)-1]-2.5) > 1e-4 || math.Abs(ktLvl[len(ramp)-1]-ramp[len(ramp)-1]) > 1e-3 {
		t.Fatalf("KalmanTrend ramp convergence failed: lvl=%.8f (want %.2f), vel=%.8f (want 2.5)",
			ktLvl[len(ramp)-1], ramp[len(ramp)-1], ktVel[len(ramp)-1])
	}

	// 3. LaguerreFilter: gamma=0 reduces to exact SWMA (p[t]+2*p[t-1]+2*p[t-2]+p[t-3])/6 from bar 3 onward.
	seq := []float64{10, 13, 19, 22, 16, 25, 31}
	lf0 := tav.LaguerreFilter(seq, 0.0)
	swma := tav.SWMA(seq)
	assertExactOrTol(t, "LaguerreFilter(gamma=0)==SWMA[3:]", lf0[3:], swma[3:], 1e-13)

	// LaguerreRSI: constant series -> [NaN, 50, 50, ...]; sustained uptrend -> >95; sustained downtrend -> <5.
	flat := []float64{50, 50, 50, 50, 50}
	assertExactOrTol(t, "LaguerreRSI flat", tav.LaguerreRSI(flat, 0.5), []float64{nan, 50, 50, 50, 50}, 1e-12)
	upSeq := make([]float64, 30)
	dnSeq := make([]float64, 30)
	for i := range upSeq {
		upSeq[i] = 100.0 + float64(i)*3.0
		dnSeq[i] = 200.0 - float64(i)*3.0
	}
	lrsiUp := tav.LaguerreRSI(upSeq, 0.5)
	lrsiDn := tav.LaguerreRSI(dnSeq, 0.5)
	if !(lrsiUp[29] > 99.0 && lrsiDn[29] < 1.0) {
		t.Fatalf("LaguerreRSI directional extremes failed: up=%v dn=%v", lrsiUp[29], lrsiDn[29])
	}

	// 4. Butterworth2 & GaussianFilter: exact DC gain == 1.0 on constant series,
	// Butterworth2 annihilates Nyquist alternating wave (+10/-10 around 100),
	// and GaussianFilter poles 1..4 order monotonically on step response.
	constArr := make([]float64, 25)
	nyquist := make([]float64, 60)
	for i := range nyquist {
		if i < 25 {
			constArr[i] = 42.75
		}
		if i%2 == 0 {
			nyquist[i] = 110.0
		} else {
			nyquist[i] = 90.0
		}
	}
	bwConst := tav.Butterworth2(constArr, 10)
	for i, v := range bwConst {
		if math.Abs(v-42.75) > 1e-12 {
			t.Fatalf("Butterworth2 DC gain[%d] = %.17g, want 42.75", i, v)
		}
	}
	bwNyq := tav.Butterworth2(nyquist, 10)
	if math.Abs(bwNyq[len(bwNyq)-1]-100.0) > 1e-4 {
		t.Fatalf("Butterworth2 Nyquist rejection failed: got %.8f, want ~100.0", bwNyq[len(bwNyq)-1])
	}

	// GaussianFilter period=1 is exact passthrough; at step bar, pole 1 > pole 2 > pole 3 > pole 4.
	assertExactOrTol(t, "GaussianFilter(period=1)", tav.GaussianFilter(seq, 1, 4), seq, 1e-13)
	g1 := tav.GaussianFilter(stepIn, 12, 1)
	g2 := tav.GaussianFilter(stepIn, 12, 2)
	g3 := tav.GaussianFilter(stepIn, 12, 3)
	g4 := tav.GaussianFilter(stepIn, 12, 4)
	if !(g1[5] > g2[5] && g2[5] > g3[5] && g3[5] > g4[5] && g4[5] > 100.0) {
		t.Fatalf("GaussianFilter pole ordering violated at step: g1=%v g2=%v g3=%v g4=%v", g1[5], g2[5], g3[5], g4[5])
	}
}

// TestTA04RollingStatsAndSelfSimilarity verifies ZScore, Skew, Kurt, RollingQuantile,
// RollingBeta, RSquare, Hurst, FDI, and ShannonEntropy against exact analytical values.
func TestTA04RollingStatsAndSelfSimilarity(t *testing.T) {
	nan := math.NaN()

	// 1. ZScore: [1, 2, 3, 4] (period=4) -> mean=2.5, pop_std=sqrt(1.25), z=(4-2.5)/sqrt(1.25).
	// Constant float [350.1, 350.1, 350.1, 350.1] must return exact 0.0 without IEEE rounding blowup.
	zs := tav.ZScore([]float64{1, 2, 3, 4, 350.1, 350.1, 350.1, 350.1}, 4)
	wantZ3 := 1.5 / math.Sqrt(1.25)
	if math.Abs(zs[3]-wantZ3) > 1e-13 || zs[7] != 0.0 {
		t.Fatalf("ZScore mismatch: zs[3]=%.17g (want %.17g), zs[7]=%.17g (want 0)", zs[3], wantZ3, zs[7])
	}

	// 2. Skew:
	// - [1, 1, 1, 10] (n=4): exact adjusted sample skewness = +2.0
	// - [-10, -1, -1, -1] (n=4): exact adjusted sample skewness = -2.0
	// - [1, 2, 3, 4] (symmetric): 0.0
	// - [350.1, 350.1, 350.1, 350.1] (constant): 0.0 (immune to sum rounding!)
	assertExactOrTol(t, "Skew right spike", tav.Skew([]float64{1, 1, 1, 10}, 4), []float64{nan, nan, nan, 2.0}, 1e-13)
	assertExactOrTol(t, "Skew left spike", tav.Skew([]float64{-10, -1, -1, -1}, 4), []float64{nan, nan, nan, -2.0}, 1e-13)
	assertExactOrTol(t, "Skew symmetric", tav.Skew([]float64{1, 2, 3, 4}, 4), []float64{nan, nan, nan, 0.0}, 1e-13)
	assertExactOrTol(t, "Skew constant 350.1", tav.Skew([]float64{350.1, 350.1, 350.1}, 3), []float64{nan, nan, 0.0}, 0)

	// 3. Kurt:
	// - [1, 2, 3, 4] (n=4): exact sample excess kurtosis = -1.2
	// - [0, 0, 0, 0, 10] (n=5): single outlier identity => exact sample excess kurtosis = +5.0
	// - [350.1, 350.1, 350.1, 350.1]: 0.0
	assertExactOrTol(t, "Kurt uniform4", tav.Kurt([]float64{1, 2, 3, 4}, 4), []float64{nan, nan, nan, -1.2}, 1e-12)
	assertExactOrTol(t, "Kurt spike5", tav.Kurt([]float64{0, 0, 0, 0, 10}, 5), []float64{nan, nan, nan, nan, 5.0}, 1e-12)
	assertExactOrTol(t, "Kurt constant 350.1", tav.Kurt([]float64{350.1, 350.1, 350.1, 350.1}, 4), []float64{nan, nan, nan, 0.0}, 0)

	// 4. RollingQuantile: linear interpolation on [10, 40, 20, 30] -> sorted [10, 20, 30, 40]:
	// q=0 -> 10, q=0.25 -> 17.5, q=0.5 -> 25.0, q=0.75 -> 32.5, q=1 -> 40.
	qIn := []float64{10, 40, 20, 30}
	assertExactOrTol(t, "Quantile 0.00", tav.RollingQuantile(qIn, 4, 0.00), []float64{nan, nan, nan, 10.0}, 1e-13)
	assertExactOrTol(t, "Quantile 0.25", tav.RollingQuantile(qIn, 4, 0.25), []float64{nan, nan, nan, 17.5}, 1e-13)
	assertExactOrTol(t, "Quantile 0.50", tav.RollingQuantile(qIn, 4, 0.50), []float64{nan, nan, nan, 25.0}, 1e-13)
	assertExactOrTol(t, "Quantile 0.75", tav.RollingQuantile(qIn, 4, 0.75), []float64{nan, nan, nan, 32.5}, 1e-13)
	assertExactOrTol(t, "Quantile 1.00", tav.RollingQuantile(qIn, 4, 1.00), []float64{nan, nan, nan, 40.0}, 1e-13)

	// 5. RollingBeta & RSquare:
	// Exact linear y = 3.5 - 2.25*x -> beta=-2.25, alpha=3.5; constant x -> NaN.
	xs := []float64{10, 12, 15, 19, 25, 25, 25, 25}
	ys := make([]float64, len(xs))
	for i, x := range xs {
		ys[i] = 3.5 - 2.25*x
	}
	beta, alpha := tav.RollingBeta(ys, xs, 4)
	if math.Abs(beta[3]-(-2.25)) > 1e-12 || math.Abs(alpha[3]-3.5) > 1e-12 {
		t.Fatalf("RollingBeta exact line failed: beta=%v alpha=%v", beta[3], alpha[3])
	}
	if !math.IsNaN(beta[7]) || !math.IsNaN(alpha[7]) {
		t.Fatalf("RollingBeta constant x expected NaN, got beta=%v alpha=%v", beta[7], alpha[7])
	}

	// RSquare: pure line -> 1.0; symmetric parabola [4, 1, 0, 1, 4] -> 0.0; flat -> 0.0.
	assertExactOrTol(t, "RSquare line", tav.RSquare([]float64{10, 7, 4, 1, -2}, 5), []float64{nan, nan, nan, nan, 1.0}, 1e-13)
	assertExactOrTol(t, "RSquare symmetric parabola", tav.RSquare([]float64{4, 1, 0, 1, 4}, 5), []float64{nan, nan, nan, nan, 0.0}, 1e-13)
	assertExactOrTol(t, "RSquare flat", tav.RSquare([]float64{9, 9, 9, 9}, 4), []float64{nan, nan, nan, 0.0}, 0)

	// 6. Hurst & FDI:
	// Pure straight-line trend -> Hurst > 0.7 & FDI < 1.35;
	// Pure geometric trend -> Hurst > 0.7;
	// Alternating sawtooth mean reversion -> Hurst < 0.4 & FDI == 2.0!
	const winH = 32
	linTrend := make([]float64, winH)
	geoTrend := make([]float64, winH)
	sawTooth := make([]float64, winH)
	for i := 0; i < winH; i++ {
		linTrend[i] = 100.0 + 2.0*float64(i)
		geoTrend[i] = 100.0 * math.Pow(1.015, float64(i))
		if i%2 == 0 {
			sawTooth[i] = 102.0
		} else {
			sawTooth[i] = 98.0
		}
	}
	hLin := tav.Hurst(linTrend, winH)[winH-1]
	hGeo := tav.Hurst(geoTrend, winH)[winH-1]
	hSaw := tav.Hurst(sawTooth, winH)[winH-1]
	if !(hLin > 0.7 && hGeo > 0.7 && hSaw < 0.4) {
		t.Fatalf("Hurst regime separation failed: lin=%.4f (want >0.7), geo=%.4f (want >0.7), saw=%.4f (want <0.4)",
			hLin, hGeo, hSaw)
	}
	// Also verify minimum period=8 still separates straight line (>0.7) vs sawtooth (<0.4).
	if h8Lin, h8Saw := tav.Hurst(linTrend[:8], 8)[7], tav.Hurst(sawTooth[:8], 8)[7]; !(h8Lin > 0.7 && h8Saw < 0.4) {
		t.Fatalf("Hurst(period=8) separation failed: lin=%.4f saw=%.4f", h8Lin, h8Saw)
	}

	fdiLin := tav.FDI(linTrend, winH)[winH-1]
	fdiSaw := tav.FDI(sawTooth, winH)[winH-1]
	fdiFlat := tav.FDI([]float64{50, 50, 50, 50}, 4)[3]
	if !(fdiLin < 1.30 && fdiLin >= 1.0 && math.Abs(fdiSaw-2.0) < 1e-12 && fdiFlat == 1.0) {
		t.Fatalf("FDI regime check failed: lin=%.4f, saw=%.4f, flat=%.4f", fdiLin, fdiSaw, fdiFlat)
	}

	// 7. ShannonEntropy:
	// - Uniform occupancy [0, 1, 2, 3] across 4 bins -> exact 1.0
	// - Binary occupancy [0, 0, 10, 10] across 4 bins -> ln(2)/ln(4) = 0.5
	// - Constant [5, 5, 5, 5] -> 0.0
	assertExactOrTol(t, "ShannonEntropy uniform", tav.ShannonEntropy([]float64{0, 1, 2, 3}, 4, 4), []float64{nan, nan, nan, 1.0}, 1e-13)
	assertExactOrTol(t, "ShannonEntropy binary4", tav.ShannonEntropy([]float64{0, 0, 10, 10}, 4, 4), []float64{nan, nan, nan, 0.5}, 1e-13)
	assertExactOrTol(t, "ShannonEntropy flat", tav.ShannonEntropy([]float64{5, 5, 5, 5}, 4, 4), []float64{nan, nan, nan, 0.0}, 0)
}

// TestTA04OHLCVolatilityEstimators verifies ParkinsonVol, GarmanKlassVol, and YangZhangVol.
func TestTA04OHLCVolatilityEstimators(t *testing.T) {
	// 1. Pure overnight-gap-only series (each bar has O == H == L == C, alternating 100 and 110):
	// Intraday H/L == 1 and C/O == 1 => ParkinsonVol == 0 and GarmanKlassVol == 0!
	// Meanwhile overnight log returns alternate +ln(1.1) and -ln(1.1), so YangZhangVol > 0
	// and equals exact sample std of overnight log returns!
	n := 8
	o, h, l, c := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	for i := 0; i < n; i++ {
		p := 100.0
		if i%2 == 1 {
			p = 110.0
		}
		o[i], h[i], l[i], c[i] = p, p, p, p
	}
	pk := tav.ParkinsonVol(h, l, 4)
	gk := tav.GarmanKlassVol(o, h, l, c, 4)
	yz := tav.YangZhangVol(o, h, l, c, 4)

	if pk[7] != 0.0 || gk[7] != 0.0 {
		t.Fatalf("expected intraday range vol == 0 on gap-only flat bars, got pk=%v gk=%v", pk[7], gk[7])
	}
	// Over 4 overnight transitions [+g, -g, +g, -g] (g = ln(1.1)):
	// mean = 0, sum(o_i^2) = 4*g^2, varO = 4*g^2 / 3 => yz = sqrt(4/3)*g!
	g := math.Log(1.1)
	wantYZ := math.Sqrt(4.0/3.0) * g
	if !math.IsNaN(yz[3]) || math.Abs(yz[4]-wantYZ) > 1e-13 || math.Abs(yz[7]-wantYZ) > 1e-13 {
		t.Fatalf("YangZhangVol overnight gap oracle mismatch: yz[3]=%v (want NaN), yz[4]=%.17g, want %.17g", yz[3], yz[4], wantYZ)
	}

	// 2. Exact single-bar Parkinson & Garman-Klass formula check (period=2):
	// Bar 0: O=100, H=110, L=90, C=105
	// Bar 1: O=105, H=115, L=95, C=100
	o2 := []float64{100, 105}
	h2 := []float64{110, 115}
	l2 := []float64{90, 95}
	c2 := []float64{105, 100}
	hl0, hl1 := math.Log(110.0/90.0), math.Log(115.0/95.0)
	co0, co1 := math.Log(105.0/100.0), math.Log(100.0/105.0)
	wantPK2 := math.Sqrt((hl0*hl0 + hl1*hl1) / (8.0 * math.Ln2))
	k2 := 2.0*math.Ln2 - 1.0
	wantGK2 := math.Sqrt(0.5 * ((0.5*hl0*hl0 - k2*co0*co0) + (0.5*hl1*hl1 - k2*co1*co1)))
	gotPK2 := tav.ParkinsonVol(h2, l2, 2)[1]
	gotGK2 := tav.GarmanKlassVol(o2, h2, l2, c2, 2)[1]
	if math.Abs(gotPK2-wantPK2) > 1e-14 || math.Abs(gotGK2-wantGK2) > 1e-14 {
		t.Fatalf("Parkinson/GK exact formula mismatch: pk=%.17g (want %.17g), gk=%.17g (want %.17g)",
			gotPK2, wantPK2, gotGK2, wantGK2)
	}
}

// TestTA04LorentzianKNNZeroLookaheadAndFeatures proves strict zero-lookahead causality
// (mutating bars t+1..T has bit-for-bit zero effect on outputs <= t) and 2/3/4 feature support.
func TestTA04LorentzianKNNZeroLookaheadAndFeatures(t *testing.T) {
	// 1. Regime-separable synthetic classification check (2, 3, and 4 features):
	// When features are near (+10, +20), close rises over the next 4 bars;
	// when features are near (-10, -20), close falls over the next 4 bars.
	const n = 120
	cls := make([]float64, n)
	f1 := make([]float64, n)
	f2 := make([]float64, n)
	f3 := make([]float64, n)
	f4 := make([]float64, n)
	price := 500.0
	for i := 0; i < n; i++ {
		cycle := (i / 8) % 2 // 8 bars bull regime, 8 bars bear regime, horizon=4
		if cycle == 0 {
			f1[i] = 10.0 + 0.1*float64(i%4)
			f2[i] = 20.0 - 0.1*float64(i%3)
			f3[i] = 5.0
			f4[i] = 1.0
			price += 2.0
		} else {
			f1[i] = -10.0 - 0.1*float64(i%4)
			f2[i] = -20.0 + 0.1*float64(i%3)
			f3[i] = -5.0
			f4[i] = -1.0
			price -= 2.0
		}
		cls[i] = price
	}

	// At bar i = 80 (start of bull regime, next 4 bars rise, matching past starts of bull regimes):
	knn2 := tav.LorentzianKNN(cls, f1, f2, nil, nil, 70, 5, 4, 1)
	knn3 := tav.LorentzianKNN(cls, f1, f2, f3, nil, 70, 5, 4, 2)
	knn4 := tav.LorentzianKNN(cls, f1, f2, f3, f4, 70, 5, 4, 1)
	if knn2[80] != 5.0 || knn3[80] != 5.0 || knn4[80] != 5.0 {
		t.Fatalf("LorentzianKNN bull regime expected +5, got 2f=%v 3f=%v 4f=%v", knn2[80], knn3[80], knn4[80])
	}
	// At bar i = 88 (start of bear regime, next 4 bars fall):
	if knn2[88] != -5.0 || knn3[88] != -5.0 || knn4[88] != -5.0 {
		t.Fatalf("LorentzianKNN bear regime expected -5, got 2f=%v 3f=%v 4f=%v", knn2[88], knn3[88], knn4[88])
	}

	// 2. STRICT ZERO-LOOKAHEAD PROOF across multiple cutoffs t on realistic OHLCV stream:
	ksOrig := buildTA03LongStream(160, true)
	runStreamKNN := func(ks []Kline) (k2, k4 []float64) {
		e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		if err != nil {
			t.Fatal(err)
		}
		k2 = make([]float64, 0, len(ks))
		k4 = make([]float64, 0, len(ks))
		RunFakeEnv(e, ks, func(_ int, _ Kline) {
			feat1 := RSI(e.Close, 9)
			feat2 := CCI(e.Close, 10)
			feat3 := ADX(e.High, e.Low, e.Close, 9)
			feat4 := ZScore(e.Close, 10)
			k2 = append(k2, LorentzianKNN(e.Close, feat1, feat2, nil, nil, 60, 7, 5, 2).Get(0))
			k4 = append(k4, LorentzianKNN(e.Close, feat1, feat2, feat3, feat4, 60, 7, 5, 1).Get(0))
		})
		return k2, k4
	}

	baseS2, baseS4 := runStreamKNN(ksOrig)
	_, hOrig, lOrig, cOrig, _, _ := extractOHLCV(ksOrig)
	f1Orig := tav.RSI(cOrig, 9)
	f2Orig := tav.CCI(cOrig, 10)
	f3Orig := tav.ADX(hOrig, lOrig, cOrig, 9)
	f4Orig := tav.ZScore(cOrig, 10)
	baseV2 := tav.LorentzianKNN(cOrig, f1Orig, f2Orig, nil, nil, 60, 7, 5, 2)
	baseV4 := tav.LorentzianKNN(cOrig, f1Orig, f2Orig, f3Orig, f4Orig, 60, 7, 5, 1)

	assertExactOrTol(t, "LorentzianKNN(2f) stream==vec", baseS2, baseV2, 0)
	assertExactOrTol(t, "LorentzianKNN(4f) stream==vec", baseS4, baseV4, 0)

	for _, cutoff := range []int{40, 75, 115} {
		ksMut := make([]Kline, len(ksOrig))
		copy(ksMut, ksOrig)
		for j := cutoff + 1; j < len(ksMut); j++ {
			if j%5 == 0 {
				ksMut[j].Close = math.NaN()
				ksMut[j].High = math.NaN()
				ksMut[j].Low = math.NaN()
			} else if j%2 == 0 {
				ksMut[j].Close = 9_999_999.0
				ksMut[j].High = 10_000_500.0
				ksMut[j].Low = 9_999_000.0
			} else {
				ksMut[j].Close = 0.01
				ksMut[j].High = 0.02
				ksMut[j].Low = 0.005
			}
		}
		mutS2, mutS4 := runStreamKNN(ksMut)
		_, hMut, lMut, cMut, _, _ := extractOHLCV(ksMut)
		mutV2 := tav.LorentzianKNN(cMut, tav.RSI(cMut, 9), tav.CCI(cMut, 10), nil, nil, 60, 7, 5, 2)
		mutV4 := tav.LorentzianKNN(cMut, tav.RSI(cMut, 9), tav.CCI(cMut, 10), tav.ADX(hMut, lMut, cMut, 9), tav.ZScore(cMut, 10), 60, 7, 5, 1)

		// Bit-for-bit (tol == 0) identical on [0 .. cutoff]!
		assertExactOrTol(t, fmt.Sprintf("ZeroLookahead stream2 cutoff=%d", cutoff), mutS2[:cutoff+1], baseS2[:cutoff+1], 0)
		assertExactOrTol(t, fmt.Sprintf("ZeroLookahead stream4 cutoff=%d", cutoff), mutS4[:cutoff+1], baseS4[:cutoff+1], 0)
		assertExactOrTol(t, fmt.Sprintf("ZeroLookahead vec2 cutoff=%d", cutoff), mutV2[:cutoff+1], baseV2[:cutoff+1], 0)
		assertExactOrTol(t, fmt.Sprintf("ZeroLookahead vec4 cutoff=%d", cutoff), mutV4[:cutoff+1], baseV4[:cutoff+1], 0)
	}
}

// TestTA04RollingKMeans3Deterministic verifies deterministic convergence, centroid sorting,
// cluster assignments 0/1/2, and default maxIter<=0 equivalence.
func TestTA04RollingKMeans3Deterministic(t *testing.T) {
	// Window of 9 points with three tight clusters around 10, 50, and 90:
	src := []float64{9.0, 10.0, 11.0, 49.0, 50.0, 51.0, 89.0, 90.0, 91.0, 10.2, 50.3}
	cls, low, mid, high := tav.RollingKMeans3(src, 9, 0) // maxIter=0 -> defaults to 10
	cls10, low10, mid10, high10 := tav.RollingKMeans3(src, 9, 10)
	assertExactOrTol(t, "KMeans3 default iter cls", cls, cls10, 0)
	assertExactOrTol(t, "KMeans3 default iter low", low, low10, 0)
	assertExactOrTol(t, "KMeans3 default iter mid", mid, mid10, 0)
	assertExactOrTol(t, "KMeans3 default iter high", high, high10, 0)

	// At index 8: window is [9,10,11, 49,50,51, 89,90,91], cur=91 -> centroids (10, 50, 90), cluster=2!
	if cls[8] != 2.0 || math.Abs(low[8]-10.0) > 1e-12 || math.Abs(mid[8]-50.0) > 1e-12 || math.Abs(high[8]-90.0) > 1e-12 {
		t.Fatalf("KMeans3[8] got cls=%v centroids=(%v,%v,%v), want 2 and (10,50,90)", cls[8], low[8], mid[8], high[8])
	}
	// At index 9: cur=10.2 -> low cluster 0! At index 10: cur=50.3 -> mid cluster 1!
	if cls[9] != 0.0 || cls[10] != 1.0 {
		t.Fatalf("KMeans3 cluster assignments got [9]=%v [10]=%v, want 0 and 1", cls[9], cls[10])
	}

	// Skewed outlier test (7 low values, 1 mid, 1 extreme spike — where quartile tie fallback must recover all 3 clusters):
	skewed := []float64{1, 1, 1, 1, 1, 1, 1, 20, 100}
	sCls, sLow, sMid, sHigh := tav.RollingKMeans3(skewed, 9, 10)
	if sCls[8] != 2.0 || math.Abs(sLow[8]-1.0) > 1e-12 || math.Abs(sMid[8]-20.0) > 1e-12 || math.Abs(sHigh[8]-100.0) > 1e-12 {
		t.Fatalf("KMeans3 skewed fallback failed: cls=%v centroids=(%v,%v,%v)", sCls[8], sLow[8], sMid[8], sHigh[8])
	}
}

type ta04Outputs struct {
	k1                   []float64
	ktLvl, ktVel         []float64
	lagF, lagRSI         []float64
	bw2                  []float64
	gf3                  []float64
	zscore, skew, kurt   []float64
	q50                  []float64
	beta, alpha          []float64
	r2                   []float64
	hurst, fdi, ent      []float64
	pkVol, gkVol, yzVol  []float64
	knn                  []float64
	kmCls, kmL, kmM, kmH []float64
}

func collectTA04Stream(t *testing.T, ks []Kline, maxCache int) (*BarEnv, ta04Outputs) {
	t.Helper()
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	e.MaxCache = maxCache
	n := len(ks)
	out := ta04Outputs{
		k1: make([]float64, 0, n), ktLvl: make([]float64, 0, n), ktVel: make([]float64, 0, n),
		lagF: make([]float64, 0, n), lagRSI: make([]float64, 0, n),
		bw2: make([]float64, 0, n), gf3: make([]float64, 0, n),
		zscore: make([]float64, 0, n), skew: make([]float64, 0, n), kurt: make([]float64, 0, n),
		q50: make([]float64, 0, n), beta: make([]float64, 0, n), alpha: make([]float64, 0, n),
		r2: make([]float64, 0, n), hurst: make([]float64, 0, n), fdi: make([]float64, 0, n), ent: make([]float64, 0, n),
		pkVol: make([]float64, 0, n), gkVol: make([]float64, 0, n), yzVol: make([]float64, 0, n),
		knn:   make([]float64, 0, n),
		kmCls: make([]float64, 0, n), kmL: make([]float64, 0, n), kmM: make([]float64, 0, n), kmH: make([]float64, 0, n),
	}

	RunFakeEnv(e, ks, func(_ int, _ Kline) {
		out.k1 = append(out.k1, Kalman1D(e.Close, 0.05, 0.5).Get(0))
		kl, kv := KalmanTrend(e.Close, 0.02, 0.5)
		out.ktLvl = append(out.ktLvl, kl.Get(0))
		out.ktVel = append(out.ktVel, kv.Get(0))
		out.lagF = append(out.lagF, LaguerreFilter(e.Close, 0.6).Get(0))
		out.lagRSI = append(out.lagRSI, LaguerreRSI(e.Close, 0.6).Get(0))
		out.bw2 = append(out.bw2, Butterworth2(e.Close, 16).Get(0))
		out.gf3 = append(out.gf3, GaussianFilter(e.Close, 20, 3).Get(0))
		out.zscore = append(out.zscore, ZScore(e.Close, 20).Get(0))
		out.skew = append(out.skew, Skew(e.Close, 20).Get(0))
		out.kurt = append(out.kurt, Kurt(e.Close, 20).Get(0))
		out.q50 = append(out.q50, RollingQuantile(e.Close, 20, 0.5).Get(0))
		bt, al := RollingBeta(e.Close, e.Open, 20)
		out.beta = append(out.beta, bt.Get(0))
		out.alpha = append(out.alpha, al.Get(0))
		out.r2 = append(out.r2, RSquare(e.Close, 20).Get(0))
		out.hurst = append(out.hurst, Hurst(e.Close, 24).Get(0))
		out.fdi = append(out.fdi, FDI(e.Close, 20).Get(0))
		out.ent = append(out.ent, ShannonEntropy(e.Close, 20, 8).Get(0))
		out.pkVol = append(out.pkVol, ParkinsonVol(e.High, e.Low, 14).Get(0))
		out.gkVol = append(out.gkVol, GarmanKlassVol(e.Open, e.High, e.Low, e.Close, 14).Get(0))
		out.yzVol = append(out.yzVol, YangZhangVol(e.Open, e.High, e.Low, e.Close, 14).Get(0))

		f1 := RSI(e.Close, 14)
		f2 := ZScore(e.Close, 14)
		f3 := LaguerreRSI(e.Close, 0.5)
		out.knn = append(out.knn, LorentzianKNN(e.Close, f1, f2, f3, nil, 120, 8, 4, 2).Get(0))

		atr := ATR(e.High, e.Low, e.Close, 14)
		kc, klc, kmc, khc := RollingKMeans3(atr, 30, 10)
		out.kmCls = append(out.kmCls, kc.Get(0))
		out.kmL = append(out.kmL, klc.Get(0))
		out.kmM = append(out.kmM, kmc.Get(0))
		out.kmH = append(out.kmH, khc.Get(0))
	})
	return e, out
}

func computeTA04Vector(ks []Kline) ta04Outputs {
	o, h, l, c, _, _ := extractOHLCV(ks)
	kl, kv := tav.KalmanTrend(c, 0.02, 0.5)
	bt, al := tav.RollingBeta(c, o, 20)
	f1 := tav.RSI(c, 14)
	f2 := tav.ZScore(c, 14)
	f3 := tav.LaguerreRSI(c, 0.5)
	atr := tav.ATR(h, l, c, 14)
	kc, klc, kmc, khc := tav.RollingKMeans3(atr, 30, 10)
	return ta04Outputs{
		k1:     tav.Kalman1D(c, 0.05, 0.5),
		ktLvl:  kl,
		ktVel:  kv,
		lagF:   tav.LaguerreFilter(c, 0.6),
		lagRSI: tav.LaguerreRSI(c, 0.6),
		bw2:    tav.Butterworth2(c, 16),
		gf3:    tav.GaussianFilter(c, 20, 3),
		zscore: tav.ZScore(c, 20),
		skew:   tav.Skew(c, 20),
		kurt:   tav.Kurt(c, 20),
		q50:    tav.RollingQuantile(c, 20, 0.5),
		beta:   bt,
		alpha:  al,
		r2:     tav.RSquare(c, 20),
		hurst:  tav.Hurst(c, 24),
		fdi:    tav.FDI(c, 20),
		ent:    tav.ShannonEntropy(c, 20, 8),
		pkVol:  tav.ParkinsonVol(h, l, 14),
		gkVol:  tav.GarmanKlassVol(o, h, l, c, 14),
		yzVol:  tav.YangZhangVol(o, h, l, c, 14),
		knn:    tav.LorentzianKNN(c, f1, f2, f3, nil, 120, 8, 4, 2),
		kmCls:  kc,
		kmL:    klc,
		kmM:    kmc,
		kmH:    khc,
	}
}

func sliceTA04From(o ta04Outputs, idx int) ta04Outputs {
	return ta04Outputs{
		k1: o.k1[idx:], ktLvl: o.ktLvl[idx:], ktVel: o.ktVel[idx:],
		lagF: o.lagF[idx:], lagRSI: o.lagRSI[idx:],
		bw2: o.bw2[idx:], gf3: o.gf3[idx:],
		zscore: o.zscore[idx:], skew: o.skew[idx:], kurt: o.kurt[idx:],
		q50: o.q50[idx:], beta: o.beta[idx:], alpha: o.alpha[idx:],
		r2: o.r2[idx:], hurst: o.hurst[idx:], fdi: o.fdi[idx:], ent: o.ent[idx:],
		pkVol: o.pkVol[idx:], gkVol: o.gkVol[idx:], yzVol: o.yzVol[idx:],
		knn:   o.knn[idx:],
		kmCls: o.kmCls[idx:], kmL: o.kmL[idx:], kmM: o.kmM[idx:], kmH: o.kmH[idx:],
	}
}

func assertTA04Parity(t *testing.T, prefix string, got, want ta04Outputs, tol float64, minFinite int) {
	t.Helper()
	pairs := []struct {
		name string
		g, w []float64
	}{
		{"Kalman1D", got.k1, want.k1},
		{"KalmanTrend.lvl", got.ktLvl, want.ktLvl},
		{"KalmanTrend.vel", got.ktVel, want.ktVel},
		{"LaguerreFilter", got.lagF, want.lagF},
		{"LaguerreRSI", got.lagRSI, want.lagRSI},
		{"Butterworth2", got.bw2, want.bw2},
		{"GaussianFilter", got.gf3, want.gf3},
		{"ZScore", got.zscore, want.zscore},
		{"Skew", got.skew, want.skew},
		{"Kurt", got.kurt, want.kurt},
		{"RollingQuantile", got.q50, want.q50},
		{"RollingBeta.beta", got.beta, want.beta},
		{"RollingBeta.alpha", got.alpha, want.alpha},
		{"RSquare", got.r2, want.r2},
		{"Hurst", got.hurst, want.hurst},
		{"FDI", got.fdi, want.fdi},
		{"ShannonEntropy", got.ent, want.ent},
		{"ParkinsonVol", got.pkVol, want.pkVol},
		{"GarmanKlassVol", got.gkVol, want.gkVol},
		{"YangZhangVol", got.yzVol, want.yzVol},
		{"LorentzianKNN", got.knn, want.knn},
		{"RollingKMeans3.cls", got.kmCls, want.kmCls},
		{"RollingKMeans3.low", got.kmL, want.kmL},
		{"RollingKMeans3.mid", got.kmM, want.kmM},
		{"RollingKMeans3.high", got.kmH, want.kmH},
	}
	for _, p := range pairs {
		assertExactOrTol(t, prefix+"/"+p.name, p.g, p.w, tol)
		finite := 0
		for _, v := range p.g {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				finite++
			}
		}
		if finite < minFinite {
			t.Fatalf("%s/%s produced too few finite values: got %d, want >= %d", prefix, p.name, finite, minFinite)
		}
	}
	// Verify domain invariants on all finite outputs.
	for i := range got.r2 {
		if !math.IsNaN(got.r2[i]) && (got.r2[i] < 0 || got.r2[i] > 1) {
			t.Fatalf("%s/RSquare[%d] out of [0,1]: %v", prefix, i, got.r2[i])
		}
		if !math.IsNaN(got.hurst[i]) && (got.hurst[i] < 0 || got.hurst[i] > 1) {
			t.Fatalf("%s/Hurst[%d] out of [0,1]: %v", prefix, i, got.hurst[i])
		}
		if !math.IsNaN(got.fdi[i]) && (got.fdi[i] < 1 || got.fdi[i] > 2) {
			t.Fatalf("%s/FDI[%d] out of [1,2]: %v", prefix, i, got.fdi[i])
		}
		if !math.IsNaN(got.ent[i]) && (got.ent[i] < 0 || got.ent[i] > 1) {
			t.Fatalf("%s/ShannonEntropy[%d] out of [0,1]: %v", prefix, i, got.ent[i])
		}
		if !math.IsNaN(got.lagRSI[i]) && (got.lagRSI[i] < 0 || got.lagRSI[i] > 100) {
			t.Fatalf("%s/LaguerreRSI[%d] out of [0,100]: %v", prefix, i, got.lagRSI[i])
		}
		if !math.IsNaN(got.knn[i]) && (got.knn[i] < -8 || got.knn[i] > 8) {
			t.Fatalf("%s/LorentzianKNN[%d] out of [-8,8]: %v", prefix, i, got.knn[i])
		}
		if !math.IsNaN(got.kmCls[i]) {
			if !(got.kmCls[i] == 0 || got.kmCls[i] == 1 || got.kmCls[i] == 2) {
				t.Fatalf("%s/RollingKMeans3.cls[%d] invalid: %v", prefix, i, got.kmCls[i])
			}
			if !(got.kmL[i] <= got.kmM[i] && got.kmM[i] <= got.kmH[i]) {
				t.Fatalf("%s/RollingKMeans3 centroids unsorted at %d: (%v, %v, %v)", prefix, i, got.kmL[i], got.kmM[i], got.kmH[i])
			}
		}
	}
}

// TestTA04LongStreamCutParityAndCloneIsolation verifies 3,500-bar zero Cut drift
// (including leading/middle/partial NaNs and extreme MaxCache=64 where lookback=120 > MaxCache!),
// DupMore Clone isolation, cache key distinctness, and invalid parameter guards.
func TestTA04LongStreamCutParityAndCloneIsolation(t *testing.T) {
	const totalBars = 3500

	// 1. 3,500-bar NaN-rich stream with MaxCache=1500 and extreme MaxCache=64 (note lookback=120 > 64!).
	ksNaN := buildTA03LongStream(totalBars, true)
	wantNaN := computeTA04Vector(ksNaN)
	for _, cache := range []int{1500, 64} {
		t.Run(fmt.Sprintf("NaN3500_MaxCache%d", cache), func(t *testing.T) {
			env, got := collectTA04Stream(t, ksNaN, cache)
			if env.Close.Len() > int(float64(cache)*1.5) {
				t.Fatalf("expected Series.Cut to cap Close.Len <= %d, got %d", int(float64(cache)*1.5), env.Close.Len())
			}
			assertTA04Parity(t, fmt.Sprintf("NaN3500/Cache%d", cache), got, wantNaN, 1e-11, 3200)
		})
	}

	// 2. Clone isolation across DupMore for all TA-04 state machines.
	const split = 1100
	env, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	env.MaxCache = 1500

	stepOne := func(e *BarEnv) [25]float64 {
		kl, kv := KalmanTrend(e.Close, 0.02, 0.5)
		bt, al := RollingBeta(e.Close, e.Open, 20)
		f1 := RSI(e.Close, 14)
		f2 := ZScore(e.Close, 14)
		f3 := LaguerreRSI(e.Close, 0.5)
		atr := ATR(e.High, e.Low, e.Close, 14)
		kc, klc, kmc, khc := RollingKMeans3(atr, 30, 10)
		return [25]float64{
			Kalman1D(e.Close, 0.05, 0.5).Get(0),
			kl.Get(0), kv.Get(0),
			LaguerreFilter(e.Close, 0.6).Get(0),
			LaguerreRSI(e.Close, 0.6).Get(0),
			Butterworth2(e.Close, 16).Get(0),
			GaussianFilter(e.Close, 20, 3).Get(0),
			ZScore(e.Close, 20).Get(0),
			Skew(e.Close, 20).Get(0),
			Kurt(e.Close, 20).Get(0),
			RollingQuantile(e.Close, 20, 0.5).Get(0),
			bt.Get(0), al.Get(0),
			RSquare(e.Close, 20).Get(0),
			Hurst(e.Close, 24).Get(0),
			FDI(e.Close, 20).Get(0),
			ShannonEntropy(e.Close, 20, 8).Get(0),
			ParkinsonVol(e.High, e.Low, 14).Get(0),
			GarmanKlassVol(e.Open, e.High, e.Low, e.Close, 14).Get(0),
			YangZhangVol(e.Open, e.High, e.Low, e.Close, 14).Get(0),
			LorentzianKNN(e.Close, f1, f2, f3, nil, 120, 8, 4, 2).Get(0),
			kc.Get(0), klc.Get(0), kmc.Get(0), khc.Get(0),
		}
	}

	for i := 0; i <= split; i++ {
		b := ksNaN[i]
		if err := env.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		_ = stepOne(env)
	}
	cloned := env.Clone()

	// Shock original env with huge synthetic outliers to detect any shared slice/pointer in DupMore.
	for i := split + 1; i < split+400; i++ {
		shock := 500_000.0 + float64((i*73)%900)*200.0
		if err := env.OnBar(int64(i+1)*60_000, shock-100, shock+900, shock-900, shock+250, 9999, 0, 0, 1); err != nil {
			t.Fatal(err)
		}
		_ = stepOne(env)
	}

	rem := totalBars - (split + 1)
	gotClone := ta04Outputs{
		k1: make([]float64, 0, rem), ktLvl: make([]float64, 0, rem), ktVel: make([]float64, 0, rem),
		lagF: make([]float64, 0, rem), lagRSI: make([]float64, 0, rem),
		bw2: make([]float64, 0, rem), gf3: make([]float64, 0, rem),
		zscore: make([]float64, 0, rem), skew: make([]float64, 0, rem), kurt: make([]float64, 0, rem),
		q50: make([]float64, 0, rem), beta: make([]float64, 0, rem), alpha: make([]float64, 0, rem),
		r2: make([]float64, 0, rem), hurst: make([]float64, 0, rem), fdi: make([]float64, 0, rem), ent: make([]float64, 0, rem),
		pkVol: make([]float64, 0, rem), gkVol: make([]float64, 0, rem), yzVol: make([]float64, 0, rem),
		knn:   make([]float64, 0, rem),
		kmCls: make([]float64, 0, rem), kmL: make([]float64, 0, rem), kmM: make([]float64, 0, rem), kmH: make([]float64, 0, rem),
	}
	for i := split + 1; i < totalBars; i++ {
		b := ksNaN[i]
		if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		v := stepOne(cloned)
		gotClone.k1 = append(gotClone.k1, v[0])
		gotClone.ktLvl = append(gotClone.ktLvl, v[1])
		gotClone.ktVel = append(gotClone.ktVel, v[2])
		gotClone.lagF = append(gotClone.lagF, v[3])
		gotClone.lagRSI = append(gotClone.lagRSI, v[4])
		gotClone.bw2 = append(gotClone.bw2, v[5])
		gotClone.gf3 = append(gotClone.gf3, v[6])
		gotClone.zscore = append(gotClone.zscore, v[7])
		gotClone.skew = append(gotClone.skew, v[8])
		gotClone.kurt = append(gotClone.kurt, v[9])
		gotClone.q50 = append(gotClone.q50, v[10])
		gotClone.beta = append(gotClone.beta, v[11])
		gotClone.alpha = append(gotClone.alpha, v[12])
		gotClone.r2 = append(gotClone.r2, v[13])
		gotClone.hurst = append(gotClone.hurst, v[14])
		gotClone.fdi = append(gotClone.fdi, v[15])
		gotClone.ent = append(gotClone.ent, v[16])
		gotClone.pkVol = append(gotClone.pkVol, v[17])
		gotClone.gkVol = append(gotClone.gkVol, v[18])
		gotClone.yzVol = append(gotClone.yzVol, v[19])
		gotClone.knn = append(gotClone.knn, v[20])
		gotClone.kmCls = append(gotClone.kmCls, v[21])
		gotClone.kmL = append(gotClone.kmL, v[22])
		gotClone.kmM = append(gotClone.kmM, v[23])
		gotClone.kmH = append(gotClone.kmH, v[24])
	}
	assertTA04Parity(t, "CloneIsolation", gotClone, sliceTA04From(wantNaN, split+1), 1e-11, 2100)

	// 3. Cache-key collision & invalid parameter checks.
	assertDistinct := func(name string, a, b *Series) {
		t.Helper()
		if a == b {
			t.Fatalf("%s reused cached Series for distinct inputs/parameters", name)
		}
	}
	assertDistinct("Kalman1D q", Kalman1D(cloned.Close, 0.011, 0.5), Kalman1D(cloned.Close, 0.019, 0.5))
	assertDistinct("Kalman1D r", Kalman1D(cloned.Close, 0.01, 0.51), Kalman1D(cloned.Close, 0.01, 0.59))
	kl1, kv1 := KalmanTrend(cloned.Close, 0.011, 0.5)
	kl2, kv2 := KalmanTrend(cloned.Close, 0.019, 0.5)
	assertDistinct("KalmanTrend lvl", kl1, kl2)
	assertDistinct("KalmanTrend vel", kv1, kv2)
	assertDistinct("LaguerreFilter", LaguerreFilter(cloned.Close, 0.51), LaguerreFilter(cloned.Close, 0.59))
	assertDistinct("LaguerreRSI", LaguerreRSI(cloned.Close, 0.51), LaguerreRSI(cloned.Close, 0.59))
	assertDistinct("GaussianFilter poles", GaussianFilter(cloned.Close, 20, 2), GaussianFilter(cloned.Close, 20, 4))
	assertDistinct("RollingQuantile q", RollingQuantile(cloned.Close, 20, 0.25), RollingQuantile(cloned.Close, 20, 0.75))
	b1, a1 := RollingBeta(cloned.Close, cloned.Open, 20)
	b2, a2 := RollingBeta(cloned.Close, cloned.High, 20)
	assertDistinct("RollingBeta beta", b1, b2)
	assertDistinct("RollingBeta alpha", a1, a2)
	assertDistinct("ShannonEntropy bins", ShannonEntropy(cloned.Close, 20, 6), ShannonEntropy(cloned.Close, 20, 10))
	assertDistinct("ParkinsonVol low", ParkinsonVol(cloned.High, cloned.Low, 14), ParkinsonVol(cloned.High, cloned.Open, 14))
	assertDistinct("GarmanKlassVol open", GarmanKlassVol(cloned.Open, cloned.High, cloned.Low, cloned.Close, 14), GarmanKlassVol(cloned.Low, cloned.High, cloned.Low, cloned.Close, 14))
	assertDistinct("YangZhangVol open", YangZhangVol(cloned.Open, cloned.High, cloned.Low, cloned.Close, 14), YangZhangVol(cloned.Low, cloned.High, cloned.Low, cloned.Close, 14))
	// Critical check: e.Open has Series.ID == 0; passing e.Open vs nil for f3 must NOT collide!
	assertDistinct("LorentzianKNN Open(ID=0) vs nil",
		LorentzianKNN(cloned.Close, cloned.High, cloned.Low, cloned.Open, nil, 50, 5, 4, 1),
		LorentzianKNN(cloned.Close, cloned.High, cloned.Low, nil, nil, 50, 5, 4, 1))
	assertDistinct("LorentzianKNN stride",
		LorentzianKNN(cloned.Close, cloned.High, cloned.Low, nil, nil, 50, 5, 4, 1),
		LorentzianKNN(cloned.Close, cloned.High, cloned.Low, nil, nil, 50, 5, 4, 4))
	km1, _, _, _ := RollingKMeans3(cloned.Close, 20, 5)
	km2, _, _, _ := RollingKMeans3(cloned.Close, 20, 12)
	assertDistinct("RollingKMeans3 maxIter", km1, km2)

	// Invalid parameter guards must return NaN cleanly without panic.
	if !math.IsNaN(Kalman1D(cloned.Close, 0, 1).Get(0)) ||
		!math.IsNaN(LaguerreFilter(cloned.Close, 1.0).Get(0)) ||
		!math.IsNaN(LaguerreRSI(cloned.Close, -0.1).Get(0)) ||
		!math.IsNaN(Butterworth2(cloned.Close, 0).Get(0)) ||
		!math.IsNaN(GaussianFilter(cloned.Close, 10, 5).Get(0)) ||
		!math.IsNaN(ZScore(cloned.Close, 0).Get(0)) ||
		!math.IsNaN(Skew(cloned.Close, 2).Get(0)) ||
		!math.IsNaN(Kurt(cloned.Close, 3).Get(0)) ||
		!math.IsNaN(RollingQuantile(cloned.Close, 10, 1.5).Get(0)) ||
		!math.IsNaN(RSquare(cloned.Close, 1).Get(0)) ||
		!math.IsNaN(Hurst(cloned.Close, 7).Get(0)) ||
		!math.IsNaN(FDI(cloned.Close, 1).Get(0)) ||
		!math.IsNaN(ShannonEntropy(cloned.Close, 10, 1).Get(0)) ||
		!math.IsNaN(ParkinsonVol(cloned.High, cloned.Low, 0).Get(0)) ||
		!math.IsNaN(GarmanKlassVol(cloned.Open, cloned.High, cloned.Low, cloned.Close, 0).Get(0)) ||
		!math.IsNaN(YangZhangVol(cloned.Open, cloned.High, cloned.Low, cloned.Close, 1).Get(0)) ||
		!math.IsNaN(LorentzianKNN(cloned.Close, cloned.High, nil, nil, nil, 50, 5, 4, 1).Get(0)) {
		t.Fatal("expected NaN on invalid TA-04 parameters")
	}
	badCls, _, _, _ := RollingKMeans3(cloned.Close, 2, 10)
	if !math.IsNaN(badCls.Get(0)) {
		t.Fatal("expected NaN on RollingKMeans3(period=2)")
	}
}

var ta04BenchSink float64

func BenchmarkTA04IncrementalSteadyState(b *testing.B) {
	cases := []struct {
		name string
		run  func(*BarEnv) float64
	}{
		{"Kalman1D", func(e *BarEnv) float64 { return Kalman1D(e.Close, 0.05, 0.5).Get(0) }},
		{"KalmanTrend", func(e *BarEnv) float64 { l, _ := KalmanTrend(e.Close, 0.02, 0.5); return l.Get(0) }},
		{"LaguerreRSI", func(e *BarEnv) float64 { return LaguerreRSI(e.Close, 0.6).Get(0) }},
		{"Butterworth2", func(e *BarEnv) float64 { return Butterworth2(e.Close, 16).Get(0) }},
		{"GaussianFilter4", func(e *BarEnv) float64 { return GaussianFilter(e.Close, 20, 4).Get(0) }},
		{"ZScore", func(e *BarEnv) float64 { return ZScore(e.Close, 20).Get(0) }},
		{"Skew", func(e *BarEnv) float64 { return Skew(e.Close, 20).Get(0) }},
		{"Kurt", func(e *BarEnv) float64 { return Kurt(e.Close, 20).Get(0) }},
		{"RollingQuantile", func(e *BarEnv) float64 { return RollingQuantile(e.Close, 20, 0.5).Get(0) }},
		{"RollingBeta", func(e *BarEnv) float64 { bt, _ := RollingBeta(e.Close, e.Open, 20); return bt.Get(0) }},
		{"RSquare", func(e *BarEnv) float64 { return RSquare(e.Close, 20).Get(0) }},
		{"Hurst", func(e *BarEnv) float64 { return Hurst(e.Close, 32).Get(0) }},
		{"FDI", func(e *BarEnv) float64 { return FDI(e.Close, 20).Get(0) }},
		{"ShannonEntropy", func(e *BarEnv) float64 { return ShannonEntropy(e.Close, 20, 8).Get(0) }},
		{"YangZhangVol", func(e *BarEnv) float64 { return YangZhangVol(e.Open, e.High, e.Low, e.Close, 14).Get(0) }},
		{"LorentzianKNN", func(e *BarEnv) float64 {
			return LorentzianKNN(e.Close, RSI(e.Close, 14), ZScore(e.Close, 14), nil, nil, 200, 8, 4, 4).Get(0)
		}},
		{"RollingKMeans3", func(e *BarEnv) float64 {
			c, _, _, _ := RollingKMeans3(ATR(e.High, e.Low, e.Close, 14), 30, 10)
			return c.Get(0)
		}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			e, err := NewBarEnv("bench", "spot", "BTC/USDT", "1m")
			if err != nil {
				b.Fatal(err)
			}
			e.MaxCache = 1500
			const warm = 2000
			for i := 0; i < warm; i++ {
				p := 100.0 + float64(i%97)*0.5
				_ = e.OnBar(int64(i+1)*60_000, p-0.8, p+2, p-2, p, 10+float64(i%11), 1000, 5, 1)
				ta04BenchSink = tc.run(e)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				idx := warm + i
				p := 100.0 + float64(idx%97)*0.5
				_ = e.OnBar(int64(idx+1)*60_000, p-0.8, p+2, p-2, p, 10+float64(idx%11), 1000, 5, 1)
				ta04BenchSink = tc.run(e)
			}
		})
	}
}
