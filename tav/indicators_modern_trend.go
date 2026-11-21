package tav

import "math"

func nanSlice(n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = math.NaN()
	}
	return s
}

// emaValidInit matches banta.EMA exactly (SMA seed over the first period valid observations,
// skipping isolated NaNs both during and after warmup).
func emaValidInit(data []float64, period int) []float64 {
	return ewmaValidInit(data, period, 2.0/float64(period+1))
}

func rmaValidInit(data []float64, period int) []float64 {
	return ewmaValidInit(data, period, 1.0/float64(period))
}

func ewmaValidInit(data []float64, period int, alpha float64) []float64 {
	n := len(data)
	out := nanSlice(n)
	if period < 1 || n == 0 {
		return out
	}
	sma := SMA(data, period)
	prev := math.NaN()
	for i, v := range data {
		if math.IsNaN(v) {
			continue
		}
		if math.IsNaN(prev) {
			prev = sma[i]
		} else {
			prev = alpha*v + (1-alpha)*prev
		}
		out[i] = prev
	}
	return out
}

// ChandelierExit computes Chuck LeBeau / Everget Chandelier Exit:
// (longStop, shortStop, dir).
func ChandelierExit(high, low, close []float64, period int, mult float64) ([]float64, []float64, []float64) {
	n := len(close)
	lsOut, ssOut, dirOut := nanSlice(n), nanSlice(n), nanSlice(n)
	if period < 1 || n == 0 || len(high) < n || len(low) < n || math.IsNaN(mult) {
		return lsOut, ssOut, dirOut
	}
	hh := Highest(high, period)
	ll := Lowest(low, period)
	atr := rmaValidInit(TR(high, low, close), period)

	var (
		longStop  float64
		shortStop float64
		prevClose = math.NaN()
		dir       = 1.0
		init      bool
	)
	for i := 0; i < n; i++ {
		c := close[i]
		if math.IsNaN(hh[i]) || math.IsNaN(ll[i]) || math.IsNaN(atr[i]) || math.IsNaN(c) {
			if !math.IsNaN(c) {
				prevClose = c
			}
			continue
		}
		rawLong := hh[i] - mult*atr[i]
		rawShort := ll[i] + mult*atr[i]
		prevLS := rawLong
		prevSS := rawShort
		if init {
			prevLS = longStop
			prevSS = shortStop
			if !math.IsNaN(prevClose) {
				if prevClose > prevLS {
					rawLong = math.Max(rawLong, prevLS)
				}
				if prevClose < prevSS {
					rawShort = math.Min(rawShort, prevSS)
				}
			}
		}
		if c > prevSS {
			dir = 1.0
		} else if c < prevLS {
			dir = -1.0
		} else if !init {
			dir = 1.0
		}
		longStop = rawLong
		shortStop = rawShort
		prevClose = c
		init = true
		lsOut[i] = rawLong
		ssOut[i] = rawShort
		dirOut[i] = dir
	}
	return lsOut, ssOut, dirOut
}

// SqueezeMomentum computes LazyBear's TTM Squeeze Momentum (mom, sqz).
func SqueezeMomentum(high, low, close []float64, bbLen int, bbMult float64, kcLen int, kcMult float64) ([]float64, []float64) {
	n := len(close)
	momOut, sqzOut := nanSlice(n), nanSlice(n)
	if bbLen < 1 || kcLen < 1 || n == 0 || len(high) < n || len(low) < n || math.IsNaN(bbMult) || math.IsNaN(kcMult) {
		return momOut, sqzOut
	}
	bbUp, _, bbLow := BBANDS(close, bbLen, bbMult, bbMult)
	kcMA := SMA(close, kcLen)
	kcRange := SMA(TR(high, low, close), kcLen)
	hh := Highest(high, kcLen)
	ll := Lowest(low, kcLen)

	delta := nanSlice(n)
	for i := 0; i < n; i++ {
		if !math.IsNaN(close[i]) && !math.IsNaN(hh[i]) && !math.IsNaN(ll[i]) && !math.IsNaN(kcMA[i]) {
			delta[i] = close[i] - ((hh[i]+ll[i])*0.5+kcMA[i])*0.5
		}
	}
	momOut = LinReg(delta, kcLen)
	for i := 0; i < n; i++ {
		if !math.IsNaN(bbUp[i]) && !math.IsNaN(bbLow[i]) && !math.IsNaN(kcMA[i]) && !math.IsNaN(kcRange[i]) {
			kcUp := kcMA[i] + kcMult*kcRange[i]
			kcLow := kcMA[i] - kcMult*kcRange[i]
			if bbLow[i] > kcLow && bbUp[i] < kcUp {
				sqzOut[i] = 1.0
			} else {
				sqzOut[i] = 0.0
			}
		}
	}
	return momOut, sqzOut
}

// Alligator computes Bill Williams' Alligator lines (jaw, teeth, lips) using
// SMMA (RMA) shifted forward causally by (jawOff, teethOff, lipsOff) bars.
func Alligator(src []float64, jawLen, teethLen, lipsLen, jawOff, teethOff, lipsOff int) ([]float64, []float64, []float64) {
	n := len(src)
	if jawLen < 1 || teethLen < 1 || lipsLen < 1 || jawOff < 0 || teethOff < 0 || lipsOff < 0 || n == 0 {
		return nanSlice(n), nanSlice(n), nanSlice(n)
	}
	shiftForward := func(raw []float64, off int) []float64 {
		if off == 0 {
			return raw
		}
		out := nanSlice(n)
		for i := off; i < n; i++ {
			out[i] = raw[i-off]
		}
		return out
	}
	jaw := shiftForward(rmaValidInit(src, jawLen), jawOff)
	teeth := shiftForward(rmaValidInit(src, teethLen), teethOff)
	lips := shiftForward(rmaValidInit(src, lipsLen), lipsOff)
	return jaw, teeth, lips
}

// Fractals computes Bill Williams' Fractals (upFractal, downFractal) confirmed
// causally n bars after the extremum over a (2*n + 1)-bar window.
func Fractals(high, low []float64, n int) ([]float64, []float64) {
	length := len(high)
	upOut, dnOut := nanSlice(length), nanSlice(length)
	if n < 1 || length == 0 || len(low) < length {
		return upOut, dnOut
	}
	win := 2*n + 1
	for i := win - 1; i < length; i++ {
		start := i - win + 1
		upOut[i] = evalWindowExtremumVec(high[start:i+1], n, true)
		dnOut[i] = evalWindowExtremumVec(low[start:i+1], n, false)
	}
	return upOut, dnOut
}

func evalWindowExtremumVec(win []float64, mid int, isHigh bool) float64 {
	center := win[mid]
	if math.IsNaN(center) {
		return math.NaN()
	}
	for i, v := range win {
		if math.IsNaN(v) {
			return math.NaN()
		}
		if i == mid {
			continue
		}
		if isHigh && v >= center {
			return math.NaN()
		}
		if !isHigh && v <= center {
			return math.NaN()
		}
	}
	return center
}

// Vortex computes the Vortex Indicator (VI+, VI-) over period bars.
func Vortex(high, low, close []float64, period int) ([]float64, []float64) {
	n := len(close)
	vip, vim := nanSlice(n), nanSlice(n)
	if period < 1 || n == 0 || len(high) < n || len(low) < n {
		return vip, vim
	}
	var (
		vmP     = make([]float64, 0, period+1)
		vmM     = make([]float64, 0, period+1)
		trs     = make([]float64, 0, period+1)
		sumP    float64
		sumM    float64
		sumTR   float64
		prevH   float64
		prevL   float64
		prevC   float64
		hasPrev bool
	)
	for i := 0; i < n; i++ {
		h, l, c := high[i], low[i], close[i]
		if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) {
			continue
		}
		if !hasPrev {
			prevH, prevL, prevC = h, l, c
			hasPrev = true
			continue
		}
		vmp := math.Abs(h - prevL)
		vmm := math.Abs(l - prevH)
		tr := max(h-l, math.Abs(h-prevC), math.Abs(l-prevC))
		prevH, prevL, prevC = h, l, c

		if len(trs) >= period {
			sumP -= vmP[0]
			sumM -= vmM[0]
			sumTR -= trs[0]
			vmP = vmP[1:]
			vmM = vmM[1:]
			trs = trs[1:]
		}
		vmP = append(vmP, vmp)
		vmM = append(vmM, vmm)
		trs = append(trs, tr)
		sumP += vmp
		sumM += vmm
		sumTR += tr
		if len(trs) >= period && sumTR > 0 {
			vip[i] = sumP / sumTR
			vim[i] = sumM / sumTR
		}
	}
	return vip, vim
}

// PPO computes the Percentage Price Oscillator (ppo, signalLine, hist).
func PPO(src []float64, fast, slow, signal int) ([]float64, []float64, []float64) {
	n := len(src)
	ppoOut, sigOut, histOut := nanSlice(n), nanSlice(n), nanSlice(n)
	if fast < 1 || slow < 1 || signal < 1 || n == 0 {
		return ppoOut, sigOut, histOut
	}
	fEMA := emaValidInit(src, fast)
	sEMA := emaValidInit(src, slow)
	for i := 0; i < n; i++ {
		if !math.IsNaN(fEMA[i]) && !math.IsNaN(sEMA[i]) && sEMA[i] != 0 {
			ppoOut[i] = (fEMA[i] - sEMA[i]) / sEMA[i] * 100.0
		}
	}
	sigOut = emaValidInit(ppoOut, signal)
	for i := 0; i < n; i++ {
		if !math.IsNaN(ppoOut[i]) && !math.IsNaN(sigOut[i]) {
			histOut[i] = ppoOut[i] - sigOut[i]
		}
	}
	return ppoOut, sigOut, histOut
}

// WaveTrend computes LazyBear's WaveTrend Oscillator (wt1, wt2).
func WaveTrend(high, low, close []float64, chLen, avgLen, maLen int) ([]float64, []float64) {
	n := len(close)
	if chLen < 1 || avgLen < 1 || maLen < 1 || n == 0 || len(high) < n || len(low) < n {
		return nanSlice(n), nanSlice(n)
	}
	ap := nanSlice(n)
	for i := 0; i < n; i++ {
		ap[i] = (high[i] + low[i] + close[i]) / 3.0
	}
	esa := emaValidInit(ap, chLen)
	absDiff := nanSlice(n)
	for i := 0; i < n; i++ {
		if !math.IsNaN(ap[i]) && !math.IsNaN(esa[i]) {
			absDiff[i] = math.Abs(ap[i] - esa[i])
		}
	}
	d := emaValidInit(absDiff, chLen)
	ci := nanSlice(n)
	for i := 0; i < n; i++ {
		if !math.IsNaN(ap[i]) && !math.IsNaN(esa[i]) && !math.IsNaN(d[i]) {
			if d[i] == 0 {
				ci[i] = 0.0
			} else {
				ci[i] = (ap[i] - esa[i]) / (0.015 * d[i])
			}
		}
	}
	wt1 := emaValidInit(ci, avgLen)
	wt2 := SMA(wt1, maLen)
	return wt1, wt2
}

// QQE computes Quantitative Qualitative Estimation (rsiMa, trailingLine, dir).
func QQE(src []float64, rsiPeriod, sf int, wp float64) ([]float64, []float64, []float64) {
	n := len(src)
	rmOut, tlOut, dirOut := nanSlice(n), nanSlice(n), nanSlice(n)
	if rsiPeriod < 1 || sf < 1 || n == 0 || math.IsNaN(wp) || wp <= 0 {
		return rmOut, tlOut, dirOut
	}
	wildersPeriod := rsiPeriod*2 - 1
	rsi := RSI(src, rsiPeriod)
	rmOut = emaValidInit(rsi, sf)

	atrRsi := nanSlice(n)
	var prevRsiMa float64
	hasPrev := false
	for i, v := range rmOut {
		if math.IsNaN(v) {
			continue
		}
		if !hasPrev {
			prevRsiMa = v
			hasPrev = true
			continue
		}
		atrRsi[i] = math.Abs(v - prevRsiMa)
		prevRsiMa = v
	}
	maAtrRsi := emaValidInit(atrRsi, wildersPeriod)
	darRaw := emaValidInit(maAtrRsi, wildersPeriod)

	var (
		longBand      float64
		shortBand     float64
		lastBandRsiMa float64
		dir           = 1.0
		bandInit      bool
	)
	for i := 0; i < n; i++ {
		rsiMaVal := rmOut[i]
		darVal := darRaw[i] * wp
		if math.IsNaN(rsiMaVal) || math.IsNaN(darVal) {
			continue
		}
		newLong := rsiMaVal - darVal
		newShort := rsiMaVal + darVal
		if !bandInit {
			longBand = newLong
			shortBand = newShort
			dir = 1.0
			lastBandRsiMa = rsiMaVal
			bandInit = true
		} else {
			prevLB := longBand
			prevSB := shortBand
			if lastBandRsiMa > prevLB && rsiMaVal > prevLB {
				longBand = math.Max(prevLB, newLong)
			} else {
				longBand = newLong
			}
			if lastBandRsiMa < prevSB && rsiMaVal < prevSB {
				shortBand = math.Min(prevSB, newShort)
			} else {
				shortBand = newShort
			}
			if rsiMaVal > prevSB {
				dir = 1.0
			} else if rsiMaVal < prevLB {
				dir = -1.0
			}
			lastBandRsiMa = rsiMaVal
		}
		if dir == 1.0 {
			tlOut[i] = longBand
		} else {
			tlOut[i] = shortBand
		}
		dirOut[i] = dir
	}
	return rmOut, tlOut, dirOut
}

// SSLChannel computes ErwinBeckers' SSL Channel (sslDown, sslUp).
func SSLChannel(high, low, close []float64, period int) ([]float64, []float64) {
	n := len(close)
	dnOut, upOut := nanSlice(n), nanSlice(n)
	if period < 1 || n == 0 || len(high) < n || len(low) < n {
		return dnOut, upOut
	}
	smaH := SMA(high, period)
	smaL := SMA(low, period)
	hlv := 0
	for i := 0; i < n; i++ {
		if math.IsNaN(smaH[i]) || math.IsNaN(smaL[i]) || math.IsNaN(close[i]) {
			continue
		}
		if close[i] > smaH[i] {
			hlv = 1
		} else if close[i] < smaL[i] {
			hlv = -1
		}
		if hlv < 0 {
			dnOut[i] = smaH[i]
			upOut[i] = smaL[i]
		} else {
			dnOut[i] = smaL[i]
			upOut[i] = smaH[i]
		}
	}
	return dnOut, upOut
}

// WaddahAttar computes LazyBear's Waddah Attar Explosion (trendHeight, explosionLine).
func WaddahAttar(close []float64, fast, slow, bbLen int, bbMult, mult float64) ([]float64, []float64) {
	n := len(close)
	trOut, exOut := nanSlice(n), nanSlice(n)
	if fast < 1 || slow < 1 || bbLen < 1 || n == 0 || math.IsNaN(bbMult) || math.IsNaN(mult) {
		return trOut, exOut
	}
	fEMA := emaValidInit(close, fast)
	sEMA := emaValidInit(close, slow)
	bbUp, _, bbLow := BBANDS(close, bbLen, bbMult, bbMult)

	var prevMacd float64
	hasPrev := false
	for i := 0; i < n; i++ {
		macd := fEMA[i] - sEMA[i]
		if !math.IsNaN(macd) {
			if hasPrev {
				trOut[i] = (macd - prevMacd) * mult
			}
			prevMacd = macd
			hasPrev = true
		}
		if !math.IsNaN(bbUp[i]) && !math.IsNaN(bbLow[i]) {
			exOut[i] = bbUp[i] - bbLow[i]
		}
	}
	return trOut, exOut
}

// McGinleyDynamic computes John McGinley's adaptive moving average.
func McGinleyDynamic(src []float64, period int) []float64 {
	n := len(src)
	out := nanSlice(n)
	if period < 1 || n == 0 {
		return out
	}
	var md float64
	hasVal := false
	for i, v := range src {
		if math.IsNaN(v) {
			continue
		}
		if !hasVal {
			md = v
			hasVal = true
			out[i] = md
			continue
		}
		ratio := 1.0
		if md > 0 && v > 0 {
			ratio = v / md
		}
		r2 := ratio * ratio
		denom := float64(period) * r2 * r2
		if denom == 0 {
			md = v
		} else {
			md = md + (v-md)/denom
		}
		out[i] = md
	}
	return out
}

// ElderRay computes Alexander Elder's Bull Power and Bear Power.
func ElderRay(high, low, close []float64, period int) ([]float64, []float64) {
	n := len(close)
	bull, bear := nanSlice(n), nanSlice(n)
	if period < 1 || n == 0 || len(high) < n || len(low) < n {
		return bull, bear
	}
	ema := emaValidInit(close, period)
	for i := 0; i < n; i++ {
		if !math.IsNaN(ema[i]) && !math.IsNaN(high[i]) {
			bull[i] = high[i] - ema[i]
		}
		if !math.IsNaN(ema[i]) && !math.IsNaN(low[i]) {
			bear[i] = low[i] - ema[i]
		}
	}
	return bull, bear
}

// RollingVolumeProfile computes a rolling Volume Profile over the past period
// valid bars partitioned into numBins equal-width price bins, returning (poc, vah, val).
func RollingVolumeProfile(high, low, close, volume []float64, period, numBins int, valueAreaPct float64) ([]float64, []float64, []float64) {
	n := len(close)
	pocOut, vahOut, valOut := nanSlice(n), nanSlice(n), nanSlice(n)
	vaPct := valueAreaPct
	if vaPct <= 0 {
		vaPct = 0.70
	}
	if period < 1 || numBins < 1 || n == 0 || len(high) < n || len(low) < n || len(volume) < n || math.IsNaN(vaPct) || vaPct > 1.0 {
		return pocOut, vahOut, valOut
	}
	hs := make([]float64, 0, period+1)
	ls := make([]float64, 0, period+1)
	cs := make([]float64, 0, period+1)
	vs := make([]float64, 0, period+1)
	for i := 0; i < n; i++ {
		h, l, c, v := high[i], low[i], close[i], volume[i]
		if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) || v < 0 || h < l {
			continue
		}
		if len(hs) >= period {
			hs = hs[1:]
			ls = ls[1:]
			cs = cs[1:]
			vs = vs[1:]
		}
		hs = append(hs, h)
		ls = append(ls, l)
		cs = append(cs, c)
		vs = append(vs, v)
		if len(hs) >= period {
			pocOut[i], vahOut[i], valOut[i] = computeVolumeProfileWindowVec(hs, ls, cs, vs, numBins, vaPct)
		}
	}
	return pocOut, vahOut, valOut
}

func computeVolumeProfileWindowVec(hs, ls, cs, vs []float64, numBins int, vaPct float64) (poc, vah, val float64) {
	minLow := ls[0]
	maxHigh := hs[0]
	var totalVol float64
	for i := range vs {
		if ls[i] < minLow {
			minLow = ls[i]
		}
		if hs[i] > maxHigh {
			maxHigh = hs[i]
		}
		totalVol += vs[i]
	}
	if totalVol <= 0 {
		nan := math.NaN()
		return nan, nan, nan
	}
	if maxHigh <= minLow {
		return minLow, maxHigh, minLow
	}
	if numBins == 1 {
		return (minLow + maxHigh) * 0.5, maxHigh, minLow
	}
	binSize := (maxHigh - minLow) / float64(numBins)
	bins := make([]float64, numBins)
	clampBin := func(idx int) int {
		if idx < 0 {
			return 0
		}
		if idx >= numBins {
			return numBins - 1
		}
		return idx
	}
	for i, bv := range vs {
		if bv <= 0 {
			continue
		}
		bh, bl, bc := hs[i], ls[i], cs[i]
		if bh <= bl {
			idx := clampBin(int((bc - minLow) / binSize))
			bins[idx] += bv
			continue
		}
		bStart := clampBin(int((bl - minLow) / binSize))
		bEnd := clampBin(int((bh - minLow) / binSize))
		if bStart == bEnd {
			bins[bStart] += bv
			continue
		}
		barRange := bh - bl
		for b := bStart; b <= bEnd; b++ {
			loEdge := minLow + float64(b)*binSize
			hiEdge := loEdge + binSize
			overlap := math.Min(bh, hiEdge) - math.Max(bl, loEdge)
			if overlap > 0 {
				bins[b] += bv * (overlap / barRange)
			}
		}
	}
	pocIdx := 0
	maxBinVol := bins[0]
	for b := 1; b < numBins; b++ {
		if bins[b] > maxBinVol {
			maxBinVol = bins[b]
			pocIdx = b
		}
	}
	poc = minLow + (float64(pocIdx)+0.5)*binSize

	targetVol := totalVol * vaPct
	loIdx, hiIdx := pocIdx, pocIdx
	cumVol := bins[pocIdx]
	for cumVol < targetVol && (loIdx > 0 || hiIdx < numBins-1) {
		downVol := -1.0
		if loIdx > 0 {
			downVol = bins[loIdx-1]
		}
		upVol := -1.0
		if hiIdx < numBins-1 {
			upVol = bins[hiIdx+1]
		}
		if upVol >= downVol && hiIdx < numBins-1 {
			hiIdx++
			cumVol += bins[hiIdx]
		} else {
			loIdx--
			cumVol += bins[loIdx]
		}
	}
	val = minLow + float64(loIdx)*binSize
	vah = minLow + float64(hiIdx+1)*binSize
	return poc, vah, val
}
