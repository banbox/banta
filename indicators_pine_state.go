package banta

import "math"

type barsSinceState struct {
	count     int
	triggered bool
}

type valueWhenState struct {
	vals []float64
}

type cumState struct {
	sum float64
}

type monoRunState struct {
	prev     float64
	validRun int
	monoRun  int
}

// BarsSince returns the number of bars since cond was last non-NaN and non-zero.
// On a bar where cond != 0 and non-NaN, it outputs 0; thereafter it increments
// 1, 2, ... on each subsequent bar (including bars where cond is 0 or NaN).
// Before cond has ever triggered, it outputs NaN.
func BarsSince(cond *Series) *Series {
	res := cond.To("_barssince", 0)
	if res.Cached() {
		return res
	}
	sta, _ := res.More.(*barsSinceState)
	if sta == nil {
		sta = &barsSinceState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*barsSinceState)
			return &cp
		}
	}
	v := cond.Get(0)
	if !math.IsNaN(v) && v != 0 {
		sta.count = 0
		sta.triggered = true
		res.Append(0.0)
		return res
	}
	if !sta.triggered {
		res.Append(math.NaN())
		return res
	}
	sta.count++
	res.Append(float64(sta.count))
	return res
}

// ValueWhen returns the value of src on the n-th most recent bar where cond was
// non-NaN and non-zero (occurrence = 0 is the most recent, 1 is the second most
// recent, etc.). Outputs NaN if occurrence < 0 or fewer than occurrence+1 triggers
// have occurred.
func ValueWhen(cond, src *Series, occurrence int) *Series {
	res := src.To("_valuewhen", pkey(ikey(cond.ID), ikey(occurrence)))
	if res.Cached() {
		return res
	}
	if occurrence < 0 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*valueWhenState)
	if sta == nil {
		sta = &valueWhenState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			m := more.(*valueWhenState)
			return &valueWhenState{vals: append([]float64(nil), m.vals...)}
		}
	}
	c := cond.Get(0)
	need := occurrence + 1
	if !math.IsNaN(c) && c != 0 {
		sta.vals = append(sta.vals, src.Get(0))
		if len(sta.vals) > need {
			sta.vals = sta.vals[len(sta.vals)-need:]
		}
	}
	if len(sta.vals) < need {
		res.Append(math.NaN())
		return res
	}
	res.Append(sta.vals[len(sta.vals)-1-occurrence])
	return res
}

// Cum computes the cumulative sum of src (Pine ta.cum semantics with NaN resilience):
// bars with NaN input output NaN without corrupting the running cumulative sum,
// and subsequent valid bars continue accumulating onto the prior sum.
func Cum(src *Series) *Series {
	res := src.To("_cum", 0)
	if res.Cached() {
		return res
	}
	sta, _ := res.More.(*cumState)
	if sta == nil {
		sta = &cumState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*cumState)
			return &cp
		}
	}
	v := src.Get(0)
	if math.IsNaN(v) {
		res.Append(math.NaN())
		return res
	}
	sta.sum += v
	res.Append(sta.sum)
	return res
}

// Rising returns 1.0 when src has strictly increased on each of the last length
// bars (requiring length+1 consecutive non-NaN observations), 0.0 otherwise,
// and NaN when length <= 0 or the (length+1)-bar window is incomplete or contains NaN.
func Rising(src *Series, length int) *Series {
	res := src.To("_rising", length)
	if res.Cached() {
		return res
	}
	return appendMonoRun(res, src.Get(0), length, true)
}

// Falling returns 1.0 when src has strictly decreased on each of the last length
// bars (requiring length+1 consecutive non-NaN observations), 0.0 otherwise,
// and NaN when length <= 0 or the (length+1)-bar window is incomplete or contains NaN.
func Falling(src *Series, length int) *Series {
	res := src.To("_falling", length)
	if res.Cached() {
		return res
	}
	return appendMonoRun(res, src.Get(0), length, false)
}

func appendMonoRun(res *Series, v float64, length int, rising bool) *Series {
	if length <= 0 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*monoRunState)
	if sta == nil {
		sta = &monoRunState{prev: math.NaN()}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*monoRunState)
			return &cp
		}
	}
	if math.IsNaN(v) {
		sta.prev = math.NaN()
		sta.validRun = 0
		sta.monoRun = 0
		res.Append(math.NaN())
		return res
	}
	if sta.validRun == 0 {
		sta.prev = v
		sta.validRun = 1
		sta.monoRun = 0
		res.Append(math.NaN())
		return res
	}
	if sta.validRun <= length {
		sta.validRun++
	}
	stepOK := (rising && v > sta.prev) || (!rising && v < sta.prev)
	if stepOK {
		if sta.monoRun < length {
			sta.monoRun++
		}
	} else {
		sta.monoRun = 0
	}
	sta.prev = v
	if sta.validRun < length+1 {
		res.Append(math.NaN())
		return res
	}
	if sta.monoRun >= length {
		res.Append(1.0)
	} else {
		res.Append(0.0)
	}
	return res
}
