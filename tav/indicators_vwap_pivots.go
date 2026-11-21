package tav

import (
	"math"
	"strings"
)

const sessionWeekMS int64 = 7 * sessionDayMS

func weeklyBucketUTC(ms int64) int64 {
	diff := ms + 3*sessionDayMS
	if diff >= 0 {
		return diff / sessionWeekMS
	}
	return (diff - sessionWeekMS + 1) / sessionWeekMS
}

// SessionVWAP computes intraday/session VWAP (Σ(hlc3*vol)/Σvol) resetting
// whenever times[i] enters a new daily bucket anchored at anchorMinutesUTC.
func SessionVWAP(times []int64, high, low, close, volume []float64, anchorMinutesUTC int) []float64 {
	n := len(close)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if n == 0 || len(times) < n || len(high) < n || len(low) < n || len(volume) < n {
		return out
	}
	var (
		sumPV      float64
		sumVol     float64
		curBucket  int64
		hasSession bool
	)
	for i := 0; i < n; i++ {
		b := sessionBucketUTC(times[i], anchorMinutesUTC)
		if !hasSession || b != curBucket {
			curBucket = b
			hasSession = true
			sumPV = 0
			sumVol = 0
		}
		hlc3 := (high[i] + low[i] + close[i]) / 3.0
		v := volume[i]
		if math.IsNaN(hlc3) || math.IsNaN(v) || v < 0 {
			continue
		}
		sumPV += v * hlc3
		sumVol += v
		if sumVol > 0 {
			out[i] = sumPV / sumVol
		}
	}
	return out
}

// SessionVWAPBands computes session-anchored VWAP along with volume-weighted
// standard deviation bands (vwap, upper, lower) matching TradingView ta.vwap.
func SessionVWAPBands(times []int64, high, low, close, volume []float64, anchorMinutesUTC int, mult float64) ([]float64, []float64, []float64) {
	n := len(close)
	vwap := make([]float64, n)
	upper := make([]float64, n)
	lower := make([]float64, n)
	for i := 0; i < n; i++ {
		vwap[i] = math.NaN()
		upper[i] = math.NaN()
		lower[i] = math.NaN()
	}
	if n == 0 || len(times) < n || len(high) < n || len(low) < n || len(volume) < n || math.IsNaN(mult) || mult < 0 {
		return vwap, upper, lower
	}
	var (
		sumPV      float64
		sumPV2     float64
		sumVol     float64
		curBucket  int64
		hasSession bool
	)
	for i := 0; i < n; i++ {
		b := sessionBucketUTC(times[i], anchorMinutesUTC)
		if !hasSession || b != curBucket {
			curBucket = b
			hasSession = true
			sumPV = 0
			sumPV2 = 0
			sumVol = 0
		}
		hlc3 := (high[i] + low[i] + close[i]) / 3.0
		v := volume[i]
		if math.IsNaN(hlc3) || math.IsNaN(v) || v < 0 {
			continue
		}
		sumPV += v * hlc3
		sumPV2 += v * hlc3 * hlc3
		sumVol += v
		if sumVol <= 0 {
			continue
		}
		mid := sumPV / sumVol
		variance := sumPV2/sumVol - mid*mid
		if variance < 0 {
			variance = 0
		}
		dev := mult * math.Sqrt(variance)
		vwap[i] = mid
		upper[i] = mid + dev
		lower[i] = mid - dev
	}
	return vwap, upper, lower
}

// WeeklyVWAP computes weekly VWAP (Σ(hlc3*vol)/Σvol) resetting at UTC Monday 00:00.
func WeeklyVWAP(times []int64, high, low, close, volume []float64) []float64 {
	n := len(close)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if n == 0 || len(times) < n || len(high) < n || len(low) < n || len(volume) < n {
		return out
	}
	var (
		sumPV      float64
		sumVol     float64
		curBucket  int64
		hasSession bool
	)
	for i := 0; i < n; i++ {
		b := weeklyBucketUTC(times[i])
		if !hasSession || b != curBucket {
			curBucket = b
			hasSession = true
			sumPV = 0
			sumVol = 0
		}
		hlc3 := (high[i] + low[i] + close[i]) / 3.0
		v := volume[i]
		if math.IsNaN(hlc3) || math.IsNaN(v) || v < 0 {
			continue
		}
		sumPV += v * hlc3
		sumVol += v
		if sumVol > 0 {
			out[i] = sumPV / sumVol
		}
	}
	return out
}

func normalizePivotMethod(method string) string {
	m := strings.ToLower(strings.TrimSpace(method))
	if m == "" || m == "traditional" {
		return "classic"
	}
	return m
}

func computePivotLevels(method string, po, ph, pl, pc float64) ([7]float64, bool) {
	_ = po
	rng := ph - pl
	switch method {
	case "classic":
		p := (ph + pl + pc) / 3.0
		r1 := 2*p - pl
		s1 := 2*p - ph
		r2 := p + rng
		s2 := p - rng
		r3 := ph + 2*(p-pl)
		s3 := pl - 2*(ph-p)
		return [7]float64{p, r1, r2, r3, s1, s2, s3}, true
	case "fibonacci":
		p := (ph + pl + pc) / 3.0
		return [7]float64{
			p,
			p + 0.382*rng,
			p + 0.618*rng,
			p + 1.000*rng,
			p - 0.382*rng,
			p - 0.618*rng,
			p - 1.000*rng,
		}, true
	case "camarilla":
		p := (ph + pl + pc) / 3.0
		return [7]float64{
			p,
			pc + rng*1.1/12.0,
			pc + rng*1.1/6.0,
			pc + rng*1.1/4.0,
			pc - rng*1.1/12.0,
			pc - rng*1.1/6.0,
			pc - rng*1.1/4.0,
		}, true
	case "woodie":
		p := (ph + pl + 2*pc) / 4.0
		r1 := 2*p - pl
		s1 := 2*p - ph
		r2 := p + rng
		s2 := p - rng
		r3 := ph + 2*(p-pl)
		s3 := pl - 2*(ph-p)
		return [7]float64{p, r1, r2, r3, s1, s2, s3}, true
	default:
		nan := math.NaN()
		return [7]float64{nan, nan, nan, nan, nan, nan, nan}, false
	}
}

// DailyPivotPoints computes causal daily pivot levels (P, R1, R2, R3, S1, S2, S3)
// from the previous completed daily session anchored at anchorMinutesUTC.
func DailyPivotPoints(times []int64, open, high, low, close []float64, method string, anchorMinutesUTC int) ([]float64, []float64, []float64, []float64, []float64, []float64, []float64) {
	n := len(close)
	out := make([][]float64, 7)
	for j := 0; j < 7; j++ {
		out[j] = make([]float64, n)
		for i := 0; i < n; i++ {
			out[j][i] = math.NaN()
		}
	}
	if n == 0 || len(times) < n || len(open) < n || len(high) < n || len(low) < n {
		return out[0], out[1], out[2], out[3], out[4], out[5], out[6]
	}
	normMethod := normalizePivotMethod(method)
	var (
		curBucket                    int64
		hasBucket, curValid, hasPrev bool
		curOpen, curHigh             float64
		curLow, curClose             float64
		levels                       [7]float64
	)
	for i := 0; i < n; i++ {
		b := sessionBucketUTC(times[i], anchorMinutesUTC)
		if !hasBucket {
			curBucket = b
			hasBucket = true
		} else if b != curBucket {
			if curValid {
				lv, ok := computePivotLevels(normMethod, curOpen, curHigh, curLow, curClose)
				levels = lv
				hasPrev = ok
			} else {
				hasPrev = false
			}
			curBucket = b
			curValid = false
		}
		o, h, l, c := open[i], high[i], low[i], close[i]
		if !math.IsNaN(o) && !math.IsNaN(h) && !math.IsNaN(l) && !math.IsNaN(c) {
			if !curValid {
				curOpen, curHigh, curLow, curClose = o, h, l, c
				curValid = true
			} else {
				if h > curHigh {
					curHigh = h
				}
				if l < curLow {
					curLow = l
				}
				curClose = c
			}
		}
		if hasPrev {
			for j := 0; j < 7; j++ {
				out[j][i] = levels[j]
			}
		}
	}
	return out[0], out[1], out[2], out[3], out[4], out[5], out[6]
}
