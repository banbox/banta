package banta

import (
	"math"
	"strings"
)

type sessionVWAPState struct {
	sumPV      float64
	sumPV2     float64
	sumVol     float64
	bucket     int64
	hasSession bool
}

type dailyPivotState struct {
	curBucket int64
	hasBucket bool
	curOpen   float64
	curHigh   float64
	curLow    float64
	curClose  float64
	curValid  bool
	hasPrev   bool
	levels    [7]float64
}

// SessionVWAP computes intraday/session VWAP (Σ(hlc3*vol)/Σvol) resetting
// whenever e.TimeStart enters a new daily bucket anchored at anchorMinutesUTC
// (e.g. 0 for 00:00 UTC, 480 for 08:00 UTC, 810 for 13:30 UTC).
func SessionVWAP(e *BarEnv, anchorMinutesUTC int) *Series {
	res := e.Close.To("_session_vwap", pkey(ikey(e.High.ID), ikey(e.Low.ID), ikey(e.Volume.ID), ikey(anchorMinutesUTC)))
	if res.Cached() {
		return res
	}
	return appendBucketVWAP(res, sessionBucketUTC(e.TimeStart, anchorMinutesUTC), e.High.Get(0), e.Low.Get(0), e.Close.Get(0), e.Volume.Get(0))
}

// SessionVWAPBands computes session-anchored VWAP along with volume-weighted
// standard deviation bands (vwap, upper, lower) matching TradingView
// ta.vwap(hlc3, isNewPeriod, mult):
//
//	var = max(0, Σ(vol * hlc3²) / Σvol - vwap²)
//	upper/lower = vwap ± mult * sqrt(var)
func SessionVWAPBands(e *BarEnv, anchorMinutesUTC int, mult float64) (*Series, *Series, *Series) {
	k := pkey(ikey(e.High.ID), ikey(e.Low.ID), ikey(e.Volume.ID), ikey(anchorMinutesUTC), fkey(mult))
	vwap := e.Close.To("_svwap_b_mid", k)
	upper := e.Close.To("_svwap_b_up", k)
	lower := e.Close.To("_svwap_b_dn", k)
	if vwap.Cached() {
		return vwap, upper, lower
	}
	sta, _ := vwap.More.(*sessionVWAPState)
	if sta == nil {
		sta = &sessionVWAPState{}
		vwap.More = sta
		vwap.DupMore = func(more interface{}) interface{} {
			cp := *more.(*sessionVWAPState)
			return &cp
		}
	}
	bucket := sessionBucketUTC(e.TimeStart, anchorMinutesUTC)
	if !sta.hasSession || bucket != sta.bucket {
		sta.bucket = bucket
		sta.hasSession = true
		sta.sumPV = 0
		sta.sumPV2 = 0
		sta.sumVol = 0
	}
	if math.IsNaN(mult) || mult < 0 {
		vwap.Append(math.NaN())
		upper.Append(math.NaN())
		lower.Append(math.NaN())
		return vwap, upper, lower
	}
	h, l, c, v := e.High.Get(0), e.Low.Get(0), e.Close.Get(0), e.Volume.Get(0)
	hlc3 := (h + l + c) / 3.0
	if math.IsNaN(hlc3) || math.IsNaN(v) || v < 0 {
		vwap.Append(math.NaN())
		upper.Append(math.NaN())
		lower.Append(math.NaN())
		return vwap, upper, lower
	}
	sta.sumPV += v * hlc3
	sta.sumPV2 += v * hlc3 * hlc3
	sta.sumVol += v
	if sta.sumVol <= 0 {
		vwap.Append(math.NaN())
		upper.Append(math.NaN())
		lower.Append(math.NaN())
		return vwap, upper, lower
	}
	mid := sta.sumPV / sta.sumVol
	variance := sta.sumPV2/sta.sumVol - mid*mid
	if variance < 0 {
		variance = 0
	}
	dev := mult * math.Sqrt(variance)
	vwap.Append(mid)
	upper.Append(mid + dev)
	lower.Append(mid - dev)
	return vwap, upper, lower
}

// WeeklyVWAP computes weekly VWAP (Σ(hlc3*vol)/Σvol) resetting at UTC Monday 00:00.
func WeeklyVWAP(e *BarEnv) *Series {
	res := e.Close.To("_weekly_vwap", pkey(ikey(e.High.ID), ikey(e.Low.ID), ikey(e.Volume.ID)))
	if res.Cached() {
		return res
	}
	return appendBucketVWAP(res, weeklyBucketUTC(e.TimeStart), e.High.Get(0), e.Low.Get(0), e.Close.Get(0), e.Volume.Get(0))
}

func appendBucketVWAP(res *Series, bucket int64, h, l, c, v float64) *Series {
	sta, _ := res.More.(*sessionVWAPState)
	if sta == nil {
		sta = &sessionVWAPState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*sessionVWAPState)
			return &cp
		}
	}
	if !sta.hasSession || bucket != sta.bucket {
		sta.bucket = bucket
		sta.hasSession = true
		sta.sumPV = 0
		sta.sumVol = 0
	}
	hlc3 := (h + l + c) / 3.0
	if math.IsNaN(hlc3) || math.IsNaN(v) || v < 0 {
		res.Append(math.NaN())
		return res
	}
	sta.sumPV += v * hlc3
	sta.sumVol += v
	if sta.sumVol <= 0 {
		res.Append(math.NaN())
		return res
	}
	res.Append(sta.sumPV / sta.sumVol)
	return res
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

// DailyPivotPoints computes causal intraday daily pivot levels (P, R1, R2, R3, S1, S2, S3)
// from the previous completed daily session anchored at anchorMinutesUTC.
// The first incomplete day outputs NaN. Supported methods: "classic" (default),
// "fibonacci", "camarilla", "woodie".
func DailyPivotPoints(e *BarEnv, method string, anchorMinutesUTC int) (*Series, *Series, *Series, *Series, *Series, *Series, *Series) {
	normMethod := normalizePivotMethod(method)
	k := pkey(ikey(e.Open.ID), ikey(e.High.ID), ikey(e.Low.ID), skey(normMethod), ikey(anchorMinutesUTC))
	pSer := e.Close.To("_dpiv_p", k)
	r1Ser := e.Close.To("_dpiv_r1", k)
	r2Ser := e.Close.To("_dpiv_r2", k)
	r3Ser := e.Close.To("_dpiv_r3", k)
	s1Ser := e.Close.To("_dpiv_s1", k)
	s2Ser := e.Close.To("_dpiv_s2", k)
	s3Ser := e.Close.To("_dpiv_s3", k)
	if pSer.Cached() {
		return pSer, r1Ser, r2Ser, r3Ser, s1Ser, s2Ser, s3Ser
	}
	sta, _ := pSer.More.(*dailyPivotState)
	if sta == nil {
		sta = &dailyPivotState{}
		pSer.More = sta
		pSer.DupMore = func(more interface{}) interface{} {
			cp := *more.(*dailyPivotState)
			return &cp
		}
	}

	bucket := sessionBucketUTC(e.TimeStart, anchorMinutesUTC)
	if !sta.hasBucket {
		sta.curBucket = bucket
		sta.hasBucket = true
	} else if bucket != sta.curBucket {
		if sta.curValid {
			lv, ok := computePivotLevels(normMethod, sta.curOpen, sta.curHigh, sta.curLow, sta.curClose)
			sta.levels = lv
			sta.hasPrev = ok
		} else {
			sta.hasPrev = false
		}
		sta.curBucket = bucket
		sta.curValid = false
	}

	o, h, l, c := e.Open.Get(0), e.High.Get(0), e.Low.Get(0), e.Close.Get(0)
	if !math.IsNaN(o) && !math.IsNaN(h) && !math.IsNaN(l) && !math.IsNaN(c) {
		if !sta.curValid {
			sta.curOpen = o
			sta.curHigh = h
			sta.curLow = l
			sta.curClose = c
			sta.curValid = true
		} else {
			if h > sta.curHigh {
				sta.curHigh = h
			}
			if l < sta.curLow {
				sta.curLow = l
			}
			sta.curClose = c
		}
	}

	if !sta.hasPrev {
		nan := math.NaN()
		pSer.Append(nan)
		r1Ser.Append(nan)
		r2Ser.Append(nan)
		r3Ser.Append(nan)
		s1Ser.Append(nan)
		s2Ser.Append(nan)
		s3Ser.Append(nan)
	} else {
		pSer.Append(sta.levels[0])
		r1Ser.Append(sta.levels[1])
		r2Ser.Append(sta.levels[2])
		r3Ser.Append(sta.levels[3])
		s1Ser.Append(sta.levels[4])
		s2Ser.Append(sta.levels[5])
		s3Ser.Append(sta.levels[6])
	}
	return pSer, r1Ser, r2Ser, r3Ser, s1Ser, s2Ser, s3Ser
}
