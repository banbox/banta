package tav

import "math"

// ALMA Arnaud Legoux Moving Average
/*
period:  window size.
sigma:   Smoothing value.
distOff: min 0 (smoother), max 1 (more responsive).
*/
func ALMA(data []float64, period int, sigma, distOff float64) []float64 {
	n := len(data)
	result := make([]float64, n)

	// Handle edge cases where calculation is not possible
	if period <= 0 {
		for i := range result {
			result[i] = math.NaN()
		}
		return result
	}

	// Pre-calculate weights and their sum
	m := distOff * (float64(period) - 1)
	s := float64(period) / sigma
	weights := make([]float64, period)
	cumSum := 0.0
	for i := 0; i < period; i++ {
		fi := float64(i)
		// Calculate weight for each position in the window
		w := math.Exp(-(fi - m) * (fi - m) / (2 * s * s))
		weights[i] = w
		cumSum += w
	}

	// Avoid division by zero if all weights are somehow zero
	if cumSum == 0 {
		for i := range result {
			result[i] = math.NaN()
		}
		return result
	}

	// Main calculation loop
	arr := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		// Not enough data points for a full window
		val := data[i]
		if math.IsNaN(val) {
			result[i] = math.NaN()
			continue
		}
		arr = append(arr, val)
		if len(arr) > period {
			arr = arr[1:]
		} else if len(arr) < period {
			result[i] = math.NaN()
			continue
		}

		windowSum := 0.0
		for j := 0; j < period; j++ {
			val = arr[period-j-1]
			windowSum += val * weights[j]
		}

		result[i] = windowSum / cumSum
	}

	return result
}

// EMA 指数移动平均线，对应 stateful 指标实现中的 EMA
func EMA(data []float64, period int) []float64 {
	return EMABy(data, period, 0)
}

// EMABy 指数移动平均线，可指定初始化方式
func EMABy(data []float64, period int, initType int) []float64 {
	alpha := 2.0 / float64(period+1)
	return ewma(data, period, alpha, initType, math.NaN())
}

// HMA an implementation of Hull Moving Average.
// This is a high-performance version for batch calculation.
func HMA(data []float64, period int) []float64 {
	n := len(data)
	// Return a slice of NaNs if period is invalid.
	if period <= 1 {
		res := make([]float64, n)
		for i := range res {
			res[i] = math.NaN()
		}
		return res
	}

	// Calculate the required periods for the HMA formula.
	periodSqrt := int(math.Floor(math.Sqrt(float64(period))))

	// Calculate the two initial WMAs.
	wmaHalf := WMA(data, period/2)
	wmaFull := WMA(data, period)

	// Calculate the intermediate series (2*WMA(half) - WMA(full)).
	diff := make([]float64, n)
	for i := 0; i < n; i++ {
		diff[i] = 2*wmaHalf[i] - wmaFull[i]
	}

	// The final result is a WMA of the intermediate series.
	return WMA(diff, periodSqrt)
}

// KAMA Kaufman Adaptive Moving Average 并行计算版本
// period: 10 fixed: (fast: 2, slow: 30)
func KAMA(data []float64, period int) []float64 {
	return KAMABy(data, period, 2, 30)
}

// KAMABy Kaufman Adaptive Moving Average 并行计算版本
// period: 10, fast: 2, slow: 30
func KAMABy(data []float64, period int, fast, slow int) []float64 {
	n := len(data)
	res := make([]float64, n)

	if n < period+1 {
		// 数据长度不足，全部填充NaN
		for i := range res {
			res[i] = math.NaN()
		}
		return res
	}

	// 首先计算ER效率比率
	erValues := ER(data, period)

	// 预计算常量
	fastV := 2.0 / float64(fast+1)
	slowV := 2.0 / float64(slow+1)

	// 从第period+1个位置开始计算KAMA
	prevKAMA := math.NaN()
	for i := 0; i < n; i++ {
		effRatio := erValues[i]

		if math.IsNaN(effRatio) || math.IsNaN(data[i]) {
			res[i] = math.NaN()
			continue
		}

		// 计算alpha值
		alpha := math.Pow(effRatio*(fastV-slowV)+slowV, 2)

		// 如果前一个KAMA值是NaN，使用当前数据值作为初始值
		if math.IsNaN(prevKAMA) {
			prevKAMA = data[i-1]
		}
		// 应用KAMA公式: alpha * curVal + (1-alpha) * prevKAMA
		res[i] = alpha*data[i] + (1-alpha)*prevKAMA
		prevKAMA = res[i]
	}

	return res
}

// RMA 相对移动平均线，对应 stateful 指标实现中的 RMA
func RMA(data []float64, period int) []float64 {
	return RMABy(data, period, 0, math.NaN())
}

// RMABy 相对移动平均线，可指定初始化方式和初始值
func RMABy(data []float64, period int, initType int, initVal float64) []float64 {
	alpha := 1.0 / float64(period)
	return ewma(data, period, alpha, initType, initVal)
}

// SMA 简单移动平均，对应 stateful 指标实现中的 SMA
func SMA(data []float64, period int) []float64 {
	sums := Sum(data, period)
	res := make([]float64, len(sums))

	for i, sum := range sums {
		if math.IsNaN(sum) {
			res[i] = math.NaN()
		} else {
			res[i] = sum / float64(period)
		}
	}

	return res
}

// SSF is Ehlers' two-pole Super Smoother Filter.
func SSF(data []float64, period int) []float64 {
	n := len(data)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if period < 1 {
		return out
	}
	a := math.Exp(-1.4142135623730951 * math.Pi / float64(period))
	b := 2 * a * math.Cos(1.4142135623730951*math.Pi/float64(period))
	c2, c3 := b, -a*a
	c1 := 1 - c2 - c3
	prevIn := math.NaN()
	p := math.NaN()
	pp := math.NaN()
	validCount := 0
	for i, v := range data {
		if math.IsNaN(v) {
			continue
		}
		validCount++
		if validCount < period {
			prevIn = v
			continue
		}
		if validCount == period {
			prevIn = v
			p = v
			out[i] = v
			continue
		}
		prev2 := pp
		if math.IsNaN(prev2) {
			prev2 = p
		}
		cur := c1*(v+prevIn)/2 + c2*p + c3*prev2
		pp = p
		p = cur
		prevIn = v
		out[i] = cur
	}
	return out
}

// Sum 计算滑动窗口的累加和，遇到nan时跳过
func Sum(data []float64, period int) []float64 {
	n := len(data)
	res := make([]float64, n)

	var sum float64
	tmp := make([]float64, 0, period)

	for i, v := range data {
		// 如果当前输入值为 NaN，则跳过
		if math.IsNaN(v) {
			res[i] = math.NaN()
			continue
		}

		// 累加当前值
		sum += v
		tmp = append(tmp, v)

		// 如果连续有效的数据点数量超过窗口期，
		// 则减去滑出窗口的第一个元素的值。
		if len(tmp) > period {
			sum -= tmp[0]
			tmp = tmp[1:]
		}

		// 只有当连续有效的数据点数量达到窗口期时，才记录结果
		if len(tmp) >= period {
			res[i] = sum
		} else {
			res[i] = math.NaN()
		}
	}

	return res
}

// VIDYA is a variable-index dynamic average using CMO as the volatility index.
func VIDYA(data []float64, period int) []float64 {
	n := len(data)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if period < 1 {
		return out
	}
	alpha := 2.0 / float64(period+1)
	diffs := make([]float64, 0, period)
	prevIn := math.NaN()
	prevOut := math.NaN()
	initSum := 0.0
	validCount := 0
	for i, v := range data {
		if math.IsNaN(v) {
			continue
		}
		if validCount > 0 {
			d := v - prevIn
			if len(diffs) < period {
				diffs = append(diffs, d)
			} else {
				copy(diffs, diffs[1:])
				diffs[period-1] = d
			}
		}
		prevIn = v
		validCount++
		if validCount < period {
			initSum += v
			continue
		}
		if validCount == period {
			initSum += v
			prevOut = initSum / float64(period)
			out[i] = prevOut
			continue
		}
		gain, loss := 0.0, 0.0
		for _, d := range diffs {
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
		prevOut = prevOut + alpha*cmo*(v-prevOut)
		out[i] = prevOut
	}
	return out
}

// VWMA 成交量加权移动平均线
// 这个版本会在遇到 NaN 时重置计算状态。
func VWMA(price []float64, volume []float64, period int) []float64 {
	n := len(price)
	res := make([]float64, n)

	// 状态变量：用于跟踪当前连续窗口
	sumCost := 0.0
	sumWeight := 0.0
	costs := make([]float64, 0, period)
	volumes := make([]float64, 0, period)

	// 步骤 3: 遍历所有数据点
	for i := 0; i < n; i++ {
		if i >= len(volume) {
			res[i] = math.NaN()
			continue
		}
		// 如果数据点有效，则累加
		cost := price[i] * volume[i]
		if math.IsNaN(cost) {
			res[i] = math.NaN()
			continue
		}
		sumCost += cost
		sumWeight += volume[i]
		costs = append(costs, cost)
		volumes = append(volumes, volume[i])

		if len(volumes) > period {
			sumCost -= costs[0]
			sumWeight -= volumes[0]
			costs = costs[1:]
			volumes = volumes[1:]
		}
		if len(volumes) >= period {
			res[i] = sumCost / sumWeight
		} else {
			res[i] = math.NaN()
		}
	}

	return res
}

// WMA an implementation of Weighted Moving Average.
// This version handles NaN values by resetting the calculation state.
// It remains high-performance for continuous non-NaN data segments.
func WMA(data []float64, period int) []float64 {
	n := len(data)
	res := make([]float64, n)

	// Handle cases with insufficient data or invalid period
	if n == 0 || period <= 0 {
		return res // Return empty or all-zero slice
	}

	// The sum of weights is a constant
	sumWei := float64(period) * float64(period+1) * 0.5

	// State variables for calculation
	var weightedSum float64
	var windowSum float64
	arr := make([]float64, 0, n)
	for i, val := range data {
		// Check for NaN input value
		if math.IsNaN(val) {
			res[i] = math.NaN()
			continue
		}
		arr = append(arr, val)
		if len(arr) > period {
			oldVal := arr[0]
			weightedSum -= windowSum
			windowSum -= oldVal
			arr = arr[1:]
		}
		arrNum := len(arr)
		weightedSum += val * float64(arrNum)
		windowSum += val

		if arrNum < period {
			res[i] = math.NaN()
		} else {
			res[i] = weightedSum / sumWei
		}
	}

	return res
}

func DEMA(data []float64, period int) []float64 {
	e := EMA(data, period)
	ee := EMA(e, period)
	r := make([]float64, len(data))
	for i := range r {
		r[i] = 2*e[i] - ee[i]
	}
	return r
}

func MAMA(data []float64, fast, slow float64) ([]float64, []float64) {
	p := int(math.Max(1, math.Round((fast+slow)/2)))
	m := EMA(data, p)
	f := EMA(m, p)
	return m, f
}

// EhlersMAMA computes John Ehlers' MESA Adaptive Moving Average and Following
// Adaptive Moving Average (mama, fama) using Hilbert Transform phase rate to
// adapt alpha in [slowLimit, fastLimit].
func EhlersMAMA(data []float64, fastLimit, slowLimit float64) ([]float64, []float64) {
	n := len(data)
	mamaOut := make([]float64, n)
	famaOut := make([]float64, n)
	for i := 0; i < n; i++ {
		mamaOut[i] = math.NaN()
		famaOut[i] = math.NaN()
	}
	if n == 0 || fastLimit <= 0 || slowLimit <= 0 || slowLimit > fastLimit || math.IsNaN(fastLimit) || math.IsNaN(slowLimit) {
		return mamaOut, famaOut
	}
	var (
		prices       [4]float64
		smooth       [7]float64
		detrender    [7]float64
		q1           [7]float64
		i1           [7]float64
		prevI2       float64
		prevQ2       float64
		prevRe       float64
		prevIm       float64
		prevPeriod   float64
		smoothPeriod float64
		prevPhase    float64
		mama         float64
		fama         float64
		validCount   int
	)
	for idx, inVal := range data {
		if math.IsNaN(inVal) {
			continue
		}
		prices[3] = prices[2]
		prices[2] = prices[1]
		prices[1] = prices[0]
		prices[0] = inVal
		for k := 6; k > 0; k-- {
			smooth[k] = smooth[k-1]
			detrender[k] = detrender[k-1]
			q1[k] = q1[k-1]
			i1[k] = i1[k-1]
		}
		validCount++
		if validCount == 1 {
			prices[1], prices[2], prices[3] = inVal, inVal, inVal
			mama = inVal
			fama = inVal
		}
		smooth[0] = (4*prices[0] + 3*prices[1] + 2*prices[2] + prices[3]) / 10.0
		if validCount == 1 {
			for k := 1; k < 7; k++ {
				smooth[k] = smooth[0]
			}
		}

		adj := 0.075*prevPeriod + 0.54
		detrender[0] = (0.0962*smooth[0] + 0.5769*smooth[2] - 0.5769*smooth[4] - 0.0962*smooth[6]) * adj
		q1[0] = (0.0962*detrender[0] + 0.5769*detrender[2] - 0.5769*detrender[4] - 0.0962*detrender[6]) * adj
		i1[0] = detrender[3]

		jI := (0.0962*i1[0] + 0.5769*i1[2] - 0.5769*i1[4] - 0.0962*i1[6]) * adj
		jQ := (0.0962*q1[0] + 0.5769*q1[2] - 0.5769*q1[4] - 0.0962*q1[6]) * adj

		i2 := 0.2*(i1[0]-jQ) + 0.8*prevI2
		q2 := 0.2*(q1[0]+jI) + 0.8*prevQ2

		re := 0.2*(i2*prevI2+q2*prevQ2) + 0.8*prevRe
		im := 0.2*(i2*prevQ2-q2*prevI2) + 0.8*prevIm
		prevI2 = i2
		prevQ2 = q2
		prevRe = re
		prevIm = im

		period := prevPeriod
		if im != 0 && re != 0 {
			period = 2 * math.Pi / math.Atan(im/re)
		}
		if prevPeriod > 0 {
			if period > 1.5*prevPeriod {
				period = 1.5 * prevPeriod
			}
			if period < 0.67*prevPeriod {
				period = 0.67 * prevPeriod
			}
		}
		if period < 6 {
			period = 6
		}
		if period > 50 {
			period = 50
		}
		period = 0.2*period + 0.8*prevPeriod
		prevPeriod = period
		smoothPeriod = 0.33*period + 0.67*smoothPeriod
		_ = smoothPeriod

		phase := prevPhase
		if i1[0] != 0 {
			phase = math.Atan(q1[0]/i1[0]) * 180.0 / math.Pi
		}
		deltaPhase := prevPhase - phase
		if deltaPhase < 1 {
			deltaPhase = 1
		}
		prevPhase = phase

		if validCount <= 6 {
			mama = inVal
			fama = inVal
			continue
		}

		alpha := fastLimit / deltaPhase
		if alpha < slowLimit {
			alpha = slowLimit
		}
		if alpha > fastLimit {
			alpha = fastLimit
		}
		mama = alpha*inVal + (1-alpha)*mama
		fama = 0.5*alpha*mama + (1-0.5*alpha)*fama
		mamaOut[idx] = mama
		famaOut[idx] = fama
	}
	return mamaOut, famaOut
}

func SWMA(data []float64) []float64 {
	r := make([]float64, len(data))
	for i := range r {
		if i < 3 {
			r[i] = math.NaN()
		} else {
			r[i] = (data[i] + 2*data[i-1] + 2*data[i-2] + data[i-3]) / 6
		}
	}
	return r
}

func T3(data []float64, period int) []float64 {
	v := .7
	e1 := EMA(data, period)
	e2 := EMA(e1, period)
	e3 := EMA(e2, period)
	e4 := EMA(e3, period)
	e5 := EMA(e4, period)
	e6 := EMA(e5, period)
	c1 := -v * v * v
	c2 := 3*v*v + 3*v*v*v
	c3 := -6*v*v - 3*v - 3*v*v*v
	c4 := 1 + 3*v + v*v*v + 3*v*v
	r := make([]float64, len(data))
	for i := range r {
		r[i] = c1*e6[i] + c2*e5[i] + c3*e4[i] + c4*e3[i]
	}
	return r
}

func TRIMA(data []float64, period int) []float64 { return SMA(SMA(data, (period+1)/2), period/2+1) }

func ZLMA(data []float64, period int) []float64 {
	lag := (period - 1) / 2
	adj := make([]float64, len(data))
	for i := range data {
		if i < lag {
			adj[i] = math.NaN()
		} else {
			adj[i] = 2*data[i] - data[i-lag]
		}
	}
	return EMA(adj, period)
}

func ewma(data []float64, period int, alpha float64, initType int, initVal float64) []float64 {
	n := len(data)
	result := make([]float64, n)
	var prevVal = math.NaN()
	for i := 0; i < n; i++ {
		inVal := data[i]
		if math.IsNaN(inVal) {
			result[i] = inVal
			continue
		}
		curVal := math.NaN()
		if math.IsNaN(prevVal) {
			// 计算第一个有效 EMA 值
			if !math.IsNaN(initVal) {
				curVal = alpha*inVal + (1-alpha)*initVal
			} else if initType == 0 {
				curVal = computeFirstSMA(data, period, i)
			} else {
				curVal = inVal
			}
		} else {
			curVal = alpha*inVal + (1-alpha)*prevVal
		}
		result[i] = curVal
		if !math.IsNaN(curVal) {
			prevVal = curVal
		}
	}
	return result
}

// ER Efficiency Ratio / Trend to Noise Ratio 并行计算版本
// suggest period: 8
func ER(data []float64, period int) []float64 {
	n := len(data)
	res := make([]float64, n)

	sumVal := 0.0
	arr := make([]float64, 0, period)
	arrIn := make([]float64, 0, period+1)
	prevIn := math.NaN()
	for i := 0; i < n; i++ {
		inVal := data[i]
		chgVal := math.Abs(inVal - prevIn)
		if !math.IsNaN(inVal) {
			prevIn = inVal
			arrIn = append(arrIn, inVal)
		}
		if math.IsNaN(chgVal) {
			res[i] = math.NaN()
			continue
		}
		arr = append(arr, chgVal)
		sumVal += chgVal

		if len(arr) > period {
			sumVal -= arr[0]
			arr = arr[1:]
		}

		if len(arrIn) > period {
			periodVal := arrIn[0]
			arrIn = arrIn[1:]
			if sumVal > 0 {
				diffVal := math.Abs(inVal - periodVal)
				res[i] = diffVal / sumVal
				continue
			}
		}
		res[i] = math.NaN()
	}

	return res
}
