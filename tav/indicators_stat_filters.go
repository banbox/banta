package tav

import (
	"math"
	"slices"
)

func isFiniteVecVal(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func pushBoundedVec(buf []float64, capLen int, v float64) []float64 {
	if len(buf) < capLen {
		return append(buf, v)
	}
	copy(buf, buf[1:])
	buf[capLen-1] = v
	return buf
}

// ============================================================================
// 1. Signal Processing & Recursive Filters
// ============================================================================

// Kalman1D computes a 1D random-walk state-space Kalman filter estimate.
func Kalman1D(src []float64, processNoise, measNoise float64) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || !isFiniteVecVal(processNoise) || !isFiniteVecVal(measNoise) || processNoise <= 0 || measNoise <= 0 {
		return out
	}
	var (
		x    float64
		p    float64
		init bool
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		if !init {
			x = v
			p = measNoise
			init = true
			out[i] = x
			continue
		}
		pPred := p + processNoise
		gain := pPred / (pPred + measNoise)
		x = x + gain*(v-x)
		p = (1.0 - gain) * pPred
		out[i] = x
	}
	return out
}

// KalmanTrend computes a 2-state local-linear-trend Kalman filter returning (level, velocity).
func KalmanTrend(src []float64, processNoise, measNoise float64) ([]float64, []float64) {
	n := len(src)
	lvlOut, velOut := nanSlice(n), nanSlice(n)
	if n == 0 || !isFiniteVecVal(processNoise) || !isFiniteVecVal(measNoise) || processNoise <= 0 || measNoise <= 0 {
		return lvlOut, velOut
	}
	var (
		x0, x1        float64
		p00, p01, p11 float64
		init          bool
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		if !init {
			x0 = v
			x1 = 0.0
			p00 = measNoise
			p01 = 0.0
			p11 = measNoise
			init = true
			lvlOut[i] = x0
			velOut[i] = 0.0
			continue
		}
		x0Pred := x0 + x1
		x1Pred := x1
		p00Pred := p00 + 2.0*p01 + p11 + processNoise
		p01Pred := p01 + p11
		p11Pred := p11 + processNoise

		innov := v - x0Pred
		s := p00Pred + measNoise
		k0 := p00Pred / s
		k1 := p01Pred / s

		x0 = x0Pred + k0*innov
		x1 = x1Pred + k1*innov

		omk0 := 1.0 - k0
		p00 = omk0*omk0*p00Pred + k0*k0*measNoise
		p01 = omk0*(p01Pred-k1*p00Pred) + k0*k1*measNoise
		p11 = k1*k1*p00Pred - 2.0*k1*p01Pred + p11Pred + k1*k1*measNoise

		lvlOut[i] = x0
		velOut[i] = x1
	}
	return lvlOut, velOut
}

// LaguerreFilter computes John Ehlers' 4-element Laguerre Filter for gamma in [0, 1).
func LaguerreFilter(src []float64, gamma float64) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || !isFiniteVecVal(gamma) || gamma < 0 || gamma >= 1 {
		return out
	}
	var (
		l0, l1, l2, l3 float64
		validCount     int
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		validCount++
		if validCount == 1 {
			l0, l1, l2, l3 = v, v, v, v
			out[i] = v
			continue
		}
		p0, p1, p2, p3 := l0, l1, l2, l3
		l0 = (1.0-gamma)*v + gamma*p0
		l1 = -gamma*l0 + p0 + gamma*p1
		l2 = -gamma*l1 + p1 + gamma*p2
		l3 = -gamma*l2 + p2 + gamma*p3
		out[i] = (l0 + 2.0*l1 + 2.0*l2 + l3) / 6.0
	}
	return out
}

// LaguerreRSI computes John Ehlers' Laguerre RSI in [0, 100] for gamma in [0, 1).
func LaguerreRSI(src []float64, gamma float64) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || !isFiniteVecVal(gamma) || gamma < 0 || gamma >= 1 {
		return out
	}
	var (
		l0, l1, l2, l3 float64
		validCount     int
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		validCount++
		if validCount == 1 {
			l0, l1, l2, l3 = v, v, v, v
			continue
		}
		p0, p1, p2, p3 := l0, l1, l2, l3
		l0 = (1.0-gamma)*v + gamma*p0
		l1 = -gamma*l0 + p0 + gamma*p1
		l2 = -gamma*l1 + p1 + gamma*p2
		l3 = -gamma*l2 + p2 + gamma*p3

		var cu, cd float64
		if l0 >= l1 {
			cu += l0 - l1
		} else {
			cd += l1 - l0
		}
		if l1 >= l2 {
			cu += l1 - l2
		} else {
			cd += l2 - l1
		}
		if l2 >= l3 {
			cu += l2 - l3
		} else {
			cd += l3 - l2
		}
		denom := cu + cd
		if denom == 0 {
			out[i] = 50.0
		} else {
			lrsi := 100.0 * (cu / denom)
			if lrsi < 0 {
				lrsi = 0.0
			} else if lrsi > 100 {
				lrsi = 100.0
			}
			out[i] = lrsi
		}
	}
	return out
}

// Butterworth2 computes John Ehlers' 2-Pole Butterworth lowpass filter.
func Butterworth2(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 1 {
		return out
	}
	ang := 1.4142135623730951 * math.Pi / float64(period)
	a := math.Exp(-ang)
	b := 2.0 * a * math.Cos(ang)
	c2 := b
	c3 := -a * a
	c1 := (1.0 - b + a*a) * 0.25

	var (
		x1, x2, y1, y2 float64
		validCount     int
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		validCount++
		if validCount == 1 {
			x1 = v
			y1 = v
			out[i] = v
			continue
		}
		if validCount == 2 {
			x2 = x1
			x1 = v
			y2 = y1
			y1 = v
			out[i] = v
			continue
		}
		cur := c1*(v+2.0*x1+x2) + c2*y1 + c3*y2
		x2 = x1
		x1 = v
		y2 = y1
		y1 = cur
		out[i] = cur
	}
	return out
}

// GaussianFilter computes John Ehlers' N-Pole Gaussian Filter for poles in [1, 4].
func GaussianFilter(src []float64, period, poles int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 1 || poles < 1 || poles > 4 {
		return out
	}
	alpha := gaussianAlphaVec(period, poles)
	om := 1.0 - alpha
	var (
		s    [4]float64
		init bool
	)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		if !init {
			s = [4]float64{v, v, v, v}
			init = true
			out[i] = v
			continue
		}
		cur := v
		for p := 0; p < poles; p++ {
			cur = alpha*cur + om*s[p]
			s[p] = cur
		}
		out[i] = cur
	}
	return out
}

func gaussianAlphaVec(period, poles int) float64 {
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

// ZScore computes the rolling standard score (x - mean) / std (ddof=0, std==0 -> 0).
func ZScore(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 1 {
		return out
	}
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcZScoreVecWin(win)
	}
	return out
}

func calcZScoreVecWin(win []float64) float64 {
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
func Skew(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 3 {
		return out
	}
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcSampleSkewVec(win)
	}
	return out
}

func calcSampleSkewVec(win []float64) float64 {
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
func Kurt(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 4 {
		return out
	}
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcSampleKurtVec(win)
	}
	return out
}

func calcSampleKurtVec(win []float64) float64 {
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

// RollingQuantile computes the linear-interpolated rolling quantile for q in [0, 1].
func RollingQuantile(src []float64, period int, q float64) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 1 || !isFiniteVecVal(q) || q < 0 || q > 1 {
		return out
	}
	win := make([]float64, 0, period)
	scratch := make([]float64, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		copy(scratch, win)
		slices.Sort(scratch)
		out[i] = quantileSortedVec(scratch, q)
	}
	return out
}

func quantileSortedVec(sorted []float64, q float64) float64 {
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
// valid paired observations, returning (beta, alpha).
func RollingBeta(y, x []float64, period int) ([]float64, []float64) {
	n := len(y)
	betaOut, alphaOut := nanSlice(n), nanSlice(n)
	if n == 0 || len(x) < n || period < 2 {
		return betaOut, alphaOut
	}
	ys := make([]float64, 0, period)
	xs := make([]float64, 0, period)
	for i := 0; i < n; i++ {
		yv, xv := y[i], x[i]
		if !isFiniteVecVal(yv) || !isFiniteVecVal(xv) {
			continue
		}
		ys = pushBoundedVec(ys, period, yv)
		xs = pushBoundedVec(xs, period, xv)
		if len(ys) < period {
			continue
		}
		betaOut[i], alphaOut[i] = calcOLSVecWin(ys, xs)
	}
	return betaOut, alphaOut
}

func calcOLSVecWin(ys, xs []float64) (beta, alpha float64) {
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

// RSquare computes the rolling coefficient of determination R^2 in [0, 1] against 0..period-1.
func RSquare(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 2 {
		return out
	}
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcRSquareVecWin(win)
	}
	return out
}

func calcRSquareVecWin(win []float64) float64 {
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

// Hurst computes the rolling Rescaled Range (R/S) Hurst exponent in [0, 1] for period >= 8.
func Hurst(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 8 {
		return out
	}
	expectedRS := spitzerExpectedRSVec(period - 1)
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcHurstVecWin(win, expectedRS)
	}
	return out
}

func spitzerExpectedRSVec(steps int) float64 {
	var sumInvSqrt float64
	for j := 1; j <= steps; j++ {
		sumInvSqrt += 1.0 / math.Sqrt(float64(j))
	}
	return math.Sqrt(2.0/math.Pi) * sumInvSqrt
}

func calcHurstVecWin(win []float64, expectedRS float64) float64 {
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

// FDI computes Carlos Sevcik's Fractal Dimension Index in [1, 2] over period >= 2 valid bars.
func FDI(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 2 {
		return out
	}
	win := make([]float64, 0, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcFDIVecWin(win)
	}
	return out
}

func calcFDIVecWin(win []float64) float64 {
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

// ShannonEntropy computes normalized equal-width binned Shannon entropy in [0, 1].
func ShannonEntropy(src []float64, period, numBins int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if n == 0 || period < 2 || numBins < 2 {
		return out
	}
	win := make([]float64, 0, period)
	counts := make([]int, numBins)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		out[i] = calcShannonEntropyVecWin(win, counts)
	}
	return out
}

func calcShannonEntropyVecWin(win []float64, counts []int) float64 {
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
// 3. OHLC Range Volatility Estimators
// ============================================================================

// ParkinsonVol computes Parkinson's (1980) high-low range volatility estimator.
func ParkinsonVol(high, low []float64, period int) []float64 {
	n := len(high)
	out := nanSlice(n)
	if n == 0 || len(low) < n || period < 1 {
		return out
	}
	win := make([]float64, 0, period)
	denom := 4.0 * float64(period) * math.Ln2
	for i := 0; i < n; i++ {
		h, l := high[i], low[i]
		if !isFiniteVecVal(h) || !isFiniteVecVal(l) || h <= 0 || l <= 0 || h < l {
			continue
		}
		hl := math.Log(h / l)
		win = pushBoundedVec(win, period, hl*hl)
		if len(win) < period {
			continue
		}
		var sum float64
		for _, term := range win {
			sum += term
		}
		variance := sum / denom
		if variance <= 0 {
			out[i] = 0.0
		} else {
			out[i] = math.Sqrt(variance)
		}
	}
	return out
}

// GarmanKlassVol computes Garman-Klass (1980) OHLC range volatility estimator.
func GarmanKlassVol(open, high, low, close []float64, period int) []float64 {
	n := len(close)
	out := nanSlice(n)
	if n == 0 || len(open) < n || len(high) < n || len(low) < n || period < 1 {
		return out
	}
	win := make([]float64, 0, period)
	k2 := 2.0*math.Ln2 - 1.0
	for i := 0; i < n; i++ {
		o, h, l, c := open[i], high[i], low[i], close[i]
		if !isFiniteVecVal(o) || !isFiniteVecVal(h) || !isFiniteVecVal(l) || !isFiniteVecVal(c) || o <= 0 || h <= 0 || l <= 0 || c <= 0 || h < l {
			continue
		}
		hl := math.Log(h / l)
		co := math.Log(c / o)
		win = pushBoundedVec(win, period, 0.5*hl*hl-k2*co*co)
		if len(win) < period {
			continue
		}
		var sum float64
		for _, term := range win {
			sum += term
		}
		variance := sum / float64(period)
		if variance <= 0 {
			out[i] = 0.0
		} else {
			out[i] = math.Sqrt(variance)
		}
	}
	return out
}

// YangZhangVol computes Yang-Zhang (2000) drift-independent OHLC volatility estimator for period >= 2.
func YangZhangVol(open, high, low, close []float64, period int) []float64 {
	n := len(close)
	out := nanSlice(n)
	if n == 0 || len(open) < n || len(high) < n || len(low) < n || period < 2 {
		return out
	}
	os := make([]float64, 0, period)
	cs := make([]float64, 0, period)
	rss := make([]float64, 0, period)
	var prevClose float64
	hasPrev := false
	for i := 0; i < n; i++ {
		o, h, l, c := open[i], high[i], low[i], close[i]
		if !isFiniteVecVal(o) || !isFiniteVecVal(h) || !isFiniteVecVal(l) || !isFiniteVecVal(c) || o <= 0 || h <= 0 || l <= 0 || c <= 0 || h < l {
			continue
		}
		if !hasPrev {
			prevClose = c
			hasPrev = true
			continue
		}
		oRet := math.Log(o / prevClose)
		cRet := math.Log(c / o)
		rsTerm := math.Log(h/c)*math.Log(h/o) + math.Log(l/c)*math.Log(l/o)
		prevClose = c

		os = pushBoundedVec(os, period, oRet)
		cs = pushBoundedVec(cs, period, cRet)
		rss = pushBoundedVec(rss, period, rsTerm)
		if len(os) < period {
			continue
		}
		out[i] = calcYangZhangVecWin(os, cs, rss)
	}
	return out
}

func calcYangZhangVecWin(os, cs, rss []float64) float64 {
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
// using Lorentzian distance across 2..4 active non-empty feature slices.
func LorentzianKNN(close []float64, f1, f2, f3, f4 []float64, lookback, k, horizon, stride int) []float64 {
	n := len(close)
	out := nanSlice(n)
	effStride := stride
	if effStride <= 0 {
		effStride = 1
	}
	var active [4][]float64
	numFeats := 0
	for _, f := range [4][]float64{f1, f2, f3, f4} {
		if len(f) > 0 {
			if len(f) < n {
				return out
			}
			active[numFeats] = f
			numFeats++
		}
	}
	if n == 0 || lookback < 1 || k < 1 || horizon < 1 || lookback < horizon || numFeats < 2 {
		return out
	}

	topDist := make([]float64, k)
	topLbl := make([]float64, k)
	for t := 0; t < n; t++ {
		c := close[t]
		if !isFiniteVecVal(c) {
			continue
		}
		var curFeats [4]float64
		curValid := true
		for m := 0; m < numFeats; m++ {
			fv := active[m][t]
			if !isFiniteVecVal(fv) {
				curValid = false
				break
			}
			curFeats[m] = fv
		}
		if !curValid {
			continue
		}

		maxLag := min(lookback, t)
		topLen := 0
		for lag := horizon; lag <= maxLag; lag += effStride {
			cand := t - lag
			fut := cand + horizon // Strictly <= t since lag >= horizon.
			cCand := close[cand]
			cFut := close[fut]
			if !isFiniteVecVal(cCand) || !isFiniteVecVal(cFut) {
				continue
			}
			dist := 0.0
			candOK := true
			for m := 0; m < numFeats; m++ {
				cf := active[m][cand]
				if !isFiniteVecVal(cf) {
					candOK = false
					break
				}
				dist += math.Log1p(math.Abs(curFeats[m] - cf))
			}
			if !candOK {
				continue
			}
			if topLen == k && dist >= topDist[k-1] {
				continue
			}
			lbl := 0.0
			if cFut > cCand {
				lbl = 1.0
			} else if cFut < cCand {
				lbl = -1.0
			}
			topLen = insertTopKNeighborVec(topDist, topLbl, topLen, k, dist, lbl)
		}
		if topLen < k {
			continue
		}
		var sumLbl float64
		for j := 0; j < k; j++ {
			sumLbl += topLbl[j]
		}
		out[t] = sumLbl
	}
	return out
}

func insertTopKNeighborVec(topDist, topLbl []float64, topLen, k int, dist, lbl float64) int {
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

// RollingKMeans3 computes deterministic 1D 3-cluster K-Means over period >= 3 valid values,
// returning (assignedCluster[0/1/2], lowCentroid, midCentroid, highCentroid).
func RollingKMeans3(src []float64, period, maxIter int) ([]float64, []float64, []float64, []float64) {
	n := len(src)
	clsOut, lowOut, midOut, highOut := nanSlice(n), nanSlice(n), nanSlice(n), nanSlice(n)
	if n == 0 || period < 3 {
		return clsOut, lowOut, midOut, highOut
	}
	effIter := maxIter
	if effIter <= 0 {
		effIter = 10
	}
	win := make([]float64, 0, period)
	scratch := make([]float64, period)
	for i, v := range src {
		if !isFiniteVecVal(v) {
			continue
		}
		win = pushBoundedVec(win, period, v)
		if len(win) < period {
			continue
		}
		clsOut[i], lowOut[i], midOut[i], highOut[i] = calcKMeans3VecWin(win, scratch, effIter)
	}
	return clsOut, lowOut, midOut, highOut
}

func calcKMeans3VecWin(win, sortedBuf []float64, maxIter int) (cls, lowC, midC, highC float64) {
	copy(sortedBuf, win)
	slices.Sort(sortedBuf)
	n := len(sortedBuf)
	minV, maxV := sortedBuf[0], sortedBuf[n-1]
	if maxV <= minV {
		return 0.0, minV, minV, minV
	}
	c0 := quantileSortedVec(sortedBuf, 0.25)
	c1 := quantileSortedVec(sortedBuf, 0.50)
	c2 := quantileSortedVec(sortedBuf, 0.75)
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
