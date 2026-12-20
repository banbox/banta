package banta

import "math"

/*
ALMA Arnaud Legoux Moving Average

period:  window size. Default: 10

sigma: Smoothing value. Default 6.0

distOff: min 0 (smoother), max 1 (more responsive). Default: 0.85
*/
func ALMA(obj *Series, period int, sigma, distOff float64) *Series {
	res := obj.To("_alma", pkey(ikey(period), fkey(sigma), fkey(distOff)))
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		inVal := obj.Get(0)
		if math.IsNaN(inVal) {
			res.Append(math.NaN())
		} else {
			arr := WrapFloatArr(res, period, inVal)
			if len(arr) < period {
				res.Append(math.NaN())
			} else {
				m := distOff * (float64(period) - 1)
				s := float64(period) / sigma
				var windowSum, cumSum = float64(0), float64(0)
				for i := range arr {
					fi := float64(i)
					wei := math.Exp(-(fi - m) * (fi - m) / (2 * s * s))
					windowSum += wei * arr[period-i-1]
					cumSum += wei
				}
				res.Append(windowSum / cumSum)
			}
		}
	}
	return res
}

/*
EMA Exponential Moving Average 指数移动均线

Latest value weight: 2/(n+1)

最近一个权重：2/(n+1)
*/
func EMA(obj *Series, period int) *Series {
	return EMABy(obj, period, 0)
}

/*
EMABy 指数移动均线
最近一个权重：2/(n+1)
initType：0使用SMA初始化，1第一个有效值初始化
*/
func EMABy(obj *Series, period int, initType int) *Series {
	res := obj.To("_ema", period*10+initType)
	alpha := 2.0 / float64(period+1)
	return ewma(obj, res, period, alpha, initType, math.NaN())
}

/*
HMA Hull Moving Average

suggest period: 9
*/
func HMA(obj *Series, period int) *Series {
	maLen := int(math.Floor(math.Sqrt(float64(period))))
	mid := obj.To("_hmamid", period)
	if mid.Cached() {
		return WMA(mid, maLen)
	}
	if !mid.Cached() {
		half := WMA(obj, period/2).Get(0)
		wma := WMA(obj, period).Get(0)
		mid.Append(2*half - wma)
	}
	return WMA(mid, maLen)
}

/*
KAMA Kaufman Adaptive Moving Average

period: 10 fixed: (fast: 2, slow: 30)
*/
func KAMA(obj *Series, period int) *Series {
	return KAMABy(obj, period, 2, 30)
}

/*
KAMABy Kaufman Adaptive Moving Average

period: 10, fast: 2, slow: 30
*/
func KAMABy(obj *Series, period int, fast, slow int) *Series {
	res := obj.To("_kama", pkey(ikey(period), ikey(slow), ikey(fast)))
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		prevRes, ok := res.More.(float64)
		if !ok {
			prevRes = math.NaN()
		}
		effRatio := ER(obj, period).Get(0)

		resVal := math.NaN()
		if !math.IsNaN(effRatio) {
			fastV := 2 / float64(fast+1)
			slowV := 2 / float64(slow+1)
			alpha := math.Pow(effRatio*(fastV-slowV)+slowV, 2)
			curVal := obj.Get(0)
			if math.IsNaN(prevRes) {
				prevRes = obj.Get(1)
			}
			resVal = alpha*curVal + (1-alpha)*prevRes
			res.More = resVal
		}
		res.Append(resVal)
	}
	return res
}

/*
RMA Relative Moving Average 相对移动均线

The difference from EMA is: both the numerator and denominator are reduced by 1
Latest value weight: 1/n

	和EMA区别是：分子分母都减一
	最近一个权重：1/n
*/
func RMA(obj *Series, period int) *Series {
	return RMABy(obj, period, 0, math.NaN())
}

/*
RMABy Relative Moving Average 相对移动均线

The difference from EMA is: both the numerator and denominator are reduced by 1
The most recent weight: 1/n

	和EMA区别是：分子分母都减一
	最近一个权重：1/n

initType: 0 initialize with SMA, 1 initialize with the first valid value

initVal defaults to Nan

initType：0使用SMA初始化，1第一个有效值初始化

initVal 默认Nan
*/
func RMABy(obj *Series, period int, initType int, initVal float64) *Series {
	res := obj.To("_rma", pkey(ikey(period), ikey(initType), fkey(initVal)))
	alpha := 1.0 / float64(period)
	return ewma(obj, res, period, alpha, initType, initVal)
}

/*
VWMA Volume Weighted Moving Average 成交量加权平均价格

sum(price*volume)/sum(volume)

suggest period: 20
*/
func VWMA(price *Series, vol *Series, period int) *Series {
	res := price.To("_vwma", pkey(ikey(vol.ID), ikey(period)))
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		volVal := vol.Get(0)
		cost := price.Get(0) * volVal
		more, _ := res.More.(*moreVWMA)
		if more == nil {
			more = &moreVWMA{}
			res.More = more
			res.DupMore = func(mAny interface{}) interface{} {
				m := mAny.(*moreVWMA)
				return &moreVWMA{m.sumCost, m.sumWei, append([]float64{}, m.costs...), append([]float64{}, m.volumes...)}
			}
		}
		if math.IsNaN(cost) {
			res.Append(math.NaN())
		} else {
			more.sumCost += cost
			more.sumWei += volVal
			more.volumes = append(more.volumes, volVal)
			more.costs = append(more.costs, cost)
			if len(more.volumes) > period {
				more.sumCost -= more.costs[0]
				more.sumWei -= more.volumes[0]
				more.costs = more.costs[1:]
				more.volumes = more.volumes[1:]
			}
			if len(more.volumes) < period {
				res.Append(math.NaN())
			} else {
				res.Append(more.sumCost / more.sumWei)
			}
		}
	}
	return res
}

/*
WMA Weighted Moving Average.

the weighting factors decrease in arithmetic progression.

suggest period: 9
*/
func WMA(obj *Series, period int) *Series {
	res := obj.To("_wma", period)
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		val := obj.Get(0)
		if math.IsNaN(val) {
			res.Append(math.NaN())
		} else {
			more, _ := res.More.(*wmaSta)
			if more == nil {
				more = &wmaSta{}
				res.More = more
				res.DupMore = func(mAny interface{}) interface{} {
					m := mAny.(*wmaSta)
					return &wmaSta{append([]float64{}, m.arr...), m.allSum, m.weiSum}
				}
			}
			more.arr = append(more.arr, val)
			if len(more.arr) > period {
				more.allSum -= more.weiSum
				more.weiSum -= more.arr[0]
				more.arr = more.arr[1:]
			}
			arrNum := len(more.arr)
			more.weiSum += val
			more.allSum += val * float64(arrNum)
			if arrNum < period {
				res.Append(math.NaN())
			} else {
				sumWei := float64(period) * float64(period+1) * 0.5
				res.Append(more.allSum / sumWei)
			}
		}
	}
	return res
}

/*
alpha: update weight for latest value
initType: 0: sma   1: first value
initVal: use this as init val if not nan
*/
func ewma(obj, res *Series, period int, alpha float64, initType int, initVal float64) *Series {
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		prevRes, ok := res.More.(float64)
		if !ok {
			prevRes = math.NaN()
			res.More = prevRes
		}
		inVal := obj.Get(0)
		var resVal float64
		if math.IsNaN(inVal) {
			resVal = inVal
		} else {
			if math.IsNaN(prevRes) {
				if !math.IsNaN(initVal) {
					// 使用给定值作为计算第一个值的前置值
					resVal = alpha*inVal + (1-alpha)*initVal
				} else if initType == 0 {
					// 使用 SMA 作为第一个 EMA 值
					resVal = SMA(obj, period).Get(0)
				} else {
					// 第一个有效值作为第一个 EMA 值
					resVal = inVal
				}
			} else {
				resVal = alpha*inVal + (1-alpha)*prevRes
			}
			// 如果当前计算结果有效，则更新状态
			if !math.IsNaN(resVal) {
				res.More = resVal
			}
		}
		res.Append(resVal)
	}
	return res
}

// DEMA is double exponential moving average: 2*EMA - EMA(EMA).
func DEMA(obj *Series, period int) *Series {
	res := obj.To("_dema", period)
	if !res.Cached() {
		e := EMA(obj, period)
		res.Append(2*e.Get(0) - EMA(e, period).Get(0))
	}
	return res
}

// SMMA is the common generated name for Wilder's smoothed moving average.
func SMMA(obj *Series, period int) *Series { return RMA(obj, period) }

// T3 is Tillson's T3 moving average, using the standard vFactor=.7.
func T3(obj *Series, period int) *Series {
	res := obj.To("_t3", period)
	if !res.Cached() {
		v := 0.7
		e1 := EMA(obj, period)
		e2 := EMA(e1, period)
		e3 := EMA(e2, period)
		e4 := EMA(e3, period)
		e5 := EMA(e4, period)
		e6 := EMA(e5, period)
		c1 := -v * v * v
		c2 := 3*v*v + 3*v*v*v
		c3 := -6*v*v - 3*v - 3*v*v*v
		c4 := 1 + 3*v + v*v*v + 3*v*v
		res.Append(c1*e6.Get(0) + c2*e5.Get(0) + c3*e4.Get(0) + c4*e3.Get(0))
	}
	return res
}

// TEMA is the triple exponential moving average.
func TEMA(obj *Series, period int) *Series {
	e1 := EMA(obj, period)
	e2 := EMA(e1, period)
	e3 := EMA(e2, period)
	return e1.Mul(3).Sub(e2.Mul(3)).Add(e3)
}

// VWAP returns the cumulative volume-weighted typical price for the replay
// segment. Generated strategies use it as a baseline and do not provide a
// rolling period or session-reset signal.
func VWAP(first, second *Series, rest ...*Series) *Series {
	close, volume := first, second
	var high, low *Series
	key := pkey(ikey(volume.ID), 0)
	if len(rest) == 2 {
		high, low, close, volume = first, second, rest[0], rest[1]
		key = pkey(ikey(high.ID), ikey(low.ID), ikey(volume.ID), 1)
	}
	res := close.To("_vwap", key)
	if res.Cached() {
		return res
	}
	state, _ := res.More.(*vwapState)
	if state == nil {
		state = &vwapState{}
		res.More = state
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*vwapState)
			return &vwapState{sumCost: m.sumCost, sumVolume: m.sumVolume}
		}
	}
	h, l, c, v := close.Get(0), close.Get(0), close.Get(0), volume.Get(0)
	if high != nil && low != nil {
		h, l = high.Get(0), low.Get(0)
	}
	if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) {
		res.Append(math.NaN())
		return res
	}
	state.sumCost += ((h + l + c) / 3) * v
	state.sumVolume += v
	if state.sumVolume == 0 {
		res.Append(math.NaN())
	} else {
		res.Append(state.sumCost / state.sumVolume)
	}
	return res
}

func MAMA(obj *Series, fast, slow float64) (*Series, *Series) {
	r := obj.To("_mama", pkey(fkey(fast), fkey(slow)))
	if !r.Cached() {
		if math.IsNaN(fast) || math.IsNaN(slow) {
			r.Append([]float64{math.NaN(), math.NaN()})
		} else {
			p := int(math.Max(1, math.Round((fast+slow)/2)))
			m := EMA(obj, p)
			f := EMA(m, p)
			r.Append([]float64{m.Get(0), f.Get(0)})
		}
	}
	return r, r.Cols[0]
}

// EhlersMAMA computes John Ehlers' MESA Adaptive Moving Average and Following
// Adaptive Moving Average (mama, fama) using Hilbert Transform phase rate to
// adapt alpha in [slowLimit, fastLimit].
func EhlersMAMA(obj *Series, fastLimit, slowLimit float64) (*Series, *Series) {
	k := pkey(fkey(fastLimit), fkey(slowLimit))
	mama := obj.To("_ehlers_mama", k)
	fama := obj.To("_ehlers_fama", k)
	if mama.Cached() {
		return mama, fama
	}
	s, _ := mama.More.(*ehlersMAMAState)
	if s == nil {
		s = &ehlersMAMAState{}
		mama.More = s
		mama.DupMore = func(more interface{}) interface{} {
			cp := *more.(*ehlersMAMAState)
			return &cp
		}
	}
	inVal := obj.Get(0)
	if math.IsNaN(inVal) || fastLimit <= 0 || slowLimit <= 0 || slowLimit > fastLimit || math.IsNaN(fastLimit) || math.IsNaN(slowLimit) {
		mama.Append(math.NaN())
		fama.Append(math.NaN())
		return mama, fama
	}
	s.prices[3] = s.prices[2]
	s.prices[2] = s.prices[1]
	s.prices[1] = s.prices[0]
	s.prices[0] = inVal
	for idx := 6; idx > 0; idx-- {
		s.smooth[idx] = s.smooth[idx-1]
		s.detrender[idx] = s.detrender[idx-1]
		s.q1[idx] = s.q1[idx-1]
		s.i1[idx] = s.i1[idx-1]
	}
	s.validCount++
	if s.validCount == 1 {
		s.prices[1], s.prices[2], s.prices[3] = inVal, inVal, inVal
		s.mama = inVal
		s.fama = inVal
	}
	s.smooth[0] = (4*s.prices[0] + 3*s.prices[1] + 2*s.prices[2] + s.prices[3]) / 10.0
	if s.validCount == 1 {
		for idx := 1; idx < 7; idx++ {
			s.smooth[idx] = s.smooth[0]
		}
	}

	adj := 0.075*s.prevPeriod + 0.54
	s.detrender[0] = (0.0962*s.smooth[0] + 0.5769*s.smooth[2] - 0.5769*s.smooth[4] - 0.0962*s.smooth[6]) * adj
	s.q1[0] = (0.0962*s.detrender[0] + 0.5769*s.detrender[2] - 0.5769*s.detrender[4] - 0.0962*s.detrender[6]) * adj
	s.i1[0] = s.detrender[3]

	jI := (0.0962*s.i1[0] + 0.5769*s.i1[2] - 0.5769*s.i1[4] - 0.0962*s.i1[6]) * adj
	jQ := (0.0962*s.q1[0] + 0.5769*s.q1[2] - 0.5769*s.q1[4] - 0.0962*s.q1[6]) * adj

	i2 := 0.2*(s.i1[0]-jQ) + 0.8*s.prevI2
	q2 := 0.2*(s.q1[0]+jI) + 0.8*s.prevQ2

	re := 0.2*(i2*s.prevI2+q2*s.prevQ2) + 0.8*s.prevRe
	im := 0.2*(i2*s.prevQ2-q2*s.prevI2) + 0.8*s.prevIm
	s.prevI2 = i2
	s.prevQ2 = q2
	s.prevRe = re
	s.prevIm = im

	period := s.prevPeriod
	if im != 0 && re != 0 {
		period = 2 * math.Pi / math.Atan(im/re)
	}
	if s.prevPeriod > 0 {
		if period > 1.5*s.prevPeriod {
			period = 1.5 * s.prevPeriod
		}
		if period < 0.67*s.prevPeriod {
			period = 0.67 * s.prevPeriod
		}
	}
	if period < 6 {
		period = 6
	}
	if period > 50 {
		period = 50
	}
	period = 0.2*period + 0.8*s.prevPeriod
	s.prevPeriod = period
	s.smoothPeriod = 0.33*period + 0.67*s.smoothPeriod

	phase := s.prevPhase
	if s.i1[0] != 0 {
		phase = math.Atan(s.q1[0]/s.i1[0]) * 180.0 / math.Pi
	}
	deltaPhase := s.prevPhase - phase
	if deltaPhase < 1 {
		deltaPhase = 1
	}
	s.prevPhase = phase

	if s.validCount <= 6 {
		s.mama = inVal
		s.fama = inVal
		mama.Append(math.NaN())
		fama.Append(math.NaN())
		return mama, fama
	}

	alpha := fastLimit / deltaPhase
	if alpha < slowLimit {
		alpha = slowLimit
	}
	if alpha > fastLimit {
		alpha = fastLimit
	}
	s.mama = alpha*inVal + (1-alpha)*s.mama
	s.fama = 0.5*alpha*s.mama + (1-0.5*alpha)*s.fama
	mama.Append(s.mama)
	fama.Append(s.fama)
	return mama, fama
}

func SMA(obj *Series, period int) *Series {
	res := obj.To("_sma", period)
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		midObj := Sum(obj, period)
		if period > 0 {
			res.Append(midObj.Get(0) / float64(period))
		} else {
			res.Append(math.NaN())
		}
	}
	return res
}

func SSF(obj *Series, period int) *Series {
	r := obj.To("_ssf", period)
	if r.Cached() {
		return r
	}
	if period < 1 {
		r.Append(math.NaN())
		return r
	}
	s, _ := r.More.(*ssfState)
	if s == nil {
		s = &ssfState{prevIn: math.NaN(), p: math.NaN(), pp: math.NaN()}
		r.More = s
		r.DupMore = func(more interface{}) interface{} {
			cp := *more.(*ssfState)
			return &cp
		}
	}
	v := obj.Get(0)
	if math.IsNaN(v) {
		r.Append(math.NaN())
		return r
	}
	s.validCount++
	if s.validCount < period {
		s.prevIn = v
		r.Append(math.NaN())
		return r
	}
	if s.validCount == period {
		s.prevIn = v
		s.p = v
		r.Append(v)
		return r
	}
	a := math.Exp(-1.4142135623730951 * math.Pi / float64(period))
	b := 2 * a * math.Cos(1.4142135623730951*math.Pi/float64(period))
	c2, c3 := b, -a*a
	c1 := 1 - c2 - c3
	pp := s.pp
	if math.IsNaN(pp) {
		pp = s.p
	}
	out := c1*(v+s.prevIn)/2 + c2*s.p + c3*pp
	s.pp = s.p
	s.p = out
	s.prevIn = v
	r.Append(out)
	return r
}

func SWMA(obj *Series) *Series {
	res := obj.To("_swma", 0)
	if !res.Cached() {
		if len(obj.Data) < 4 {
			res.Append(math.NaN())
		} else {
			res.Append((obj.Get(0) + 2*obj.Get(1) + 2*obj.Get(2) + obj.Get(3)) / 6)
		}
	}
	return res
}

func Sum(obj *Series, period int) *Series {
	res := obj.To("_sum", period)
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		sta, _ := res.More.(*sumState)
		if sta == nil {
			sta = &sumState{}
			res.More = sta
			res.DupMore = func(more interface{}) interface{} {
				s := more.(*sumState)
				return &sumState{s.sumVal, append([]float64{}, s.arr...)}
			}
		}
		curVal := obj.Get(0)
		if !math.IsNaN(curVal) {
			// 跳过nan
			sta.sumVal += curVal
			sta.arr = append(sta.arr, curVal)
			if len(sta.arr) > period {
				sta.sumVal -= sta.arr[0]
				sta.arr = sta.arr[1:]
			}
			if len(sta.arr) >= period {
				res.Append(sta.sumVal)
				return res
			}
		}
		res.Append(math.NaN())
	}
	return res
}

func TRIMA(obj *Series, period int) *Series {
	first := (period + 1) / 2
	second := period/2 + 1
	return SMA(SMA(obj, first), second)
}

func VIDYA(obj *Series, period int) *Series {
	r := obj.To("_vidya", period)
	if r.Cached() {
		return r
	}
	if period < 1 {
		r.Append(math.NaN())
		return r
	}
	s, _ := r.More.(*vidyaState)
	if s == nil {
		s = &vidyaState{
			diffs:   make([]float64, 0, period),
			prevIn:  math.NaN(),
			prevOut: math.NaN(),
		}
		r.More = s
		r.DupMore = func(more interface{}) interface{} {
			m := more.(*vidyaState)
			return &vidyaState{
				diffs:      append([]float64(nil), m.diffs...),
				prevIn:     m.prevIn,
				prevOut:    m.prevOut,
				initSum:    m.initSum,
				validCount: m.validCount,
			}
		}
	}
	v := obj.Get(0)
	if math.IsNaN(v) {
		r.Append(math.NaN())
		return r
	}
	if s.validCount > 0 {
		d := v - s.prevIn
		if len(s.diffs) < period {
			s.diffs = append(s.diffs, d)
		} else {
			copy(s.diffs, s.diffs[1:])
			s.diffs[period-1] = d
		}
	}
	s.prevIn = v
	s.validCount++
	if s.validCount < period {
		s.initSum += v
		r.Append(math.NaN())
		return r
	}
	if s.validCount == period {
		s.initSum += v
		s.prevOut = s.initSum / float64(period)
		r.Append(s.prevOut)
		return r
	}
	gain, loss := 0.0, 0.0
	for _, d := range s.diffs {
		if d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	cmo := 0.0
	if gain+loss != 0 {
		cmo = math.Abs((gain - loss) / (gain + loss))
	}
	alpha := 2.0 / float64(period+1)
	s.prevOut = s.prevOut + alpha*cmo*(v-s.prevOut)
	r.Append(s.prevOut)
	return r
}

func ZLMA(obj *Series, period int) *Series {
	lag := (period - 1) / 2
	adj := obj.Add(obj.Sub(obj.Back(lag)))
	return EMA(adj, period)
}

/*
ER Efficiency Ratio / Trend to Noise Ratio

suggest period: 8
*/
func ER(obj *Series, period int) *Series {
	res := obj.To("_tnr", period)
	if res.Cached() {
		return res
	}
	if !res.Cached() {
		sta, _ := res.More.(*tnrState)
		if sta == nil {
			sta = &tnrState{
				prevIn: math.NaN(),
			}
			res.More = sta
			res.DupMore = func(more interface{}) interface{} {
				m := more.(*tnrState)
				return &tnrState{append([]float64{}, m.arr...), m.sumVal, m.prevIn, append([]float64{}, m.arrIn...)}
			}
		}
		inVal := obj.Get(0)
		curVal := math.Abs(inVal - sta.prevIn)
		if !math.IsNaN(inVal) {
			sta.prevIn = inVal
			sta.arrIn = append(sta.arrIn, inVal)
		}
		var resVal = math.NaN()
		if math.IsNaN(curVal) {
			res.Append(resVal)
		} else {
			sta.sumVal += curVal
			if len(sta.arr) < period {
				sta.arr = append(sta.arr, curVal)
			} else {
				sta.sumVal -= sta.arr[0]
				sta.arr = append(sta.arr[1:], curVal)
			}
			if len(sta.arrIn) > period {
				periodVal := sta.arrIn[0]
				sta.arrIn = sta.arrIn[1:]
				if sta.sumVal > 0 {
					diffVal := math.Abs(inVal - periodVal)
					resVal = diffVal / sta.sumVal
				}
			}
			res.Append(resVal)
		}
	}
	return res
}
