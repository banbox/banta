package tav

import "math"

// BarsSince returns the number of bars since cond[i] was last non-NaN and non-zero.
// Outputs 0 on trigger bars, 1, 2, ... thereafter, and NaN before the first trigger.
func BarsSince(cond []float64) []float64 {
	n := len(cond)
	out := make([]float64, n)
	var (
		count     int
		triggered bool
	)
	for i, v := range cond {
		if !math.IsNaN(v) && v != 0 {
			count = 0
			triggered = true
			out[i] = 0
		} else if !triggered {
			out[i] = math.NaN()
		} else {
			count++
			out[i] = float64(count)
		}
	}
	return out
}

// ValueWhen returns src at the occurrence-th most recent bar where cond was
// non-NaN and non-zero (0 = most recent, 1 = second most recent, etc.).
func ValueWhen(cond, src []float64, occurrence int) []float64 {
	n := len(src)
	if len(cond) > n {
		n = len(cond)
	}
	if len(src) > 0 && len(cond) >= len(src) {
		n = len(src)
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if occurrence < 0 || n == 0 || len(cond) < n || len(src) < n {
		return out
	}
	need := occurrence + 1
	vals := make([]float64, 0, need+1)
	for i := 0; i < n; i++ {
		c := cond[i]
		if !math.IsNaN(c) && c != 0 {
			vals = append(vals, src[i])
			if len(vals) > need {
				vals = vals[len(vals)-need:]
			}
		}
		if len(vals) >= need {
			out[i] = vals[len(vals)-1-occurrence]
		}
	}
	return out
}

// Cum computes the cumulative sum of src, outputting NaN on NaN input bars
// while preserving the running sum for subsequent valid bars.
func Cum(src []float64) []float64 {
	n := len(src)
	out := make([]float64, n)
	var sum float64
	for i, v := range src {
		if math.IsNaN(v) {
			out[i] = math.NaN()
			continue
		}
		sum += v
		out[i] = sum
	}
	return out
}

// Rising returns 1.0 when src has strictly increased over the last length consecutive
// steps (window of length+1 valid bars), 0.0 otherwise, and NaN when window is incomplete
// or contains NaN.
func Rising(src []float64, length int) []float64 {
	return monoRunVec(src, length, true)
}

// Falling returns 1.0 when src has strictly decreased over the last length consecutive
// steps (window of length+1 valid bars), 0.0 otherwise, and NaN when window is incomplete
// or contains NaN.
func Falling(src []float64, length int) []float64 {
	return monoRunVec(src, length, false)
}

func monoRunVec(src []float64, length int, rising bool) []float64 {
	n := len(src)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if length <= 0 || n == 0 {
		return out
	}
	prev := math.NaN()
	validRun := 0
	monoRun := 0
	for i, v := range src {
		if math.IsNaN(v) {
			prev = math.NaN()
			validRun = 0
			monoRun = 0
			continue
		}
		if validRun == 0 {
			prev = v
			validRun = 1
			monoRun = 0
			continue
		}
		if validRun <= length {
			validRun++
		}
		if (rising && v > prev) || (!rising && v < prev) {
			if monoRun < length {
				monoRun++
			}
		} else {
			monoRun = 0
		}
		prev = v
		if validRun >= length+1 {
			if monoRun >= length {
				out[i] = 1.0
			} else {
				out[i] = 0.0
			}
		}
	}
	return out
}
