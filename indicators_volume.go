package banta

import "github.com/banbox/banta/tav"
import "math"

/*
CMF Chaikin Money Flow

https://www.tradingview.com/scripts/chaikinmoneyflow/?solution=43000501974

suggest period: 20
*/
func CMF(env *BarEnv, period int) *Series {
	return CMFHLCV(env.High, env.Low, env.Close, env.Volume, period)
}

// CMFHLCV computes Chaikin Money Flow directly from high, low, close, and volume Series.
func CMFHLCV(high, low, close, volume *Series, period int) *Series {
	res := close.To("_cmf", pkey(ikey(high.ID), ikey(low.ID), ikey(volume.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if period <= 0 {
		res.Append(math.NaN())
		return res
	}
	multiplier, vol := moneyFlowVolHLCV(high, low, close, volume)
	mfVolume := multiplier * vol

	sta, _ := res.More.(*cmfState)
	if sta == nil {
		sta = &cmfState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*cmfState)
			return &cmfState{append([]float64{}, m.mfSum...), append([]float64{}, m.volSum...), m.sumMfVal, m.sumVol}
		}
	}

	var resVal = math.NaN()
	if !math.IsNaN(mfVolume) && !math.IsNaN(vol) && vol > 0 {
		sta.sumMfVal += mfVolume
		sta.sumVol += vol

		if len(sta.mfSum) < period {
			sta.mfSum = append(sta.mfSum, mfVolume)
			sta.volSum = append(sta.volSum, vol)
			if len(sta.mfSum) == period && sta.sumVol > 0 {
				resVal = sta.sumMfVal / sta.sumVol
			}
		} else {
			sta.sumMfVal -= sta.mfSum[0]
			sta.mfSum = append(sta.mfSum[1:], mfVolume)

			sta.sumVol -= sta.volSum[0]
			sta.volSum = append(sta.volSum[1:], vol)
			if sta.sumVol > 0 {
				resVal = sta.sumMfVal / sta.sumVol
			}
		}
	}
	res.Append(resVal)
	return res
}

/*
ChaikinOsc Chaikin Oscillator

https://www.tradingview.com/support/solutions/43000501979-chaikin-oscillator/

short: 3, long: 10
*/
func ChaikinOsc(env *BarEnv, shortLen int, longLen int) *Series {
	res := env.Close.To("_chaikinosc", pkey(ikey(env.High.ID), ikey(env.Low.ID), ikey(env.Volume.ID), ikey(shortLen*1000+longLen)))
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		adl := ADL(env)

		shortEma := EMA(adl, shortLen)
		longEma := EMA(adl, longLen)

		oscValue := shortEma.Get(0) - longEma.Get(0)
		res.Append(oscValue)
	}
	return res
}

// ADL Accumulation/Distribution Line
func ADL(env *BarEnv) *Series {
	return ADLHLCV(env.High, env.Low, env.Close, env.Volume)
}

// ADLHLCV computes the cumulative Accumulation/Distribution Line from OHLCV Series.
func ADLHLCV(high, low, close, volume *Series) *Series {
	adl := close.To("_adl", pkey(ikey(high.ID), ikey(low.ID), ikey(volume.ID)))
	if adl.Cached() {
		return adl
	}
	sta, _ := adl.More.(*adlState)
	if sta == nil {
		sta = &adlState{}
		adl.More = sta
		adl.DupMore = func(more interface{}) interface{} {
			m := *more.(*adlState)
			return &m
		}
	}
	multiplier, vol := moneyFlowVolHLCV(high, low, close, volume)
	if math.IsNaN(multiplier) || math.IsNaN(vol) {
		adl.Append(math.NaN())
		return adl
	}
	sta.cum += multiplier * vol
	adl.Append(sta.cum)
	return adl
}

// ADOSC is the Chaikin/Accumulation-Distribution oscillator. It returns
// EMA(ADL, fast) - EMA(ADL, slow), with fast and slow periods in bars.
func ADOSC(env *BarEnv, fast, slow int) *Series {
	key := pkey(ikey(env.High.ID), ikey(env.Low.ID), ikey(env.Volume.ID), ikey(fast*100000+slow))
	res := env.Close.To("_adosc", key)
	if res.Cached() {
		return res
	}
	if fast < 1 || slow < 1 {
		res.Append(math.NaN())
		return res
	}
	type state struct {
		adl                  []float64
		cum                  float64
		fast, slow           float64
		fastReady, slowReady bool
	}
	s, _ := res.More.(*state)
	if s == nil {
		s = &state{}
		res.More = s
		res.DupMore = func(v interface{}) interface{} {
			x := v.(*state)
			return &state{adl: append([]float64(nil), x.adl...), cum: x.cum, fast: x.fast, slow: x.slow, fastReady: x.fastReady, slowReady: x.slowReady}
		}
	}
	mult, vol := moneyFlowVol(env)
	s.cum += mult * vol
	s.adl = append(s.adl, s.cum)
	update := func(period int, previous *float64, ready *bool) float64 {
		if !*ready {
			*previous = s.adl[0]
			*ready = true
			return *previous
		}
		alpha := 2.0 / float64(period+1)
		*previous = alpha*s.adl[len(s.adl)-1] + (1-alpha)*(*previous)
		return *previous
	}
	f, sl := update(fast, &s.fast, &s.fastReady), update(slow, &s.slow, &s.slowReady)
	if len(s.adl) < slow || math.IsNaN(f) || math.IsNaN(sl) {
		res.Append(math.NaN())
	} else {
		res.Append(f - sl)
	}
	return res
}

// EFI is Elder's Force Index. It is EMA(period) of volume multiplied by the
// close-to-close change. The first bar has no change and is undefined.
func EFI(env *BarEnv, period int) *Series {
	return EFICV(env.Close, env.Volume, period)
}

// EFICV computes Elder's Force Index directly from close and volume Series.
func EFICV(close, volume *Series, period int) *Series {
	key := pkey(ikey(volume.ID), ikey(period))
	res := close.To("_efi", key)
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	force := close.To("_efi_force", key)
	if !force.Cached() {
		prev := close.Get(1)
		cur := close.Get(0)
		vol := volume.Get(0)
		if math.IsNaN(prev) || math.IsNaN(cur) || math.IsNaN(vol) {
			force.Append(math.NaN())
		} else {
			force.Append((cur - prev) * vol)
		}
	}
	res.Append(EMA(force, period).Get(0))
	return res
}

// OBV is On Balance Volume (TA-Lib OBV).
func OBV(close, volume *Series) *Series {
	res := close.To("_obv", volume.ID)
	if !res.Cached() {
		prev := close.Get(1)
		v := volume.Get(0)
		if res.Len() == 0 {
			res.Append(v)
		} else if close.Get(0) > prev {
			res.Append(res.Get(0) + v)
		} else if close.Get(0) < prev {
			res.Append(res.Get(0) - v)
		} else {
			res.Append(res.Get(0))
		}
	}
	return res
}

func VPCI(close, volume *Series, period int) *Series {
	r := close.To("_vpci", pkey(ikey(volume.ID), ikey(period)))
	if !r.Cached() {
		r.Append(last(tav.VPCI(hist(close), hist(volume), period)))
	}
	return r
}

// StandardVPCI computes Buff Dormeier's Volume Price Confirmation Indicator:
// VPC * VPR * VM over shortPeriod and longPeriod.
func StandardVPCI(close, volume *Series, shortPeriod, longPeriod int) *Series {
	res := close.To("_std_vpci", pkey(ikey(volume.ID), ikey(shortPeriod), ikey(longPeriod)))
	if res.Cached() {
		return res
	}
	if shortPeriod < 1 || longPeriod < 1 {
		res.Append(math.NaN())
		return res
	}
	s, _ := res.More.(*stdVPCIState)
	if s == nil {
		s = &stdVPCIState{}
		res.More = s
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*stdVPCIState)
			return &stdVPCIState{
				closes:     append([]float64(nil), m.closes...),
				vols:       append([]float64(nil), m.vols...),
				sumShortC:  m.sumShortC,
				sumShortV:  m.sumShortV,
				sumShortCV: m.sumShortCV,
				sumLongC:   m.sumLongC,
				sumLongV:   m.sumLongV,
				sumLongCV:  m.sumLongCV,
			}
		}
	}
	c, v := close.Get(0), volume.Get(0)
	if math.IsNaN(c) || math.IsNaN(v) {
		res.Append(math.NaN())
		return res
	}
	maxP := max(shortPeriod, longPeriod)
	if len(s.closes) >= shortPeriod {
		idx := len(s.closes) - shortPeriod
		oc, ov := s.closes[idx], s.vols[idx]
		s.sumShortC -= oc
		s.sumShortV -= ov
		s.sumShortCV -= oc * ov
	}
	if len(s.closes) >= longPeriod {
		idx := len(s.closes) - longPeriod
		oc, ov := s.closes[idx], s.vols[idx]
		s.sumLongC -= oc
		s.sumLongV -= ov
		s.sumLongCV -= oc * ov
	}
	s.closes = append(s.closes, c)
	s.vols = append(s.vols, v)
	if len(s.closes) > maxP {
		s.closes = s.closes[1:]
		s.vols = s.vols[1:]
	}
	cv := c * v
	s.sumShortC += c
	s.sumShortV += v
	s.sumShortCV += cv
	s.sumLongC += c
	s.sumLongV += v
	s.sumLongCV += cv

	if len(s.closes) < maxP || s.sumShortV == 0 || s.sumLongV == 0 || s.sumShortC == 0 {
		res.Append(math.NaN())
		return res
	}
	shortF := float64(shortPeriod)
	longF := float64(longPeriod)
	vpc := (s.sumLongCV / s.sumLongV) - (s.sumLongC / longF)
	vpr := (s.sumShortCV / s.sumShortV) / (s.sumShortC / shortF)
	vm := (s.sumShortV / shortF) / (s.sumLongV / longF)
	res.Append(vpc * vpr * vm)
	return res
}

func moneyFlowVol(env *BarEnv) (float64, float64) {
	return moneyFlowVolHLCV(env.High, env.Low, env.Close, env.Volume)
}

func moneyFlowVolHLCV(high, low, close, volume *Series) (float64, float64) {
	c := close.Get(0)
	h := high.Get(0)
	l := low.Get(0)
	v := volume.Get(0)
	if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) {
		return math.NaN(), math.NaN()
	}
	var multiplier float64
	if h > l {
		multiplier = ((c - l) - (h - c)) / (h - l)
	}
	return multiplier, v
}

/*
MFI Money Flow Index

https://corporatefinanceinstitute.com/resources/career-map/sell-side/capital-markets/money-flow-index/

suggest period: 14
*/
func MFI(e *BarEnv, period int) *Series {
	return MFIHLCV(e.High, e.Low, e.Close, e.Volume, period)
}

// MFIHLCV computes Money Flow Index directly from high, low, close, and volume Series.
func MFIHLCV(high, low, close, volume *Series, period int) *Series {
	res := close.To("_mfi", pkey(ikey(high.ID), ikey(low.ID), ikey(volume.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if period <= 0 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*mfiState)
	if sta == nil {
		sta = &mfiState{sumNeg: math.NaN(), sumPos: math.NaN(), prev: math.NaN()}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*mfiState)
			return &mfiState{append([]float64{}, m.posArr...), append([]float64{}, m.negArr...), m.sumPos, m.sumNeg, m.prev}
		}
	}
	price0 := (high.Get(0) + low.Get(0) + close.Get(0)) / 3
	if math.IsNaN(price0) {
		res.Append(math.NaN())
		return res
	}
	moneyFlow := price0 * volume.Get(0)
	posFlow, negFlow := float64(0), float64(0)
	if price0 > sta.prev {
		posFlow = moneyFlow
	} else if price0 < sta.prev {
		negFlow = moneyFlow
	}
	sta.prev = price0
	if math.IsNaN(moneyFlow) {
		res.Append(math.NaN())
		return res
	}
	var resVal = math.NaN()
	if math.IsNaN(sta.sumPos) || math.IsNaN(sta.sumNeg) {
		sta.posArr = []float64{posFlow}
		sta.negArr = []float64{negFlow}
		sta.sumPos = posFlow
		sta.sumNeg = negFlow
	} else {
		sta.sumPos += posFlow
		sta.sumNeg += negFlow
		sta.posArr = append(sta.posArr, posFlow)
		sta.negArr = append(sta.negArr, negFlow)
		if len(sta.posArr) >= period {
			if len(sta.posArr) > period {
				sta.sumPos -= sta.posArr[0]
				sta.sumNeg -= sta.negArr[0]
				sta.posArr = sta.posArr[1:]
				sta.negArr = sta.negArr[1:]
			}
			if sta.sumNeg > 0 {
				moneyFlowRatio := sta.sumPos / sta.sumNeg
				resVal = 100 - (100 / (1 + moneyFlowRatio))
			}
		}
	}
	res.Append(resVal)
	return res
}
