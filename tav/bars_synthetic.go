package tav

import "math"

// SyntheticBarSlice holds non-time-axis synthetic bars emitted from source OHLCV slices.
type SyntheticBarSlice struct {
	Opens   []float64
	Highs   []float64
	Lows    []float64
	Closes  []float64
	Volumes []float64
	Quotes  []float64
	Dirs    []int // +1 bull, -1 bear, 0 flat
	SrcIdx  []int // 0-based index of the source bar that completed synthetic bar i
}

// Len returns the number of emitted synthetic bars.
func (s SyntheticBarSlice) Len() int {
	return len(s.Closes)
}

type tavBrick struct {
	open   float64
	high   float64
	low    float64
	close  float64
	volume float64
	quote  float64
	dir    int
}

func synFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func cleanNonNegVal(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	return v
}

func sliceAtOrNaN(arr []float64, idx int) float64 {
	if idx < 0 || idx >= len(arr) {
		return math.NaN()
	}
	return arr[idx]
}

func sliceAtOrZero(arr []float64, idx int) float64 {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return cleanNonNegVal(arr[idx])
}

func appendBricks(dst *SyntheticBarSlice, srcIdx int, bricks []tavBrick) {
	for i := range bricks {
		b := &bricks[i]
		dst.Opens = append(dst.Opens, b.open)
		dst.Highs = append(dst.Highs, b.high)
		dst.Lows = append(dst.Lows, b.low)
		dst.Closes = append(dst.Closes, b.close)
		dst.Volumes = append(dst.Volumes, b.volume)
		dst.Quotes = append(dst.Quotes, b.quote)
		dst.Dirs = append(dst.Dirs, b.dir)
		dst.SrcIdx = append(dst.SrcIdx, srcIdx)
	}
}

type tavRenkoMode int

const (
	tavRenkoFixed tavRenkoMode = iota
	tavRenkoPct
	tavRenkoATR
)

type tavRenkoEngine struct {
	mode      tavRenkoMode
	brickSize float64
	pct       float64
	atrPeriod int
	atrMult   float64
	useWicks  bool

	anchored    bool
	anchor      float64
	dir         int
	pendingHigh float64
	pendingLow  float64

	hasPrevClose   bool
	prevClose      float64
	hasATR         bool
	prevATR        float64
	atrWarmupCount int
	atrWarmupSum   float64
}

func (e *tavRenkoEngine) stepSize(barATRSize float64) float64 {
	switch e.mode {
	case tavRenkoFixed:
		return e.brickSize
	case tavRenkoPct:
		return e.pct * math.Abs(e.anchor)
	case tavRenkoATR:
		return barATRSize
	default:
		return 0
	}
}

func (e *tavRenkoEngine) feedPrice(p, barATRSize float64, out *[]tavBrick) {
	for {
		sz := e.stepSize(barATRSize)
		if !synFinite(sz) || sz <= 0 {
			break
		}
		if e.dir == 0 {
			upTarget := e.anchor + sz
			dnTarget := e.anchor - sz
			if p >= upTarget && upTarget > e.anchor {
				bOpen, bClose := e.anchor, upTarget
				bHigh, bLow := bClose, bOpen
				if e.useWicks {
					bHigh = max(bClose, e.pendingHigh)
					bLow = min(bOpen, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				e.anchor = bClose
				e.dir = 1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			if p <= dnTarget && dnTarget < e.anchor {
				bOpen, bClose := e.anchor, dnTarget
				bHigh, bLow := bOpen, bClose
				if e.useWicks {
					bHigh = max(bOpen, e.pendingHigh)
					bLow = min(bClose, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				e.anchor = bClose
				e.dir = -1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			break
		} else if e.dir == 1 {
			contTarget := e.anchor + sz
			revTarget := e.anchor - 2*sz
			if p >= contTarget && contTarget > e.anchor {
				bOpen, bClose := e.anchor, contTarget
				bHigh, bLow := bClose, bOpen
				if e.useWicks {
					bHigh = max(bClose, e.pendingHigh)
					bLow = min(bOpen, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				e.anchor = bClose
				e.dir = 1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			if p <= revTarget && revTarget < e.anchor-sz {
				bOpen, bClose := e.anchor-sz, revTarget
				bHigh, bLow := bOpen, bClose
				if e.useWicks {
					bHigh = max(bOpen, e.pendingHigh)
					bLow = min(bClose, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				e.anchor = bClose
				e.dir = -1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			break
		} else {
			contTarget := e.anchor - sz
			revTarget := e.anchor + 2*sz
			if p <= contTarget && contTarget < e.anchor {
				bOpen, bClose := e.anchor, contTarget
				bHigh, bLow := bOpen, bClose
				if e.useWicks {
					bHigh = max(bOpen, e.pendingHigh)
					bLow = min(bClose, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				e.anchor = bClose
				e.dir = -1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			if p >= revTarget && revTarget > e.anchor+sz {
				bOpen, bClose := e.anchor+sz, revTarget
				bHigh, bLow := bClose, bOpen
				if e.useWicks {
					bHigh = max(bClose, e.pendingHigh)
					bLow = min(bOpen, e.pendingLow)
				}
				*out = append(*out, tavBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				e.anchor = bClose
				e.dir = 1
				e.pendingHigh = bClose
				e.pendingLow = bClose
				continue
			}
			break
		}
	}
	if p > e.pendingHigh {
		e.pendingHigh = p
	}
	if p < e.pendingLow {
		e.pendingLow = p
	}
}

func (e *tavRenkoEngine) advanceATR(high, low, close float64) {
	if !e.hasPrevClose {
		e.prevClose = close
		e.hasPrevClose = true
		return
	}
	tr := max(high-low, max(math.Abs(high-e.prevClose), math.Abs(low-e.prevClose)))
	e.prevClose = close
	if !e.hasATR {
		e.atrWarmupCount++
		e.atrWarmupSum += tr
		if e.atrWarmupCount >= e.atrPeriod {
			e.prevATR = e.atrWarmupSum / float64(e.atrPeriod)
			e.hasATR = true
		}
	} else {
		alpha := 1.0 / float64(e.atrPeriod)
		e.prevATR = alpha*tr + (1.0-alpha)*e.prevATR
	}
	if e.hasATR && e.prevATR > 0 && !e.anchored {
		e.anchor = close
		e.pendingHigh = close
		e.pendingLow = close
		e.anchored = true
	}
}

func runTavRenko(open, high, low, close, volume []float64, eng *tavRenkoEngine) SyntheticBarSlice {
	var res SyntheticBarSlice
	n := len(close)
	if n == 0 {
		return res
	}
	var bricks []tavBrick
	for i := 0; i < n; i++ {
		o := sliceAtOrNaN(open, i)
		h := sliceAtOrNaN(high, i)
		l := sliceAtOrNaN(low, i)
		c := close[i]
		v := sliceAtOrZero(volume, i)

		if eng.useWicks {
			if !synFinite(o) || !synFinite(h) || !synFinite(l) || !synFinite(c) {
				continue
			}
		} else if eng.mode == tavRenkoATR {
			if !synFinite(h) || !synFinite(l) || !synFinite(c) {
				continue
			}
		} else {
			if !synFinite(c) {
				continue
			}
		}

		bricks = bricks[:0]
		if eng.mode == tavRenkoATR {
			if eng.anchored && eng.hasATR && eng.prevATR > 0 {
				barATRSize := eng.atrMult * eng.prevATR
				if eng.useWicks {
					if c >= o {
						eng.feedPrice(l, barATRSize, &bricks)
						eng.feedPrice(h, barATRSize, &bricks)
						eng.feedPrice(c, barATRSize, &bricks)
					} else {
						eng.feedPrice(h, barATRSize, &bricks)
						eng.feedPrice(l, barATRSize, &bricks)
						eng.feedPrice(c, barATRSize, &bricks)
					}
				} else {
					eng.feedPrice(c, barATRSize, &bricks)
				}
			}
			eng.advanceATR(h, l, c)
		} else {
			if !eng.anchored {
				if eng.useWicks {
					eng.anchor = o
					eng.pendingHigh = o
					eng.pendingLow = o
					eng.anchored = true
					if c >= o {
						eng.feedPrice(l, 0, &bricks)
						eng.feedPrice(h, 0, &bricks)
						eng.feedPrice(c, 0, &bricks)
					} else {
						eng.feedPrice(h, 0, &bricks)
						eng.feedPrice(l, 0, &bricks)
						eng.feedPrice(c, 0, &bricks)
					}
				} else {
					eng.anchor = c
					eng.pendingHigh = c
					eng.pendingLow = c
					eng.anchored = true
					continue
				}
			} else {
				if eng.useWicks {
					if c >= o {
						eng.feedPrice(l, 0, &bricks)
						eng.feedPrice(h, 0, &bricks)
						eng.feedPrice(c, 0, &bricks)
					} else {
						eng.feedPrice(h, 0, &bricks)
						eng.feedPrice(l, 0, &bricks)
						eng.feedPrice(c, 0, &bricks)
					}
				} else {
					eng.feedPrice(c, 0, &bricks)
				}
			}
		}

		k := len(bricks)
		if k == 0 {
			continue
		}
		vPart := v / float64(k)
		for j := range bricks {
			bricks[j].volume = vPart
		}
		appendBricks(&res, i, bricks)
	}
	return res
}

// RenkoFixed computes fixed-height Renko bricks across OHLCV slices.
// When useWicks is false, open/high/low may be nil; volume may also be nil.
func RenkoFixed(open, high, low, close, volume []float64, brickSize float64, useWicks bool) SyntheticBarSlice {
	if !synFinite(brickSize) || brickSize <= 0 {
		return SyntheticBarSlice{}
	}
	eng := &tavRenkoEngine{
		mode:      tavRenkoFixed,
		brickSize: brickSize,
		useWicks:  useWicks,
	}
	return runTavRenko(open, high, low, close, volume, eng)
}

// RenkoPct computes percentage-of-anchor Renko bricks across OHLCV slices.
func RenkoPct(open, high, low, close, volume []float64, pct float64, useWicks bool) SyntheticBarSlice {
	if !synFinite(pct) || pct <= 0 {
		return SyntheticBarSlice{}
	}
	eng := &tavRenkoEngine{
		mode:     tavRenkoPct,
		pct:      pct,
		useWicks: useWicks,
	}
	return runTavRenko(open, high, low, close, volume, eng)
}

// RenkoATR computes causal Wilder-ATR Renko bricks using strictly prior completed bar ATR.
func RenkoATR(open, high, low, close, volume []float64, atrPeriod int, atrMult float64, useWicks bool) SyntheticBarSlice {
	if atrPeriod < 1 || !synFinite(atrMult) || atrMult <= 0 {
		return SyntheticBarSlice{}
	}
	eng := &tavRenkoEngine{
		mode:      tavRenkoATR,
		atrPeriod: atrPeriod,
		atrMult:   atrMult,
		useWicks:  useWicks,
	}
	return runTavRenko(open, high, low, close, volume, eng)
}

func runTavRangeBars(open, high, low, close, volume []float64, isPct bool, param float64) SyntheticBarSlice {
	var res SyntheticBarSlice
	if !synFinite(param) || param <= 0 {
		return res
	}
	n := len(close)
	if n == 0 {
		return res
	}

	hasActive := false
	var curOpen, curHigh, curLow, curClose float64
	var accVol float64
	var bricks []tavBrick

	activeRange := func() float64 {
		if isPct {
			return param * math.Abs(curOpen)
		}
		return param
	}

	feed := func(p float64) {
		if !hasActive {
			hasActive = true
			curOpen, curHigh, curLow, curClose = p, p, p, p
			return
		}
		if p > curClose {
			for {
				r := activeRange()
				if !synFinite(r) || r <= 0 {
					break
				}
				boundary := curLow + r
				if boundary <= curLow || p < boundary {
					break
				}
				bHigh := max(curHigh, boundary)
				bLow := curLow
				bOpen := min(max(curOpen, bLow), bHigh)
				bricks = append(bricks, tavBrick{open: bOpen, high: bHigh, low: bLow, close: boundary, dir: 1})
				curOpen, curHigh, curLow, curClose = boundary, boundary, boundary, boundary
			}
			if p > curHigh {
				curHigh = p
			}
			if p < curLow {
				curLow = p
			}
			curClose = p
		} else if p < curClose {
			for {
				r := activeRange()
				if !synFinite(r) || r <= 0 {
					break
				}
				boundary := curHigh - r
				if boundary >= curHigh || p > boundary {
					break
				}
				bHigh := curHigh
				bLow := min(curLow, boundary)
				bOpen := min(max(curOpen, bLow), bHigh)
				bricks = append(bricks, tavBrick{open: bOpen, high: bHigh, low: bLow, close: boundary, dir: -1})
				curOpen, curHigh, curLow, curClose = boundary, boundary, boundary, boundary
			}
			if p < curLow {
				curLow = p
			}
			if p > curHigh {
				curHigh = p
			}
			curClose = p
		}
	}

	for i := 0; i < n; i++ {
		o := sliceAtOrNaN(open, i)
		h := sliceAtOrNaN(high, i)
		l := sliceAtOrNaN(low, i)
		c := close[i]
		v := sliceAtOrZero(volume, i)
		if !synFinite(o) || !synFinite(h) || !synFinite(l) || !synFinite(c) {
			continue
		}
		bricks = bricks[:0]
		if c >= o {
			feed(o)
			feed(l)
			feed(h)
			feed(c)
		} else {
			feed(o)
			feed(h)
			feed(l)
			feed(c)
		}
		k := len(bricks)
		if k == 0 {
			accVol += v
			continue
		}
		vShare := v / float64(k)
		for j := range bricks {
			bricks[j].volume = vShare
			if j == 0 {
				bricks[j].volume += accVol
			}
		}
		accVol = 0
		appendBricks(&res, i, bricks)
	}
	return res
}

// RangeBars computes fixed-height Range Bars across OHLCV slices.
func RangeBars(open, high, low, close, volume []float64, rangeSize float64) SyntheticBarSlice {
	return runTavRangeBars(open, high, low, close, volume, false, rangeSize)
}

// RangeBarsPct computes percentage-height Range Bars (height = pct * |developingOpen|) across OHLCV slices.
func RangeBarsPct(open, high, low, close, volume []float64, pct float64) SyntheticBarSlice {
	return runTavRangeBars(open, high, low, close, volume, true, pct)
}

func runTavThresholdBars(open, high, low, close, volume, quote []float64, threshold float64, isDollar bool) SyntheticBarSlice {
	var res SyntheticBarSlice
	if !synFinite(threshold) || threshold <= 0 {
		return res
	}
	n := len(close)
	if n == 0 {
		return res
	}

	hasActive := false
	var curOpen, curHigh, curLow float64
	var curMetric, curVol, curQuote float64
	var bricks []tavBrick

	for i := 0; i < n; i++ {
		o := sliceAtOrNaN(open, i)
		h := sliceAtOrNaN(high, i)
		l := sliceAtOrNaN(low, i)
		c := close[i]
		if !synFinite(o) || !synFinite(h) || !synFinite(l) || !synFinite(c) {
			continue
		}
		vClean := sliceAtOrZero(volume, i)
		qClean := sliceAtOrZero(quote, i)
		if isDollar && qClean <= 0 && vClean > 0 && c > 0 {
			qClean = c * vClean
		}

		remMetric := vClean
		if isDollar {
			remMetric = qClean
		}

		if curMetric+remMetric < threshold {
			if !hasActive {
				if remMetric <= 0 {
					continue
				}
				hasActive = true
				curOpen, curHigh, curLow = o, h, l
			} else {
				if h > curHigh {
					curHigh = h
				}
				if l < curLow {
					curLow = l
				}
			}
			curMetric += remMetric
			curVol += vClean
			curQuote += qClean
			continue
		}

		if !hasActive {
			hasActive = true
			curOpen, curHigh, curLow = o, h, l
		} else {
			if h > curHigh {
				curHigh = h
			}
			if l < curLow {
				curLow = l
			}
		}

		remVol := vClean
		remQuote := qClean
		bricks = bricks[:0]

		for curMetric+remMetric >= threshold {
			need := threshold - curMetric
			if need < 0 {
				need = 0
			}
			frac := 0.0
			if remMetric > 0 {
				frac = min(1.0, need/remMetric)
			}
			takeVol := remVol * frac
			takeQuote := remQuote * frac

			bVol := curVol + takeVol
			bQuote := curQuote + takeQuote
			if isDollar {
				bQuote = threshold
			} else {
				bVol = threshold
			}

			dir := 0
			if c > curOpen {
				dir = 1
			} else if c < curOpen {
				dir = -1
			}
			bricks = append(bricks, tavBrick{
				open:   curOpen,
				high:   curHigh,
				low:    curLow,
				close:  c,
				volume: bVol,
				quote:  bQuote,
				dir:    dir,
			})

			prevRem := remMetric
			remMetric -= need
			if remMetric < 0 {
				remMetric = 0
			}
			remVol = max(0, remVol-takeVol)
			remQuote = max(0, remQuote-takeQuote)

			curMetric = 0
			curVol = 0
			curQuote = 0
			curOpen = c
			curHigh = h
			curLow = l

			if remMetric >= prevRem {
				break
			}
		}

		if remMetric > 0 {
			hasActive = true
			curMetric = remMetric
			curVol = remVol
			curQuote = remQuote
			curOpen = c
			curHigh = c
			curLow = c
		} else {
			hasActive = false
			curMetric = 0
			curVol = 0
			curQuote = 0
		}

		appendBricks(&res, i, bricks)
	}
	return res
}

// VolumeBars computes volume-clock synthetic bars every volumeThreshold volume units.
func VolumeBars(open, high, low, close, volume []float64, volumeThreshold float64) SyntheticBarSlice {
	return runTavThresholdBars(open, high, low, close, volume, nil, volumeThreshold, false)
}

// DollarBars computes quote-volume-clock synthetic bars every quoteThreshold units,
// falling back to close * volume when quote is nil or quote[i] <= 0 && volume[i] > 0.
func DollarBars(open, high, low, close, volume, quote []float64, quoteThreshold float64) SyntheticBarSlice {
	return runTavThresholdBars(open, high, low, close, volume, quote, quoteThreshold, true)
}
