package banta

import (
	"math"
	"slices"
)

func isFiniteVal(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func serIDKey(s *Series) uint64 {
	if s == nil {
		return ^uint64(0)
	}
	return ikey(s.ID)
}

func pushBounded(buf []float64, capLen int, v float64) []float64 {
	if len(buf) < capLen {
		return append(buf, v)
	}
	copy(buf, buf[1:])
	buf[capLen-1] = v
	return buf
}

// --- State types for TA-04 stateful indicators ---

type kalman1DState struct {
	x    float64
	p    float64
	init bool
}

type kalmanTrendState struct {
	x0   float64
	x1   float64
	p00  float64
	p01  float64
	p11  float64
	init bool
}

type laguerreState struct {
	l0         float64
	l1         float64
	l2         float64
	l3         float64
	validCount int
}

type butterworth2State struct {
	x1         float64
	x2         float64
	y1         float64
	y2         float64
	validCount int
}

type gaussianFilterState struct {
	s    [4]float64
	init bool
}

type winSliceState struct {
	win []float64
}

type winScratchState struct {
	win     []float64
	scratch []float64
}

type rollingBetaState struct {
	ys []float64
	xs []float64
}

type hurstWinState struct {
	win      []float64
	expected float64
}

type entropyWinState struct {
	win    []float64
	counts []int
}

type yangZhangState struct {
	os        []float64
	cs        []float64
	rss       []float64
	prevClose float64
	hasPrev   bool
}

type lorentzianKNNState struct {
	closes  []float64
	feats   [4][]float64
	topDist []float64
	topLbl  []float64
}

// ============================================================================
// 1. Signal Processing & Recursive Filters (O(1) Incremental State Machines)
// ============================================================================

// Kalman1D computes a 1D random-walk state-space Kalman filter estimate.
// Both processNoise (Q) and measNoise (R) must be strictly positive.
// Isolated NaNs emit NaN while preserving the prior state and covariance.
func Kalman1D(src *Series, processNoise, measNoise float64) *Series {
	res := src.To("_kalman1d", pkey(fkey(processNoise), fkey(measNoise)))
	if res.Cached() {
		return res
	}
	if !isFiniteVal(processNoise) || !isFiniteVal(measNoise) || processNoise <= 0 || measNoise <= 0 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*kalman1DState)
	if sta == nil {
		sta = &kalman1DState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*kalman1DState)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	if !sta.init {
		sta.x = v
		sta.p = measNoise
		sta.init = true
		res.Append(v)
		return res
	}
	pPred := sta.p + processNoise
	gain := pPred / (pPred + measNoise)
	sta.x = sta.x + gain*(v-sta.x)
	sta.p = (1.0 - gain) * pPred
	res.Append(sta.x)
	return res
}

// KalmanTrend computes a 2-state local-linear-trend (constant velocity) Kalman
// filter returning (level, velocity). Both processNoise and measNoise must be > 0.
func KalmanTrend(src *Series, processNoise, measNoise float64) (*Series, *Series) {
	k := pkey(fkey(processNoise), fkey(measNoise))
	lvlOut := src.To("_kalmantrend_lvl", k)
	velOut := src.To("_kalmantrend_vel", k)
	if lvlOut.Cached() {
		return lvlOut, velOut
	}
	if !isFiniteVal(processNoise) || !isFiniteVal(measNoise) || processNoise <= 0 || measNoise <= 0 {
		lvlOut.Append(math.NaN())
		velOut.Append(math.NaN())
		return lvlOut, velOut
	}
	sta, _ := lvlOut.More.(*kalmanTrendState)
	if sta == nil {
		sta = &kalmanTrendState{}
		lvlOut.More = sta
		lvlOut.DupMore = func(more interface{}) interface{} {
			cp := *more.(*kalmanTrendState)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		lvlOut.Append(math.NaN())
		velOut.Append(math.NaN())
		return lvlOut, velOut
	}
	if !sta.init {
		sta.x0 = v
		sta.x1 = 0.0
		sta.p00 = measNoise
		sta.p01 = 0.0
		sta.p11 = measNoise
		sta.init = true
		lvlOut.Append(v)
		velOut.Append(0.0)
		return lvlOut, velOut
	}
	x0Pred := sta.x0 + sta.x1
	x1Pred := sta.x1
	p00Pred := sta.p00 + 2.0*sta.p01 + sta.p11 + processNoise
	p01Pred := sta.p01 + sta.p11
	p11Pred := sta.p11 + processNoise

	innov := v - x0Pred
	s := p00Pred + measNoise
	k0 := p00Pred / s
	k1 := p01Pred / s

	sta.x0 = x0Pred + k0*innov
	sta.x1 = x1Pred + k1*innov

	// Joseph-stabilized covariance update preserves symmetry and positive definiteness.
	omk0 := 1.0 - k0
	sta.p00 = omk0*omk0*p00Pred + k0*k0*measNoise
	sta.p01 = omk0*(p01Pred-k1*p00Pred) + k0*k1*measNoise
	sta.p11 = k1*k1*p00Pred - 2.0*k1*p01Pred + p11Pred + k1*k1*measNoise

	lvlOut.Append(sta.x0)
	velOut.Append(sta.x1)
	return lvlOut, velOut
}

// LaguerreFilter computes John Ehlers' 4-element Laguerre Filter:
// (L0 + 2*L1 + 2*L2 + L3) / 6 with damping factor gamma in [0, 1).
func LaguerreFilter(src *Series, gamma float64) *Series {
	res := src.To("_laguerre_filt", pkey(fkey(gamma)))
	if res.Cached() {
		return res
	}
	if !isFiniteVal(gamma) || gamma < 0 || gamma >= 1 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*laguerreState)
	if sta == nil {
		sta = &laguerreState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*laguerreState)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.validCount++
	if sta.validCount == 1 {
		sta.l0, sta.l1, sta.l2, sta.l3 = v, v, v, v
		res.Append(v)
		return res
	}
	prev0, prev1, prev2, prev3 := sta.l0, sta.l1, sta.l2, sta.l3
	sta.l0 = (1.0-gamma)*v + gamma*prev0
	sta.l1 = -gamma*sta.l0 + prev0 + gamma*prev1
	sta.l2 = -gamma*sta.l1 + prev1 + gamma*prev2
	sta.l3 = -gamma*sta.l2 + prev2 + gamma*prev3
	res.Append((sta.l0 + 2.0*sta.l1 + 2.0*sta.l2 + sta.l3) / 6.0)
	return res
}

// LaguerreRSI computes John Ehlers' Laguerre RSI scaled to [0, 100] with
// damping factor gamma in [0, 1). Emits NaN on the first valid bar and 50 when flat.
func LaguerreRSI(src *Series, gamma float64) *Series {
	res := src.To("_laguerre_rsi", pkey(fkey(gamma)))
	if res.Cached() {
		return res
	}
	if !isFiniteVal(gamma) || gamma < 0 || gamma >= 1 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*laguerreState)
	if sta == nil {
		sta = &laguerreState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*laguerreState)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.validCount++
	if sta.validCount == 1 {
		sta.l0, sta.l1, sta.l2, sta.l3 = v, v, v, v
		res.Append(math.NaN())
		return res
	}
	prev0, prev1, prev2, prev3 := sta.l0, sta.l1, sta.l2, sta.l3
	sta.l0 = (1.0-gamma)*v + gamma*prev0
	sta.l1 = -gamma*sta.l0 + prev0 + gamma*prev1
	sta.l2 = -gamma*sta.l1 + prev1 + gamma*prev2
	sta.l3 = -gamma*sta.l2 + prev2 + gamma*prev3

	var cu, cd float64
	if sta.l0 >= sta.l1 {
		cu += sta.l0 - sta.l1
	} else {
		cd += sta.l1 - sta.l0
	}
	if sta.l1 >= sta.l2 {
		cu += sta.l1 - sta.l2
	} else {
		cd += sta.l2 - sta.l1
	}
	if sta.l2 >= sta.l3 {
		cu += sta.l2 - sta.l3
	} else {
		cd += sta.l3 - sta.l2
	}
	denom := cu + cd
	if denom == 0 {
		res.Append(50.0)
	} else {
		lrsi := 100.0 * (cu / denom)
		if lrsi < 0 {
			lrsi = 0.0
		} else if lrsi > 100 {
			lrsi = 100.0
		}
		res.Append(lrsi)
	}
	return res
}

// Butterworth2 computes John Ehlers' 2-Pole Butterworth lowpass filter.
func Butterworth2(src *Series, period int) *Series {
	res := src.To("_butterworth2", period)
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*butterworth2State)
	if sta == nil {
		sta = &butterworth2State{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*butterworth2State)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.validCount++
	if sta.validCount == 1 {
		sta.x1 = v
		sta.y1 = v
		res.Append(v)
		return res
	}
	if sta.validCount == 2 {
		sta.x2 = sta.x1
		sta.x1 = v
		sta.y2 = sta.y1
		sta.y1 = v
		res.Append(v)
		return res
	}
	ang := 1.4142135623730951 * math.Pi / float64(period)
	a := math.Exp(-ang)
	b := 2.0 * a * math.Cos(ang)
	c2 := b
	c3 := -a * a
	c1 := (1.0 - b + a*a) * 0.25
	out := c1*(v+2.0*sta.x1+sta.x2) + c2*sta.y1 + c3*sta.y2
	sta.x2 = sta.x1
	sta.x1 = v
	sta.y2 = sta.y1
	sta.y1 = out
	res.Append(out)
	return res
}

// GaussianFilter computes John Ehlers' N-Pole Gaussian Filter for poles in [1, 4].
// Implemented as a numerically stable N-stage cascade with exact -3 dB cutoff at period.
func GaussianFilter(src *Series, period, poles int) *Series {
	res := src.To("_gauss_filt", pkey(ikey(period), ikey(poles)))
	if res.Cached() {
		return res
	}
	if period < 1 || poles < 1 || poles > 4 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*gaussianFilterState)
	if sta == nil {
		sta = &gaussianFilterState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*gaussianFilterState)
			return &cp
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	if !sta.init {
		sta.s = [4]float64{v, v, v, v}
		sta.init = true
		res.Append(v)
		return res
	}
	alpha := gaussianAlpha(period, poles)
	om := 1.0 - alpha
	cur := v
	for p := 0; p < poles; p++ {
		cur = alpha*cur + om*sta.s[p]
		sta.s[p] = cur
	}
	res.Append(cur)
	return res
}

func gaussianAlpha(period, poles int) float64 {
	if period <= 1 {
		return 1.0
	}
	denom := math.Pow(2.0, 1.0/float64(poles)) - 1.0
	beta := (1.0 - math.Cos(2.0*math.Pi/float64(period))) / denom
	alpha := -beta + math.Sqrt(beta*beta+2.0*beta)
	if alpha < 0 {
		return 0
	}
	if alpha > 1 {
		return 1
	}
	return alpha
}

// ============================================================================
// 2. Rolling Statistical Moments, Regression Diagnostics & Market Structure
// ============================================================================

func getOrInitWinSlice(res *Series, capHint int) *winSliceState {
	sta, _ := res.More.(*winSliceState)
	if sta == nil {
		sta = &winSliceState{win: make([]float64, 0, capHint)}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*winSliceState)
			return &winSliceState{win: append([]float64(nil), m.win...)}
		}
	}
	return sta
}

func getOrInitWinScratch(res *Series, period int) *winScratchState {
	sta, _ := res.More.(*winScratchState)
	if sta == nil {
		sta = &winScratchState{
			win:     make([]float64, 0, period),
			scratch: make([]float64, period),
		}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*winScratchState)
			return &winScratchState{
				win:     append([]float64(nil), m.win...),
				scratch: make([]float64, len(m.scratch)),
			}
		}
	}
	return sta
}

// ZScore computes the rolling standard score (x - mean) / std over period valid bars
// using population standard deviation (ddof=0). Returns 0 when std == 0.
func ZScore(src *Series, period int) *Series {
	res := src.To("_zscore", period)
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcZScoreWin(sta.win))
	return res
}

func calcZScoreWin(win []float64) float64 {
	n := len(win)
	if n <= 1 {
		return 0.0
	}
	minV, maxV := win[0], win[0]
	var sum float64
	for _, x := range win {
		sum += x
		if x < minV {
			minV = x
		}
		if x > maxV {
			maxV = x
		}
	}
	if maxV <= minV {
		return 0.0
	}
	mean := sum / float64(n)
	var m2 float64
	for _, x := range win {
		d := x - mean
		m2 += d * d
	}
	scale := math.Max(1.0, math.Abs(mean))
	if m2 <= 1e-28*scale*scale {
		return 0.0
	}
	std := math.Sqrt(m2 / float64(n))
	if std == 0 {
		return 0.0
	}
	return (win[n-1] - mean) / std
}

// Skew computes the adjusted Fisher-Pearson sample skewness over period >= 3 valid bars.
// Returns 0 when all values in the window are identical.
func Skew(src *Series, period int) *Series {
	res := src.To("_skew", period)
	if res.Cached() {
		return res
	}
	if period < 3 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcSampleSkew(sta.win))
	return res
}

func calcSampleSkew(win []float64) float64 {
	n := len(win)
	minV, maxV := win[0], win[0]
	var sum float64
	for _, x := range win {
		sum += x
		if x < minV {
			minV = x
		}
		if x > maxV {
			maxV = x
		}
	}
	if maxV <= minV {
		return 0.0
	}
	nf := float64(n)
	mean := sum / nf
	var m2, m3 float64
	for _, x := range win {
		d := x - mean
		d2 := d * d
		m2 += d2
		m3 += d2 * d
	}
	scale := math.Max(1.0, math.Abs(mean))
	if m2 <= 1e-26*scale*scale {
		return 0.0
	}
	return (nf * math.Sqrt(nf-1.0) / (nf - 2.0)) * (m3 / (m2 * math.Sqrt(m2)))
}

// Kurt computes Fisher's unbiased sample excess kurtosis over period >= 4 valid bars.
// Returns 0 when all values in the window are identical.
func Kurt(src *Series, period int) *Series {
	res := src.To("_kurt", period)
	if res.Cached() {
		return res
	}
	if period < 4 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcSampleKurt(sta.win))
	return res
}

func calcSampleKurt(win []float64) float64 {
	n := len(win)
	minV, maxV := win[0], win[0]
	var sum float64
	for _, x := range win {
		sum += x
		if x < minV {
			minV = x
		}
		if x > maxV {
			maxV = x
		}
	}
	if maxV <= minV {
		return 0.0
	}
	nf := float64(n)
	mean := sum / nf
	var m2, m4 float64
	for _, x := range win {
		d := x - mean
		d2 := d * d
		m2 += d2
		m4 += d2 * d2
	}
	scale := math.Max(1.0, math.Abs(mean))
	if m2 <= 1e-26*scale*scale {
		return 0.0
	}
	denom := (nf - 2.0) * (nf - 3.0)
	term1 := (nf * (nf + 1.0) * (nf - 1.0) / denom) * (m4 / (m2 * m2))
	term2 := 3.0 * (nf - 1.0) * (nf - 1.0) / denom
	return term1 - term2
}

// RollingQuantile computes the linear-interpolated rolling quantile for q in [0, 1]
// over period valid bars (q=0.5 yields the rolling median).
func RollingQuantile(src *Series, period int, q float64) *Series {
	res := src.To("_rquantile", pkey(ikey(period), fkey(q)))
	if res.Cached() {
		return res
	}
	if period < 1 || !isFiniteVal(q) || q < 0 || q > 1 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinScratch(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	copy(sta.scratch, sta.win)
	slices.Sort(sta.scratch)
	res.Append(quantileSortedSlice(sta.scratch, q))
	return res
}

func quantileSortedSlice(sorted []float64, q float64) float64 {
	n := len(sorted)
	if n == 1 {
		return sorted[0]
	}
	pos := q * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo < 0 {
		lo = 0
	}
	if hi >= n {
		hi = n - 1
	}
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}

// RollingBeta computes rolling OLS regression y = alpha + beta * x over period >= 2
// valid paired observations, returning (beta, alpha). Emits (NaN, NaN) if var(x) == 0.
func RollingBeta(y, x *Series, period int) (*Series, *Series) {
	k := pkey(ikey(x.ID), ikey(period))
	betaOut := y.To("_rbeta_b", k)
	alphaOut := y.To("_rbeta_a", k)
	if betaOut.Cached() {
		return betaOut, alphaOut
	}
	if period < 2 {
		betaOut.Append(math.NaN())
		alphaOut.Append(math.NaN())
		return betaOut, alphaOut
	}
	sta, _ := betaOut.More.(*rollingBetaState)
	if sta == nil {
		sta = &rollingBetaState{
			ys: make([]float64, 0, period),
			xs: make([]float64, 0, period),
		}
		betaOut.More = sta
		betaOut.DupMore = func(more interface{}) interface{} {
			m := more.(*rollingBetaState)
			return &rollingBetaState{
				ys: append([]float64(nil), m.ys...),
				xs: append([]float64(nil), m.xs...),
			}
		}
	}
	yv, xv := y.Get(0), x.Get(0)
	if !isFiniteVal(yv) || !isFiniteVal(xv) {
		betaOut.Append(math.NaN())
		alphaOut.Append(math.NaN())
		return betaOut, alphaOut
	}
	sta.ys = pushBounded(sta.ys, period, yv)
	sta.xs = pushBounded(sta.xs, period, xv)
	if len(sta.ys) < period {
		betaOut.Append(math.NaN())
		alphaOut.Append(math.NaN())
		return betaOut, alphaOut
	}
	beta, alpha := calcOLSWin(sta.ys, sta.xs)
	betaOut.Append(beta)
	alphaOut.Append(alpha)
	return betaOut, alphaOut
}

func calcOLSWin(ys, xs []float64) (beta, alpha float64) {
	n := len(xs)
	minX, maxX := xs[0], xs[0]
	var sumX, sumY float64
	for i := 0; i < n; i++ {
		xv := xs[i]
		sumX += xv
		sumY += ys[i]
		if xv < minX {
			minX = xv
		}
		if xv > maxX {
			maxX = xv
		}
	}
	if maxX <= minX {
		return math.NaN(), math.NaN()
	}
	nf := float64(n)
	meanX := sumX / nf
	meanY := sumY / nf
	var sxx, sxy float64
	for i := 0; i < n; i++ {
		dx := xs[i] - meanX
		dy := ys[i] - meanY
		sxx += dx * dx
		sxy += dx * dy
	}
	scaleX := math.Max(1.0, math.Abs(meanX))
	if sxx <= 1e-28*scaleX*scaleX {
		return math.NaN(), math.NaN()
	}
	beta = sxy / sxx
	alpha = meanY - beta*meanX
	return beta, alpha
}

// RSquare computes the rolling coefficient of determination R^2 in [0, 1] of src
// regressed against linear time index 0..period-1 (period >= 2). Returns 0 when flat.
func RSquare(src *Series, period int) *Series {
	res := src.To("_rsquare", period)
	if res.Cached() {
		return res
	}
	if period < 2 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcRSquareWin(sta.win))
	return res
}

func calcRSquareWin(win []float64) float64 {
	n := len(win)
	minY, maxY := win[0], win[0]
	var sumY float64
	for _, y := range win {
		sumY += y
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}
	if maxY <= minY {
		return 0.0
	}
	nf := float64(n)
	meanX := 0.5 * (nf - 1.0)
	meanY := sumY / nf
	sxx := nf * (nf*nf - 1.0) / 12.0
	var syy, sxy float64
	for i, y := range win {
		dy := y - meanY
		syy += dy * dy
		sxy += (float64(i) - meanX) * dy
	}
	scaleY := math.Max(1.0, math.Abs(meanY))
	if syy <= 1e-28*scaleY*scaleY || sxx <= 0 {
		return 0.0
	}
	r2 := (sxy * sxy) / (sxx * syy)
	if r2 < 0 {
		return 0.0
	}
	if r2 > 1 {
		return 1.0
	}
	return r2
}

// Hurst computes the rolling Rescaled Range (R/S) Hurst exponent in [0, 1] over
// log-differences (or raw differences if non-positive values occur) for period >= 8,
// centered at 0.5 via Spitzer's exact finite-sample random-walk expectation (>0.5 trend, <0.5 mean-reverting).
func Hurst(src *Series, period int) *Series {
	res := src.To("_hurst", period)
	if res.Cached() {
		return res
	}
	if period < 8 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*hurstWinState)
	if sta == nil {
		sta = &hurstWinState{
			win:      make([]float64, 0, period),
			expected: spitzerExpectedRS(period - 1),
		}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*hurstWinState)
			return &hurstWinState{
				win:      append([]float64(nil), m.win...),
				expected: m.expected,
			}
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcHurstWin(sta.win, sta.expected))
	return res
}

func spitzerExpectedRS(steps int) float64 {
	var sumInvSqrt float64
	for j := 1; j <= steps; j++ {
		sumInvSqrt += 1.0 / math.Sqrt(float64(j))
	}
	return math.Sqrt(2.0/math.Pi) * sumInvSqrt
}

func calcHurstWin(win []float64, expectedRS float64) float64 {
	n := len(win)
	m := n - 1
	allPos := true
	for _, x := range win {
		if x <= 0 {
			allPos = false
			break
		}
	}
	prev := win[0]
	if allPos {
		prev = math.Log(prev)
	}
	minY, maxY := prev, prev
	var sumSq float64
	for i := 1; i < n; i++ {
		cur := win[i]
		if allPos {
			cur = math.Log(cur)
		}
		if cur < minY {
			minY = cur
		}
		if cur > maxY {
			maxY = cur
		}
		d := cur - prev
		sumSq += d * d
		prev = cur
	}
	rng := maxY - minY
	if rng <= 0 || sumSq <= 0 {
		return 0.5
	}
	s := math.Sqrt(sumSq / float64(m))
	if s <= 0 {
		return 0.5
	}
	rs := rng / s
	h := 0.5 + math.Log(rs/expectedRS)/math.Log(float64(m))
	if h < 0 {
		return 0.0
	}
	if h > 1 {
		return 1.0
	}
	return h
}

// FDI computes Carlos Sevcik's Fractal Dimension Index in [1, 2] over period >= 2 valid bars
// (~1.0 straight trend, ~1.5 random walk, ~2.0 space-filling oscillation).
func FDI(src *Series, period int) *Series {
	res := src.To("_fdi", period)
	if res.Cached() {
		return res
	}
	if period < 2 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcFDIWin(sta.win))
	return res
}

func calcFDIWin(win []float64) float64 {
	n := len(win)
	minV, maxV := win[0], win[0]
	for _, x := range win[1:] {
		if x < minV {
			minV = x
		}
		if x > maxV {
			maxV = x
		}
	}
	rng := maxV - minV
	if rng <= 0 {
		return 1.0
	}
	invM := 1.0 / float64(n-1)
	var length float64
	for i := 1; i < n; i++ {
		dy := (win[i] - win[i-1]) / rng
		length += math.Hypot(dy, invM)
	}
	fdi := 1.0 + (math.Log(length)+math.Ln2)/math.Log(2.0*float64(n-1))
	if fdi < 1.0 {
		return 1.0
	}
	if fdi > 2.0 {
		return 2.0
	}
	return fdi
}

// ShannonEntropy computes normalized equal-width binned Shannon entropy in [0, 1]
// over period >= 2 valid bars partitioned into numBins >= 2 bins.
func ShannonEntropy(src *Series, period, numBins int) *Series {
	res := src.To("_shannon_ent", pkey(ikey(period), ikey(numBins)))
	if res.Cached() {
		return res
	}
	if period < 2 || numBins < 2 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*entropyWinState)
	if sta == nil {
		sta = &entropyWinState{
			win:    make([]float64, 0, period),
			counts: make([]int, numBins),
		}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*entropyWinState)
			return &entropyWinState{
				win:    append([]float64(nil), m.win...),
				counts: make([]int, len(m.counts)),
			}
		}
	}
	v := src.Get(0)
	if !isFiniteVal(v) {
		res.Append(math.NaN())
		return res
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcShannonEntropyWin(sta.win, sta.counts))
	return res
}

func calcShannonEntropyWin(win []float64, counts []int) float64 {
	numBins := len(counts)
	minV, maxV := win[0], win[0]
	for _, x := range win[1:] {
		if x < minV {
			minV = x
		}
		if x > maxV {
			maxV = x
		}
	}
	rng := maxV - minV
	if rng <= 0 {
		return 0.0
	}
	clear(counts)
	binWidth := rng / float64(numBins)
	for _, x := range win {
		idx := int((x - minV) / binWidth)
		if idx < 0 {
			idx = 0
		} else if idx >= numBins {
			idx = numBins - 1
		}
		counts[idx]++
	}
	invN := 1.0 / float64(len(win))
	var ent float64
	for _, c := range counts {
		if c > 0 {
			p := float64(c) * invN
			ent -= p * math.Log(p)
		}
	}
	norm := ent / math.Log(float64(numBins))
	if norm < 0 {
		return 0.0
	}
	if norm > 1 {
		return 1.0
	}
	return norm
}

// ============================================================================
// 3. OHLC Range Volatility Estimators (Single-Bar Non-Annualized Volatility)
// ============================================================================

// ParkinsonVol computes Parkinson's (1980) high-low range volatility estimator:
// sqrt(1 / (4 * period * ln(2)) * sum(ln(H/L)^2)).
func ParkinsonVol(high, low *Series, period int) *Series {
	res := high.To("_parkinson_vol", pkey(ikey(low.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	h, l := high.Get(0), low.Get(0)
	if !isFiniteVal(h) || !isFiniteVal(l) || h <= 0 || l <= 0 || h < l {
		res.Append(math.NaN())
		return res
	}
	hl := math.Log(h / l)
	sta.win = pushBounded(sta.win, period, hl*hl)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	var sum float64
	for _, term := range sta.win {
		sum += term
	}
	variance := sum / (4.0 * float64(period) * math.Ln2)
	if variance <= 0 {
		res.Append(0.0)
	} else {
		res.Append(math.Sqrt(variance))
	}
	return res
}

// GarmanKlassVol computes Garman-Klass (1980) OHLC range volatility estimator:
// sqrt(max(0, (1/period) * sum(0.5*ln(H/L)^2 - (2*ln(2)-1)*ln(C/O)^2))).
func GarmanKlassVol(open, high, low, close *Series, period int) *Series {
	res := close.To("_gk_vol", pkey(ikey(open.ID), ikey(high.ID), ikey(low.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	sta := getOrInitWinSlice(res, period)
	o, h, l, c := open.Get(0), high.Get(0), low.Get(0), close.Get(0)
	if !isFiniteVal(o) || !isFiniteVal(h) || !isFiniteVal(l) || !isFiniteVal(c) || o <= 0 || h <= 0 || l <= 0 || c <= 0 || h < l {
		res.Append(math.NaN())
		return res
	}
	hl := math.Log(h / l)
	co := math.Log(c / o)
	term := 0.5*hl*hl - (2.0*math.Ln2-1.0)*co*co
	sta.win = pushBounded(sta.win, period, term)
	if len(sta.win) < period {
		res.Append(math.NaN())
		return res
	}
	var sum float64
	for _, x := range sta.win {
		sum += x
	}
	variance := sum / float64(period)
	if variance <= 0 {
		res.Append(0.0)
	} else {
		res.Append(math.Sqrt(variance))
	}
	return res
}

// YangZhangVol computes Yang-Zhang (2000) drift-independent OHLC volatility estimator
// for period >= 2, combining overnight gap variance, open-to-close variance, and
// Rogers-Satchell variance with k = 0.34 / (1.34 + (N+1)/(N-1)). Clamps non-positive variance to 0.
func YangZhangVol(open, high, low, close *Series, period int) *Series {
	res := close.To("_yz_vol", pkey(ikey(open.ID), ikey(high.ID), ikey(low.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if period < 2 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*yangZhangState)
	if sta == nil {
		sta = &yangZhangState{
			os:  make([]float64, 0, period),
			cs:  make([]float64, 0, period),
			rss: make([]float64, 0, period),
		}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*yangZhangState)
			return &yangZhangState{
				os:        append([]float64(nil), m.os...),
				cs:        append([]float64(nil), m.cs...),
				rss:       append([]float64(nil), m.rss...),
				prevClose: m.prevClose,
				hasPrev:   m.hasPrev,
			}
		}
	}
	o, h, l, c := open.Get(0), high.Get(0), low.Get(0), close.Get(0)
	if !isFiniteVal(o) || !isFiniteVal(h) || !isFiniteVal(l) || !isFiniteVal(c) || o <= 0 || h <= 0 || l <= 0 || c <= 0 || h < l {
		res.Append(math.NaN())
		return res
	}
	if !sta.hasPrev {
		sta.prevClose = c
		sta.hasPrev = true
		res.Append(math.NaN())
		return res
	}
	oRet := math.Log(o / sta.prevClose)
	cRet := math.Log(c / o)
	rsTerm := math.Log(h/c)*math.Log(h/o) + math.Log(l/c)*math.Log(l/o)
	sta.prevClose = c

	sta.os = pushBounded(sta.os, period, oRet)
	sta.cs = pushBounded(sta.cs, period, cRet)
	sta.rss = pushBounded(sta.rss, period, rsTerm)
	if len(sta.os) < period {
		res.Append(math.NaN())
		return res
	}
	res.Append(calcYangZhangWin(sta.os, sta.cs, sta.rss))
	return res
}

func calcYangZhangWin(os, cs, rss []float64) float64 {
	n := len(os)
	nf := float64(n)
	var sumO, sumC, sumRS float64
	for i := 0; i < n; i++ {
		sumO += os[i]
		sumC += cs[i]
		sumRS += rss[i]
	}
	meanO := sumO / nf
	meanC := sumC / nf
	var sqO, sqC float64
	for i := 0; i < n; i++ {
		do := os[i] - meanO
		dc := cs[i] - meanC
		sqO += do * do
		sqC += dc * dc
	}
	varO := sqO / (nf - 1.0)
	varC := sqC / (nf - 1.0)
	varRS := sumRS / nf
	k := 0.34 / (1.34 + (nf+1.0)/(nf-1.0))
	variance := varO + k*varC + (1.0-k)*varRS
	if variance <= 0 {
		return 0.0
	}
	return math.Sqrt(variance)
}

// ============================================================================
// 4. Deterministic Online Proximity (Lorentzian KNN) & Volatility Clustering
// ============================================================================

// LorentzianKNN computes a strictly causal k-Nearest-Neighbors score in [-k, +k]
// using Lorentzian distance D = sum_m ln(1 + |f_m(t) - f_m(t-i)|) across 2..4 active
// non-nil feature Series. Candidate lags i step from horizon up to lookback by stride
// (stride <= 0 defaults to 1), using only fully realized labels sign(close[t-i+horizon] - close[t-i]).
func LorentzianKNN(close *Series, f1, f2, f3, f4 *Series, lookback, k, horizon, stride int) *Series {
	effStride := stride
	if effStride <= 0 {
		effStride = 1
	}
	key := pkey(
		serIDKey(f1), serIDKey(f2), serIDKey(f3), serIDKey(f4),
		ikey(lookback), ikey(k), ikey(horizon), ikey(effStride),
	)
	res := close.To("_lorentz_knn", key)
	if res.Cached() {
		return res
	}
	var active [4]*Series
	numFeats := 0
	for _, f := range [4]*Series{f1, f2, f3, f4} {
		if f != nil {
			active[numFeats] = f
			numFeats++
		}
	}
	if lookback < 1 || k < 1 || horizon < 1 || lookback < horizon || numFeats < 2 {
		res.Append(math.NaN())
		return res
	}
	maxKeep := lookback + 1
	sta, _ := res.More.(*lorentzianKNNState)
	if sta == nil {
		sta = &lorentzianKNNState{
			closes:  make([]float64, 0, maxKeep),
			topDist: make([]float64, k),
			topLbl:  make([]float64, k),
		}
		for m := 0; m < numFeats; m++ {
			sta.feats[m] = make([]float64, 0, maxKeep)
		}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			orig := more.(*lorentzianKNNState)
			cp := &lorentzianKNNState{
				closes:  append([]float64(nil), orig.closes...),
				topDist: make([]float64, len(orig.topDist)),
				topLbl:  make([]float64, len(orig.topLbl)),
			}
			for m := 0; m < 4; m++ {
				if orig.feats[m] != nil {
					cp.feats[m] = append([]float64(nil), orig.feats[m]...)
				}
			}
			return cp
		}
	}

	c := close.Get(0)
	var curFeats [4]float64
	curValid := isFiniteVal(c)
	for m := 0; m < numFeats; m++ {
		fv := active[m].Get(0)
		curFeats[m] = fv
		if !isFiniteVal(fv) {
			curValid = false
		}
	}

	sta.closes = pushBounded(sta.closes, maxKeep, c)
	for m := 0; m < numFeats; m++ {
		sta.feats[m] = pushBounded(sta.feats[m], maxKeep, curFeats[m])
	}

	if !curValid {
		res.Append(math.NaN())
		return res
	}

	curIdx := len(sta.closes) - 1
	maxLag := min(lookback, curIdx)
	topLen := 0
	for lag := horizon; lag <= maxLag; lag += effStride {
		cand := curIdx - lag
		fut := cand + horizon // Always <= curIdx since lag >= horizon (strictly causal).
		cCand := sta.closes[cand]
		cFut := sta.closes[fut]
		if !isFiniteVal(cCand) || !isFiniteVal(cFut) {
			continue
		}
		dist := 0.0
		candOK := true
		for m := 0; m < numFeats; m++ {
			cf := sta.feats[m][cand]
			if !isFiniteVal(cf) {
				candOK = false
				break
			}
			dist += math.Log1p(math.Abs(curFeats[m] - cf))
		}
		if !candOK {
			continue
		}
		if topLen == k && dist >= sta.topDist[k-1] {
			continue
		}
		lbl := 0.0
		if cFut > cCand {
			lbl = 1.0
		} else if cFut < cCand {
			lbl = -1.0
		}
		topLen = insertTopKNeighbor(sta.topDist, sta.topLbl, topLen, k, dist, lbl)
	}

	if topLen < k {
		res.Append(math.NaN())
		return res
	}
	var sumLbl float64
	for i := 0; i < k; i++ {
		sumLbl += sta.topLbl[i]
	}
	res.Append(sumLbl)
	return res
}

func insertTopKNeighbor(topDist, topLbl []float64, topLen, k int, dist, lbl float64) int {
	// Upper-bound search keeps equal distances ordered by smaller lag (more recent first).
	lo, hi := 0, topLen
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if dist < topDist[mid] {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	pos := lo
	if topLen < k {
		copy(topDist[pos+1:topLen+1], topDist[pos:topLen])
		copy(topLbl[pos+1:topLen+1], topLbl[pos:topLen])
		topDist[pos] = dist
		topLbl[pos] = lbl
		return topLen + 1
	}
	if pos < k {
		copy(topDist[pos+1:k], topDist[pos:k-1])
		copy(topLbl[pos+1:k], topLbl[pos:k-1])
		topDist[pos] = dist
		topLbl[pos] = lbl
	}
	return k
}

// RollingKMeans3 computes deterministic 1D 3-cluster K-Means over the past period >= 3
// valid observations (seeded with (P25, P50, P75) quartiles or (min, mid, max) if tied;
// zero randomness; maxIter <= 0 defaults to 10). Returns (assignedCluster[0/1/2], lowCentroid, midCentroid, highCentroid).
func RollingKMeans3(src *Series, period, maxIter int) (*Series, *Series, *Series, *Series) {
	effIter := maxIter
	if effIter <= 0 {
		effIter = 10
	}
	k := pkey(ikey(period), ikey(effIter))
	clsOut := src.To("_rkmeans3_cls", k)
	lowOut := src.To("_rkmeans3_low", k)
	midOut := src.To("_rkmeans3_mid", k)
	highOut := src.To("_rkmeans3_high", k)
	if clsOut.Cached() {
		return clsOut, lowOut, midOut, highOut
	}
	if period < 3 {
		clsOut.Append(math.NaN())
		lowOut.Append(math.NaN())
		midOut.Append(math.NaN())
		highOut.Append(math.NaN())
		return clsOut, lowOut, midOut, highOut
	}
	sta := getOrInitWinScratch(clsOut, period)
	v := src.Get(0)
	if !isFiniteVal(v) {
		clsOut.Append(math.NaN())
		lowOut.Append(math.NaN())
		midOut.Append(math.NaN())
		highOut.Append(math.NaN())
		return clsOut, lowOut, midOut, highOut
	}
	sta.win = pushBounded(sta.win, period, v)
	if len(sta.win) < period {
		clsOut.Append(math.NaN())
		lowOut.Append(math.NaN())
		midOut.Append(math.NaN())
		highOut.Append(math.NaN())
		return clsOut, lowOut, midOut, highOut
	}
	cls, c0, c1, c2 := calcKMeans3Win(sta.win, sta.scratch, effIter)
	clsOut.Append(cls)
	lowOut.Append(c0)
	midOut.Append(c1)
	highOut.Append(c2)
	return clsOut, lowOut, midOut, highOut
}

func calcKMeans3Win(win, sortedBuf []float64, maxIter int) (cls, lowC, midC, highC float64) {
	copy(sortedBuf, win)
	slices.Sort(sortedBuf)
	n := len(sortedBuf)
	minV, maxV := sortedBuf[0], sortedBuf[n-1]
	if maxV <= minV {
		return 0.0, minV, minV, minV
	}
	c0 := quantileSortedSlice(sortedBuf, 0.25)
	c1 := quantileSortedSlice(sortedBuf, 0.50)
	c2 := quantileSortedSlice(sortedBuf, 0.75)
	if !(c0 < c1 && c1 < c2) {
		c0 = minV
		c2 = maxV
		midTarget := 0.5 * (minV + maxV)
		c1 = midTarget
		bestGap := math.Inf(1)
		for _, v := range sortedBuf {
			if v > minV && v < maxV {
				if gap := math.Abs(v - midTarget); gap < bestGap {
					bestGap = gap
					c1 = v
				}
			}
		}
	}
	for it := 0; it < maxIter; it++ {
		var s0, s1, s2 float64
		var n0, n1, n2 int
		for _, v := range sortedBuf {
			d0 := math.Abs(v - c0)
			d1 := math.Abs(v - c1)
			d2 := math.Abs(v - c2)
			if d0 <= d1 && d0 <= d2 {
				s0 += v
				n0++
			} else if d1 <= d2 {
				s1 += v
				n1++
			} else {
				s2 += v
				n2++
			}
		}
		nc0, nc1, nc2 := c0, c1, c2
		if n0 > 0 {
			nc0 = s0 / float64(n0)
		}
		if n1 > 0 {
			nc1 = s1 / float64(n1)
		}
		if n2 > 0 {
			nc2 = s2 / float64(n2)
		}
		if nc0 > nc1 {
			nc0, nc1 = nc1, nc0
		}
		if nc1 > nc2 {
			nc1, nc2 = nc2, nc1
		}
		if nc0 > nc1 {
			nc0, nc1 = nc1, nc0
		}
		if nc0 == c0 && nc1 == c1 && nc2 == c2 {
			break
		}
		c0, c1, c2 = nc0, nc1, nc2
	}
	cur := win[len(win)-1]
	d0 := math.Abs(cur - c0)
	d1 := math.Abs(cur - c1)
	d2 := math.Abs(cur - c2)
	best := 0.0
	bestDist := d0
	if d1 < bestDist {
		best = 1.0
		bestDist = d1
	}
	if d2 < bestDist {
		best = 2.0
	}
	return best, c0, c1, c2
}
