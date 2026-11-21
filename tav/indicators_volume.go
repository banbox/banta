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
