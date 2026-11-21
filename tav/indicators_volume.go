package tav

import "math"

// ADOSC is the Chaikin/Accumulation-Distribution oscillator.
func ADOSC(high, low, close, volume []float64, fast, slow int) []float64 {
	r := make([]float64, len(close))
	if fast < 1 || slow < 1 {
		for i := range r {
			r[i] = math.NaN()
		}
		return r
	}
	adl := make([]float64, len(close))
	var total float64
	for i := range close {
		mf := 0.0
		if high[i] > low[i] {
			mf = ((close[i] - low[i]) - (high[i] - close[i])) / (high[i] - low[i])
		}
		total += mf * volume[i]
		adl[i] = total
	}
	// TA-Lib ADOSC seeds both EMA streams with the first ADL value, unlike
	// Banta's public EMA which uses an initial SMA.
	f := EMABy(adl, fast, 1)
	s := EMABy(adl, slow, 1)
	for i := range r {
		if i+1 < slow {
			r[i] = math.NaN()
		} else {
			r[i] = f[i] - s[i]
		}
	}
	return r
}

// CMF Chaikin Money Flow
// period: 20
func CMF(high, low, close, volume []float64, period int) []float64 {
	n := len(close)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if period <= 0 || n < period || len(high) < n || len(low) < n || len(volume) < n {
		return res
	}

	mfBuf := make([]float64, 0, period)
	volBuf := make([]float64, 0, period)
	var mfvSum, volSum float64

	for i := 0; i < n; i++ {
		h, l, c, vol := high[i], low[i], close[i], volume[i]
		if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(vol) || vol <= 0 {
			continue
		}
		var multiplier float64
		if h > l {
			multiplier = ((c - l) - (h - c)) / (h - l)
		}
		mfvVal := multiplier * vol

		mfvSum += mfvVal
		volSum += vol
		if len(mfBuf) < period {
			mfBuf = append(mfBuf, mfvVal)
			volBuf = append(volBuf, vol)
			if len(mfBuf) == period && volSum > 0 {
				res[i] = mfvSum / volSum
			}
		} else {
			mfvSum -= mfBuf[0]
			volSum -= volBuf[0]
			copy(mfBuf, mfBuf[1:])
			copy(volBuf, volBuf[1:])
			mfBuf[period-1] = mfvVal
			volBuf[period-1] = vol
			if volSum > 0 {
				res[i] = mfvSum / volSum
			}
		}
	}
	return res
}

// CMFHLCV is an alias for CMF matching the stateful Series helper name.
func CMFHLCV(high, low, close, volume []float64, period int) []float64 {
	return CMF(high, low, close, volume, period)
}

// ADL computes the cumulative Accumulation/Distribution Line, skipping isolated NaNs.
func ADL(high, low, close, volume []float64) []float64 {
	n := len(close)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if n == 0 || len(high) < n || len(low) < n || len(volume) < n {
		return res
	}
	var cum float64
	for i := 0; i < n; i++ {
		h, l, c, v := high[i], low[i], close[i], volume[i]
		if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) {
			continue
		}
		var multiplier float64
		if h > l {
			multiplier = ((c - l) - (h - c)) / (h - l)
		}
		cum += multiplier * v
		res[i] = cum
	}
	return res
}

// ADLHLCV is an alias for ADL matching the stateful Series helper name.
func ADLHLCV(high, low, close, volume []float64) []float64 {
	return ADL(high, low, close, volume)
}

// EFI is EMA(period) of volume multiplied by the close-to-close change.
func EFI(close, volume []float64, period int) []float64 {
	r := make([]float64, len(close))
	force := make([]float64, len(close))
	for i := range r {
		r[i], force[i] = math.NaN(), math.NaN()
	}
	if len(volume) < len(close) {
		return r
	}
	for i := 1; i < len(close); i++ {
		if !math.IsNaN(close[i]) && !math.IsNaN(close[i-1]) && !math.IsNaN(volume[i]) {
			force[i] = (close[i] - close[i-1]) * volume[i]
		}
	}
	if period < 1 {
		return r
	}
	return EMA(force, period)
}

// EFICV is an alias for EFI matching the stateful Series helper name.
func EFICV(close, volume []float64, period int) []float64 {
	return EFI(close, volume, period)
}

// OBV computes On Balance Volume.
func OBV(close, volume []float64) []float64 {
	r := make([]float64, len(close))
	if len(close) == 0 {
		return r
	}
	r[0] = volume[0]
	for i := 1; i < len(close); i++ {
		r[i] = r[i-1]
		if close[i] > close[i-1] {
			r[i] += volume[i]
		} else if close[i] < close[i-1] {
			r[i] -= volume[i]
		}
	}
	return r
}

func VPCI(close, volume []float64, period int) []float64 {
	v := VWMA(close, volume, period)
	s := SMA(close, period)
	o := make([]float64, len(close))
	for i := range o {
		o[i] = math.NaN()
		if !math.IsNaN(v[i]) && !math.IsNaN(s[i]) {
			o[i] = v[i] - s[i]
		}
	}
	return o
}

// StandardVPCI computes Buff Dormeier's Volume Price Confirmation Indicator:
// VPC * VPR * VM over shortPeriod and longPeriod.
func StandardVPCI(close, volume []float64, shortPeriod, longPeriod int) []float64 {
	n := len(close)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if shortPeriod < 1 || longPeriod < 1 || n == 0 || len(volume) < n {
		return out
	}
	maxP := max(shortPeriod, longPeriod)
	closes := make([]float64, 0, maxP+1)
	vols := make([]float64, 0, maxP+1)
	var sumShortC, sumShortV, sumShortCV float64
	var sumLongC, sumLongV, sumLongCV float64
	shortF := float64(shortPeriod)
	longF := float64(longPeriod)

	for i := 0; i < n; i++ {
		c, v := close[i], volume[i]
		if math.IsNaN(c) || math.IsNaN(v) {
			continue
		}
		if len(closes) >= shortPeriod {
			idx := len(closes) - shortPeriod
			oc, ov := closes[idx], vols[idx]
			sumShortC -= oc
			sumShortV -= ov
			sumShortCV -= oc * ov
		}
		if len(closes) >= longPeriod {
			idx := len(closes) - longPeriod
			oc, ov := closes[idx], vols[idx]
			sumLongC -= oc
			sumLongV -= ov
			sumLongCV -= oc * ov
		}
		closes = append(closes, c)
		vols = append(vols, v)
		if len(closes) > maxP {
			closes = closes[1:]
			vols = vols[1:]
		}
		cv := c * v
		sumShortC += c
		sumShortV += v
		sumShortCV += cv
		sumLongC += c
		sumLongV += v
		sumLongCV += cv

		if len(closes) < maxP || sumShortV == 0 || sumLongV == 0 || sumShortC == 0 {
			continue
		}
		vpc := (sumLongCV / sumLongV) - (sumLongC / longF)
		vpr := (sumShortCV / sumShortV) / (sumShortC / shortF)
		vm := (sumShortV / shortF) / (sumLongV / longF)
		out[i] = vpc * vpr * vm
	}
	return out
}

// MFI 资金流量指数 - 并行计算版本
func MFI(high, low, close, volume []float64, period int) []float64 {
	n := len(close)
	res := make([]float64, n)
	if period <= 0 || n == 0 || len(high) < n || len(low) < n || len(volume) < n {
		for i := range res {
			res[i] = math.NaN()
		}
		return res
	}

	// 计算正负资金流量
	posArr := make([]float64, 0, n)
	negArr := make([]float64, 0, n)

	// 计算滑动窗口的正负资金流量总和
	var sumPos, sumNeg float64

	prevPrice := math.NaN()
	for i := 0; i < n; i++ {
		cPrice := (high[i] + low[i] + close[i]) / 3.0
		if math.IsNaN(cPrice) {
			res[i] = math.NaN()
			continue
		}
		moneyFlow := cPrice * volume[i]
		var posFlow, negFlow float64
		if cPrice > prevPrice {
			posFlow = moneyFlow
		} else if cPrice < prevPrice {
			negFlow = moneyFlow
		}
		prevPrice = cPrice
		if math.IsNaN(moneyFlow) {
			res[i] = math.NaN()
			continue
		}
		posArr = append(posArr, posFlow)
		negArr = append(negArr, negFlow)
		sumPos += posFlow
		sumNeg += negFlow
		if len(posArr) >= period {
			if len(posArr) > period {
				// 滑动窗口：减去最旧的值
				sumPos -= posArr[0]
				sumNeg -= negArr[0]
				posArr = posArr[1:]
				negArr = negArr[1:]
			}
			// 计算MFI值
			if sumNeg > 0 {
				moneyFlowRatio := sumPos / sumNeg
				res[i] = 100 - (100 / (1 + moneyFlowRatio))
			} else {
				res[i] = math.NaN()
			}
		} else {
			res[i] = math.NaN()
		}
	}
	return res
}

// MFIHLCV is an alias for MFI matching the stateful Series helper name.
func MFIHLCV(high, low, close, volume []float64, period int) []float64 {
	return MFI(high, low, close, volume, period)
}

const sessionDayMS int64 = 86_400_000

func sessionBucketUTC(ms int64, anchorMinutesUTC int) int64 {
	diff := ms - int64(anchorMinutesUTC)*60_000
	if diff >= 0 {
		return diff / sessionDayMS
	}
	return (diff - sessionDayMS + 1) / sessionDayMS
}

// VolumeDelta computes single-bar net taker buy volume: 2*buyVolume - volume.
// Outputs NaN where either input is NaN.
func VolumeDelta(volume, buyVolume []float64) []float64 {
	n := len(volume)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if n == 0 || len(buyVolume) < n {
		return res
	}
	for i := 0; i < n; i++ {
		v, bv := volume[i], buyVolume[i]
		if math.IsNaN(v) || math.IsNaN(bv) {
			continue
		}
		res[i] = 2*bv - v
	}
	return res
}

// CVD computes Cumulative Volume Delta from the first valid observation,
// skipping isolated NaN bars without poisoning subsequent cumulative values.
func CVD(volume, buyVolume []float64) []float64 {
	n := len(volume)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if n == 0 || len(buyVolume) < n {
		return res
	}
	var cum float64
	for i := 0; i < n; i++ {
		v, bv := volume[i], buyVolume[i]
		if math.IsNaN(v) || math.IsNaN(bv) {
			continue
		}
		cum += 2*bv - v
		res[i] = cum
	}
	return res
}

// RollingCVD computes the rolling sum of VolumeDelta (2*buyVolume - volume)
// over the past period valid observations.
func RollingCVD(volume, buyVolume []float64, period int) []float64 {
	n := len(volume)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if period <= 0 || n == 0 || len(buyVolume) < n {
		return res
	}
	deltas := make([]float64, 0, period+1)
	var sum float64
	for i := 0; i < n; i++ {
		v, bv := volume[i], buyVolume[i]
		if math.IsNaN(v) || math.IsNaN(bv) {
			continue
		}
		delta := 2*bv - v
		sum += delta
		deltas = append(deltas, delta)
		if len(deltas) > period {
			sum -= deltas[0]
			deltas = deltas[1:]
		}
		if len(deltas) >= period {
			res[i] = sum
		}
	}
	return res
}

// SessionCVD computes intraday/session Cumulative Volume Delta anchored to a
// daily UTC minute offset (e.g. 0 for 00:00 UTC, 480 for 08:00 UTC, 810 for
// 13:30 UTC), resetting whenever floor((times[i] - anchorMinutesUTC*60000) / 86400000) changes.
func SessionCVD(times []int64, volume, buyVolume []float64, anchorMinutesUTC int) []float64 {
	n := len(volume)
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if n == 0 || len(times) < n || len(buyVolume) < n {
		return res
	}
	var (
		cum        float64
		curBucket  int64
		hasSession bool
	)
	for i := 0; i < n; i++ {
		b := sessionBucketUTC(times[i], anchorMinutesUTC)
		if !hasSession || b != curBucket {
			curBucket = b
			hasSession = true
			cum = 0
		}
		v, bv := volume[i], buyVolume[i]
		if math.IsNaN(v) || math.IsNaN(bv) {
			continue
		}
		cum += 2*bv - v
		res[i] = cum
	}
	return res
}

// TakerBuyRatio computes the taker buy volume ratio in [0, 1].
// When period <= 1, it returns buyVolume[i] / volume[i] (or NaN when volume[i] <= 0).
// When period > 1, it returns sum(buyVolume) / sum(volume) over the past period
// valid observations (or NaN during warmup or when window sum(volume) <= 0).
func TakerBuyRatio(volume, buyVolume []float64, period int) []float64 {
	return rollingRatioVec(buyVolume, volume, len(volume), period)
}

// AvgTradeQuote computes average quote notional per trade:
// quote[i] / tradeNum[i] when period <= 1, or sum(quote) / sum(tradeNum) over
// the past period valid observations when period > 1 (outputs NaN when tradeNum <= 0).
func AvgTradeQuote(quote, tradeNum []float64, period int) []float64 {
	return rollingRatioVec(quote, tradeNum, len(quote), period)
}

// AvgTradeSize computes average volume (or notional) per trade:
// volume[i] / tradeNum[i] when period <= 1, or sum(volume) / sum(tradeNum) over
// the past period valid observations when period > 1 (outputs NaN when tradeNum <= 0).
func AvgTradeSize(volume, tradeNum []float64, period int) []float64 {
	return rollingRatioVec(volume, tradeNum, len(volume), period)
}

func rollingRatioVec(nums, dens []float64, n, period int) []float64 {
	res := make([]float64, n)
	for i := range res {
		res[i] = math.NaN()
	}
	if n == 0 || len(nums) < n || len(dens) < n {
		return res
	}
	if period <= 1 {
		for i := 0; i < n; i++ {
			num, den := nums[i], dens[i]
			if math.IsNaN(num) || math.IsNaN(den) || num < 0 || den <= 0 {
				continue
			}
			res[i] = num / den
		}
		return res
	}
	numBuf := make([]float64, 0, period+1)
	denBuf := make([]float64, 0, period+1)
	var sumNum, sumDen float64
	var posDenCount int
	for i := 0; i < n; i++ {
		num, den := nums[i], dens[i]
		if math.IsNaN(num) || math.IsNaN(den) || num < 0 || den < 0 {
			continue
		}
		if len(denBuf) >= period {
			oldNum := numBuf[0]
			oldDen := denBuf[0]
			sumNum -= oldNum
			sumDen -= oldDen
			if oldDen > 0 {
				posDenCount--
			}
			numBuf = numBuf[1:]
			denBuf = denBuf[1:]
		}
		numBuf = append(numBuf, num)
		denBuf = append(denBuf, den)
		sumNum += num
		sumDen += den
		if den > 0 {
			posDenCount++
		}
		if posDenCount == 0 {
			sumDen = 0
			sumNum = 0
			for _, v := range numBuf {
				sumNum += v
			}
		}
		if len(denBuf) >= period && posDenCount > 0 && sumDen > 0 {
			res[i] = sumNum / sumDen
		}
	}
	return res
}
