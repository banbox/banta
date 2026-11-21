package banta

import (
	"math"
	"sync"
)

type syntheticBrick struct {
	open     float64
	high     float64
	low      float64
	close    float64
	volume   float64
	quote    float64
	buyVol   float64
	tradeNum int64
	dir      int
}

func newSyntheticBarEnv(timeframe string) *BarEnv {
	return &BarEnv{
		TimeFrame: timeframe,
		TFMSecs:   1,
		MaxCache:  1500,
		Data:      sync.Map{},
		Items:     make(map[int]*Series),
	}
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

func seriesLatestOrNaN(s *Series) float64 {
	if s == nil || s.Len() == 0 {
		return math.NaN()
	}
	return s.Get(0)
}

func seriesLatestOrZero(s *Series) float64 {
	if s == nil || s.Len() == 0 {
		return 0
	}
	v := s.Get(0)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

type brickClock struct {
	hasEmitted      bool
	lastBrickStopMS int64
}

func (c *brickClock) nextSpan(sourceBarMS int64) (int64, int64) {
	startMS := sourceBarMS
	if c.hasEmitted && c.lastBrickStopMS > startMS {
		startMS = c.lastBrickStopMS
	}
	stopMS := startMS + 1
	c.hasEmitted = true
	c.lastBrickStopMS = stopMS
	return startMS, stopMS
}

func emitBricksToEnv(env *BarEnv, clock *brickClock, barMS int64, bricks []syntheticBrick, callCB, fieldCB func(*BarEnv)) int {
	cb := callCB
	if cb == nil {
		cb = fieldCB
	}
	for i := range bricks {
		b := &bricks[i]
		startMS, stopMS := clock.nextSpan(barMS)
		env.OnBar2(startMS, stopMS, b.open, b.high, b.low, b.close, b.volume, b.quote, b.buyVol, b.tradeNum)
		if cb != nil {
			cb(env)
		}
	}
	return len(bricks)
}

type renkoMode int

const (
	renkoModeFixed renkoMode = iota
	renkoModePct
	renkoModeATR
)

/*
RenkoBuilder streams non-time-axis Renko bricks into an owned *BarEnv.

Modes:
  - NewRenkoFixed(brickSize): constant brick height.
  - NewRenkoPct(pct): percentage brick height pct * |currentAnchor| (re-evaluated per brick).
  - NewRenkoATR(atrPeriod, atrMult): dynamic brick height atrMult * prevATR using the strictly
    prior completed source bar's Wilder ATR (RMA of TR). Source bars before a positive Wilder ATR
    is ready warm up ATR without emitting bricks; once warmup produces a positive ATR on bar t,
    anchor initializes at bar t's close so subsequent bars evaluate without lookahead or stale backlog.
*/
type RenkoBuilder struct {
	OnBrick func(*BarEnv)

	env   *BarEnv
	clock brickClock

	mode      renkoMode
	brickSize float64
	pct       float64
	atrPeriod int
	atrMult   float64
	useWicks  bool

	anchored     bool
	anchor       float64
	dir          int
	curBrickSize float64
	pendingHigh  float64
	pendingLow   float64

	hasPrevClose   bool
	prevClose      float64
	hasATR         bool
	prevATR        float64
	atrWarmupCount int
	atrWarmupSum   float64
}

// NewRenkoFixed creates a fixed-size Renko brick builder.
func NewRenkoFixed(brickSize float64) *RenkoBuilder {
	sz := 0.0
	if synFinite(brickSize) && brickSize > 0 {
		sz = brickSize
	}
	return &RenkoBuilder{
		env:          newSyntheticBarEnv("renko"),
		mode:         renkoModeFixed,
		brickSize:    brickSize,
		curBrickSize: sz,
	}
}

// NewRenkoPct creates a percentage-of-anchor Renko brick builder (e.g. pct = 0.005 for 0.5%).
func NewRenkoPct(pct float64) *RenkoBuilder {
	return &RenkoBuilder{
		env:  newSyntheticBarEnv("renko"),
		mode: renkoModePct,
		pct:  pct,
	}
}

// NewRenkoATR creates a causal Wilder-ATR Renko brick builder using strictly prior completed bar ATR.
func NewRenkoATR(atrPeriod int, atrMult float64) *RenkoBuilder {
	return &RenkoBuilder{
		env:       newSyntheticBarEnv("renko"),
		mode:      renkoModeATR,
		atrPeriod: atrPeriod,
		atrMult:   atrMult,
	}
}

// WithWicks toggles intrabar wick path processing (default false = classic close-only bricks).
func (b *RenkoBuilder) WithWicks(useWicks bool) *RenkoBuilder {
	b.useWicks = useWicks
	return b
}

// Env returns the synthetic *BarEnv populated by emitted bricks.
func (b *RenkoBuilder) Env() *BarEnv {
	return b.env
}

// BrickDir returns the latest emitted brick direction (+1 up, -1 down, 0 before first brick).
func (b *RenkoBuilder) BrickDir() int {
	return b.dir
}

// BrickSize returns the current active brick height (0 before percentage/ATR anchor is ready).
func (b *RenkoBuilder) BrickSize() float64 {
	return b.curBrickSize
}

// Clone deep-copies the builder and its underlying synthetic *BarEnv.
func (b *RenkoBuilder) Clone() *RenkoBuilder {
	if b == nil {
		return nil
	}
	cp := *b
	if b.env != nil {
		cp.env = b.env.Clone()
	}
	return &cp
}

func (b *RenkoBuilder) validConfig() bool {
	switch b.mode {
	case renkoModeFixed:
		return synFinite(b.brickSize) && b.brickSize > 0
	case renkoModePct:
		return synFinite(b.pct) && b.pct > 0
	case renkoModeATR:
		return b.atrPeriod >= 1 && synFinite(b.atrMult) && b.atrMult > 0
	default:
		return false
	}
}

func (b *RenkoBuilder) stepBrickSize(barATRSize float64) float64 {
	switch b.mode {
	case renkoModeFixed:
		return b.brickSize
	case renkoModePct:
		return b.pct * math.Abs(b.anchor)
	case renkoModeATR:
		return barATRSize
	default:
		return 0
	}
}

func (b *RenkoBuilder) feedPrice(p, barATRSize float64, out *[]syntheticBrick) {
	for {
		sz := b.stepBrickSize(barATRSize)
		if !synFinite(sz) || sz <= 0 {
			break
		}
		b.curBrickSize = sz

		if b.dir == 0 {
			upTarget := b.anchor + sz
			dnTarget := b.anchor - sz
			if p >= upTarget && upTarget > b.anchor {
				bOpen, bClose := b.anchor, upTarget
				bHigh, bLow := bClose, bOpen
				if b.useWicks {
					bHigh = max(bClose, b.pendingHigh)
					bLow = min(bOpen, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				b.anchor = bClose
				b.dir = 1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			if p <= dnTarget && dnTarget < b.anchor {
				bOpen, bClose := b.anchor, dnTarget
				bHigh, bLow := bOpen, bClose
				if b.useWicks {
					bHigh = max(bOpen, b.pendingHigh)
					bLow = min(bClose, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				b.anchor = bClose
				b.dir = -1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			break
		} else if b.dir == 1 {
			contTarget := b.anchor + sz
			revTarget := b.anchor - 2*sz
			if p >= contTarget && contTarget > b.anchor {
				bOpen, bClose := b.anchor, contTarget
				bHigh, bLow := bClose, bOpen
				if b.useWicks {
					bHigh = max(bClose, b.pendingHigh)
					bLow = min(bOpen, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				b.anchor = bClose
				b.dir = 1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			if p <= revTarget && revTarget < b.anchor-sz {
				bOpen, bClose := b.anchor-sz, revTarget
				bHigh, bLow := bOpen, bClose
				if b.useWicks {
					bHigh = max(bOpen, b.pendingHigh)
					bLow = min(bClose, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				b.anchor = bClose
				b.dir = -1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			break
		} else {
			contTarget := b.anchor - sz
			revTarget := b.anchor + 2*sz
			if p <= contTarget && contTarget < b.anchor {
				bOpen, bClose := b.anchor, contTarget
				bHigh, bLow := bOpen, bClose
				if b.useWicks {
					bHigh = max(bOpen, b.pendingHigh)
					bLow = min(bClose, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
				b.anchor = bClose
				b.dir = -1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			if p >= revTarget && revTarget > b.anchor+sz {
				bOpen, bClose := b.anchor+sz, revTarget
				bHigh, bLow := bClose, bOpen
				if b.useWicks {
					bHigh = max(bClose, b.pendingHigh)
					bLow = min(bOpen, b.pendingLow)
				}
				*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
				b.anchor = bClose
				b.dir = 1
				b.pendingHigh = bClose
				b.pendingLow = bClose
				continue
			}
			break
		}
	}

	if p > b.pendingHigh {
		b.pendingHigh = p
	}
	if p < b.pendingLow {
		b.pendingLow = p
	}
	if b.mode == renkoModePct {
		b.curBrickSize = b.pct * math.Abs(b.anchor)
	}
}

func (b *RenkoBuilder) advanceATR(high, low, close float64) {
	if !b.hasPrevClose {
		b.prevClose = close
		b.hasPrevClose = true
		return
	}
	tr := max(high-low, max(math.Abs(high-b.prevClose), math.Abs(low-b.prevClose)))
	b.prevClose = close
	if !b.hasATR {
		b.atrWarmupCount++
		b.atrWarmupSum += tr
		if b.atrWarmupCount >= b.atrPeriod {
			b.prevATR = b.atrWarmupSum / float64(b.atrPeriod)
			b.hasATR = true
		}
	} else {
		alpha := 1.0 / float64(b.atrPeriod)
		b.prevATR = alpha*tr + (1.0-alpha)*b.prevATR
	}
	if b.hasATR && b.prevATR > 0 {
		b.curBrickSize = b.atrMult * b.prevATR
		if !b.anchored {
			b.anchor = close
			b.pendingHigh = close
			b.pendingLow = close
			b.anchored = true
		}
	}
}

// Update processes one source candle, emitting 0..k Renko bricks and invoking onBrick after each brick.
func (b *RenkoBuilder) Update(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64, onBrick func(*BarEnv)) int {
	if b == nil || !b.validConfig() {
		return 0
	}
	if b.useWicks {
		if !synFinite(open) || !synFinite(high) || !synFinite(low) || !synFinite(close) {
			return 0
		}
	} else if b.mode == renkoModeATR {
		if !synFinite(high) || !synFinite(low) || !synFinite(close) {
			return 0
		}
	} else {
		if !synFinite(close) {
			return 0
		}
	}

	var bricks []syntheticBrick
	if b.mode == renkoModeATR {
		if b.anchored && b.hasATR && b.prevATR > 0 {
			barATRSize := b.atrMult * b.prevATR
			if b.useWicks {
				if close >= open {
					b.feedPrice(low, barATRSize, &bricks)
					b.feedPrice(high, barATRSize, &bricks)
					b.feedPrice(close, barATRSize, &bricks)
				} else {
					b.feedPrice(high, barATRSize, &bricks)
					b.feedPrice(low, barATRSize, &bricks)
					b.feedPrice(close, barATRSize, &bricks)
				}
			} else {
				b.feedPrice(close, barATRSize, &bricks)
			}
		}
		b.advanceATR(high, low, close)
	} else {
		if !b.anchored {
			if b.useWicks {
				b.anchor = open
				b.pendingHigh = open
				b.pendingLow = open
				b.anchored = true
				if b.mode == renkoModePct {
					b.curBrickSize = b.pct * math.Abs(b.anchor)
				}
				if close >= open {
					b.feedPrice(low, 0, &bricks)
					b.feedPrice(high, 0, &bricks)
					b.feedPrice(close, 0, &bricks)
				} else {
					b.feedPrice(high, 0, &bricks)
					b.feedPrice(low, 0, &bricks)
					b.feedPrice(close, 0, &bricks)
				}
			} else {
				b.anchor = close
				b.pendingHigh = close
				b.pendingLow = close
				b.anchored = true
				if b.mode == renkoModePct {
					b.curBrickSize = b.pct * math.Abs(b.anchor)
				}
				return 0
			}
		} else {
			if b.useWicks {
				if close >= open {
					b.feedPrice(low, 0, &bricks)
					b.feedPrice(high, 0, &bricks)
					b.feedPrice(close, 0, &bricks)
				} else {
					b.feedPrice(high, 0, &bricks)
					b.feedPrice(low, 0, &bricks)
					b.feedPrice(close, 0, &bricks)
				}
			} else {
				b.feedPrice(close, 0, &bricks)
			}
		}
	}

	k := len(bricks)
	if k == 0 {
		return 0
	}
	vPart := cleanNonNegVal(volume) / float64(k)
	qPart := cleanNonNegVal(quote) / float64(k)
	bvPart := cleanNonNegVal(buyVol) / float64(k)
	var baseTrades, remTrades int64
	if tradeNum > 0 {
		baseTrades = tradeNum / int64(k)
		remTrades = tradeNum % int64(k)
	}
	for i := range bricks {
		bricks[i].volume = vPart
		bricks[i].quote = qPart
		bricks[i].buyVol = bvPart
		bricks[i].tradeNum = baseTrades
		if int64(i) < remTrades {
			bricks[i].tradeNum++
		}
	}
	return emitBricksToEnv(b.env, &b.clock, barMS, bricks, onBrick, b.OnBrick)
}

// UpdateFromEnv reads the latest bar from src and feeds it to Update.
func (b *RenkoBuilder) UpdateFromEnv(src *BarEnv, onBrick func(*BarEnv)) int {
	if b == nil || src == nil || src.Close == nil || src.Close.Len() == 0 {
		return 0
	}
	return b.Update(
		src.TimeStart,
		seriesLatestOrNaN(src.Open),
		seriesLatestOrNaN(src.High),
		seriesLatestOrNaN(src.Low),
		seriesLatestOrNaN(src.Close),
		seriesLatestOrZero(src.Volume),
		seriesLatestOrZero(src.Quote),
		seriesLatestOrZero(src.BuyVolume),
		int64(math.Round(seriesLatestOrZero(src.TradeNum))),
		onBrick,
	)
}

// Step processes one source candle without a per-call callback (still invoking b.OnBrick if set).
func (b *RenkoBuilder) Step(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64) int {
	return b.Update(barMS, open, high, low, close, volume, quote, buyVol, tradeNum, nil)
}

// StepFromEnv reads the latest bar from src without a per-call callback (still invoking b.OnBrick if set).
func (b *RenkoBuilder) StepFromEnv(src *BarEnv) int {
	return b.UpdateFromEnv(src, nil)
}

/*
RangeBarBuilder streams fixed-height or percentage-height Range Bars into an owned *BarEnv.

Intrabar path order:
  - close >= open: open -> low -> high -> close
  - close < open:  open -> high -> low -> close
*/
type RangeBarBuilder struct {
	OnBrick func(*BarEnv)

	env   *BarEnv
	clock brickClock

	isPct     bool
	rangeSize float64
	pct       float64

	hasActive    bool
	curOpen      float64
	curHigh      float64
	curLow       float64
	curClose     float64
	curRangeSize float64
	lastDir      int

	accVol    float64
	accQuote  float64
	accBuyVol float64
	accTrades int64
}

// NewRangeBarBuilder creates a fixed-height Range Bar builder.
func NewRangeBarBuilder(rangeSize float64) *RangeBarBuilder {
	sz := 0.0
	if synFinite(rangeSize) && rangeSize > 0 {
		sz = rangeSize
	}
	return &RangeBarBuilder{
		env:          newSyntheticBarEnv("range"),
		isPct:        false,
		rangeSize:    rangeSize,
		curRangeSize: sz,
	}
}

// NewRangeBarPct creates a percentage-height Range Bar builder (height = pct * |developingOpen|).
func NewRangeBarPct(pct float64) *RangeBarBuilder {
	return &RangeBarBuilder{
		env:   newSyntheticBarEnv("range"),
		isPct: true,
		pct:   pct,
	}
}

// Env returns the synthetic *BarEnv populated by emitted Range Bars.
func (b *RangeBarBuilder) Env() *BarEnv {
	return b.env
}

// RangeSize returns the current active range bar height.
func (b *RangeBarBuilder) RangeSize() float64 {
	return b.curRangeSize
}

// BarDir returns the latest emitted range bar direction (+1 bull, -1 bear, 0 before first bar).
func (b *RangeBarBuilder) BarDir() int {
	return b.lastDir
}

// Clone deep-copies the builder and its underlying synthetic *BarEnv.
func (b *RangeBarBuilder) Clone() *RangeBarBuilder {
	if b == nil {
		return nil
	}
	cp := *b
	if b.env != nil {
		cp.env = b.env.Clone()
	}
	return &cp
}

func (b *RangeBarBuilder) validConfig() bool {
	if b.isPct {
		return synFinite(b.pct) && b.pct > 0
	}
	return synFinite(b.rangeSize) && b.rangeSize > 0
}

func (b *RangeBarBuilder) activeRange() float64 {
	if b.isPct {
		return b.pct * math.Abs(b.curOpen)
	}
	return b.rangeSize
}

func (b *RangeBarBuilder) feedPrice(p float64, out *[]syntheticBrick) {
	if !b.hasActive {
		b.hasActive = true
		b.curOpen = p
		b.curHigh = p
		b.curLow = p
		b.curClose = p
		b.curRangeSize = b.activeRange()
		return
	}

	if p > b.curClose {
		for {
			r := b.activeRange()
			if !synFinite(r) || r <= 0 {
				break
			}
			b.curRangeSize = r
			boundary := b.curLow + r
			if boundary <= b.curLow || p < boundary {
				break
			}
			bHigh := max(b.curHigh, boundary)
			bLow := b.curLow
			bOpen := min(max(b.curOpen, bLow), bHigh)
			bClose := boundary
			*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: 1})
			b.lastDir = 1
			b.curOpen = boundary
			b.curHigh = boundary
			b.curLow = boundary
			b.curClose = boundary
			b.curRangeSize = b.activeRange()
		}
		if p > b.curHigh {
			b.curHigh = p
		}
		if p < b.curLow {
			b.curLow = p
		}
		b.curClose = p
	} else if p < b.curClose {
		for {
			r := b.activeRange()
			if !synFinite(r) || r <= 0 {
				break
			}
			b.curRangeSize = r
			boundary := b.curHigh - r
			if boundary >= b.curHigh || p > boundary {
				break
			}
			bHigh := b.curHigh
			bLow := min(b.curLow, boundary)
			bOpen := min(max(b.curOpen, bLow), bHigh)
			bClose := boundary
			*out = append(*out, syntheticBrick{open: bOpen, high: bHigh, low: bLow, close: bClose, dir: -1})
			b.lastDir = -1
			b.curOpen = boundary
			b.curHigh = boundary
			b.curLow = boundary
			b.curClose = boundary
			b.curRangeSize = b.activeRange()
		}
		if p < b.curLow {
			b.curLow = p
		}
		if p > b.curHigh {
			b.curHigh = p
		}
		b.curClose = p
	}
}

// Update walks the source candle's intrabar path, emitting completed Range Bars and invoking onBrick per bar.
func (b *RangeBarBuilder) Update(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64, onBrick func(*BarEnv)) int {
	if b == nil || !b.validConfig() {
		return 0
	}
	if !synFinite(open) || !synFinite(high) || !synFinite(low) || !synFinite(close) {
		return 0
	}

	var path [4]float64
	if close >= open {
		path = [4]float64{open, low, high, close}
	} else {
		path = [4]float64{open, high, low, close}
	}

	var bricks []syntheticBrick
	for _, p := range path {
		b.feedPrice(p, &bricks)
	}

	vClean := cleanNonNegVal(volume)
	qClean := cleanNonNegVal(quote)
	bvClean := cleanNonNegVal(buyVol)
	var tClean int64
	if tradeNum > 0 {
		tClean = tradeNum
	}

	k := len(bricks)
	if k == 0 {
		b.accVol += vClean
		b.accQuote += qClean
		b.accBuyVol += bvClean
		b.accTrades += tClean
		return 0
	}

	vShare := vClean / float64(k)
	qShare := qClean / float64(k)
	bvShare := bvClean / float64(k)
	baseTrades := tClean / int64(k)
	remTrades := tClean % int64(k)

	for i := range bricks {
		bricks[i].volume = vShare
		bricks[i].quote = qShare
		bricks[i].buyVol = bvShare
		bricks[i].tradeNum = baseTrades
		if int64(i) < remTrades {
			bricks[i].tradeNum++
		}
		if i == 0 {
			bricks[i].volume += b.accVol
			bricks[i].quote += b.accQuote
			bricks[i].buyVol += b.accBuyVol
			bricks[i].tradeNum += b.accTrades
		}
	}
	b.accVol = 0
	b.accQuote = 0
	b.accBuyVol = 0
	b.accTrades = 0

	return emitBricksToEnv(b.env, &b.clock, barMS, bricks, onBrick, b.OnBrick)
}

// UpdateFromEnv reads the latest bar from src and feeds it to Update.
func (b *RangeBarBuilder) UpdateFromEnv(src *BarEnv, onBrick func(*BarEnv)) int {
	if b == nil || src == nil || src.Close == nil || src.Close.Len() == 0 {
		return 0
	}
	return b.Update(
		src.TimeStart,
		seriesLatestOrNaN(src.Open),
		seriesLatestOrNaN(src.High),
		seriesLatestOrNaN(src.Low),
		seriesLatestOrNaN(src.Close),
		seriesLatestOrZero(src.Volume),
		seriesLatestOrZero(src.Quote),
		seriesLatestOrZero(src.BuyVolume),
		int64(math.Round(seriesLatestOrZero(src.TradeNum))),
		onBrick,
	)
}

// Step processes one source candle without a per-call callback (still invoking b.OnBrick if set).
func (b *RangeBarBuilder) Step(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64) int {
	return b.Update(barMS, open, high, low, close, volume, quote, buyVol, tradeNum, nil)
}

// StepFromEnv reads the latest bar from src without a per-call callback (still invoking b.OnBrick if set).
func (b *RangeBarBuilder) StepFromEnv(src *BarEnv) int {
	return b.UpdateFromEnv(src, nil)
}

type thresholdAccum struct {
	threshold float64
	isDollar  bool

	hasActive bool
	curOpen   float64
	curHigh   float64
	curLow    float64
	curClose  float64
	curMetric float64
	curVol    float64
	curQuote  float64
	curBuyVol float64
	curTrades float64
}

func (a *thresholdAccum) step(open, high, low, close, volume, quote, buyVol float64, tradeNum int64) []syntheticBrick {
	if !synFinite(a.threshold) || a.threshold <= 0 {
		return nil
	}
	if !synFinite(open) || !synFinite(high) || !synFinite(low) || !synFinite(close) {
		return nil
	}

	vClean := cleanNonNegVal(volume)
	qClean := cleanNonNegVal(quote)
	if a.isDollar && qClean <= 0 && vClean > 0 && close > 0 {
		qClean = close * vClean
	}
	bvClean := cleanNonNegVal(buyVol)
	tClean := 0.0
	if tradeNum > 0 {
		tClean = float64(tradeNum)
	}

	remMetric := vClean
	if a.isDollar {
		remMetric = qClean
	}

	if a.curMetric+remMetric < a.threshold {
		if !a.hasActive {
			if remMetric <= 0 {
				return nil
			}
			a.hasActive = true
			a.curOpen = open
			a.curHigh = high
			a.curLow = low
			a.curClose = close
		} else {
			if high > a.curHigh {
				a.curHigh = high
			}
			if low < a.curLow {
				a.curLow = low
			}
			a.curClose = close
		}
		a.curMetric += remMetric
		a.curVol += vClean
		a.curQuote += qClean
		a.curBuyVol += bvClean
		a.curTrades += tClean
		return nil
	}

	if !a.hasActive {
		a.hasActive = true
		a.curOpen = open
		a.curHigh = high
		a.curLow = low
		a.curClose = close
	} else {
		if high > a.curHigh {
			a.curHigh = high
		}
		if low < a.curLow {
			a.curLow = low
		}
		a.curClose = close
	}

	remVol := vClean
	remQuote := qClean
	remBuyVol := bvClean
	remTrades := tClean

	var bricks []syntheticBrick
	for a.curMetric+remMetric >= a.threshold {
		need := a.threshold - a.curMetric
		if need < 0 {
			need = 0
		}
		frac := 0.0
		if remMetric > 0 {
			frac = min(1.0, need/remMetric)
		}
		takeVol := remVol * frac
		takeQuote := remQuote * frac
		takeBuyVol := remBuyVol * frac
		takeTrades := remTrades * frac

		bVol := a.curVol + takeVol
		bQuote := a.curQuote + takeQuote
		if a.isDollar {
			bQuote = a.threshold
		} else {
			bVol = a.threshold
		}
		bBuyVol := a.curBuyVol + takeBuyVol
		bTrades := int64(math.Round(a.curTrades + takeTrades))

		dir := 0
		if close > a.curOpen {
			dir = 1
		} else if close < a.curOpen {
			dir = -1
		}
		bricks = append(bricks, syntheticBrick{
			open:     a.curOpen,
			high:     a.curHigh,
			low:      a.curLow,
			close:    close,
			volume:   bVol,
			quote:    bQuote,
			buyVol:   bBuyVol,
			tradeNum: bTrades,
			dir:      dir,
		})

		prevRem := remMetric
		remMetric -= need
		if remMetric < 0 {
			remMetric = 0
		}
		remVol = max(0, remVol-takeVol)
		remQuote = max(0, remQuote-takeQuote)
		remBuyVol = max(0, remBuyVol-takeBuyVol)
		remTrades = max(0, remTrades-takeTrades)

		a.curMetric = 0
		a.curVol = 0
		a.curQuote = 0
		a.curBuyVol = 0
		a.curTrades = 0

		a.curOpen = close
		a.curHigh = high
		a.curLow = low
		a.curClose = close

		if remMetric >= prevRem {
			break
		}
	}

	if remMetric > 0 {
		a.hasActive = true
		a.curMetric = remMetric
		a.curVol = remVol
		a.curQuote = remQuote
		a.curBuyVol = remBuyVol
		a.curTrades = remTrades
		a.curOpen = close
		a.curHigh = close
		a.curLow = close
		a.curClose = close
	} else {
		a.hasActive = false
		a.curMetric = 0
		a.curVol = 0
		a.curQuote = 0
		a.curBuyVol = 0
		a.curTrades = 0
	}

	return bricks
}

// VolumeBarBuilder accumulates OHLCV across source candles and emits synthetic bars every volumeThreshold units.
type VolumeBarBuilder struct {
	OnBrick func(*BarEnv)

	env   *BarEnv
	clock brickClock
	acc   thresholdAccum
}

// NewVolumeBarBuilder creates a volume-clock synthetic bar builder.
func NewVolumeBarBuilder(volumeThreshold float64) *VolumeBarBuilder {
	return &VolumeBarBuilder{
		env: newSyntheticBarEnv("vol"),
		acc: thresholdAccum{
			threshold: volumeThreshold,
			isDollar:  false,
		},
	}
}

// Env returns the synthetic *BarEnv populated by emitted Volume Bars.
func (b *VolumeBarBuilder) Env() *BarEnv {
	return b.env
}

// Threshold returns the configured volume threshold per synthetic bar.
func (b *VolumeBarBuilder) Threshold() float64 {
	return b.acc.threshold
}

// PendingVolume returns the un-emitted remainder volume currently accumulated.
func (b *VolumeBarBuilder) PendingVolume() float64 {
	return b.acc.curMetric
}

// Clone deep-copies the builder and its underlying synthetic *BarEnv.
func (b *VolumeBarBuilder) Clone() *VolumeBarBuilder {
	if b == nil {
		return nil
	}
	cp := *b
	if b.env != nil {
		cp.env = b.env.Clone()
	}
	return &cp
}

// Update accumulates one source candle and emits 0..k Volume Bars, invoking onBrick after each emission.
func (b *VolumeBarBuilder) Update(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64, onBrick func(*BarEnv)) int {
	if b == nil {
		return 0
	}
	bricks := b.acc.step(open, high, low, close, volume, quote, buyVol, tradeNum)
	if len(bricks) == 0 {
		return 0
	}
	return emitBricksToEnv(b.env, &b.clock, barMS, bricks, onBrick, b.OnBrick)
}

// UpdateFromEnv reads the latest bar from src and feeds it to Update.
func (b *VolumeBarBuilder) UpdateFromEnv(src *BarEnv, onBrick func(*BarEnv)) int {
	if b == nil || src == nil || src.Close == nil || src.Close.Len() == 0 {
		return 0
	}
	return b.Update(
		src.TimeStart,
		seriesLatestOrNaN(src.Open),
		seriesLatestOrNaN(src.High),
		seriesLatestOrNaN(src.Low),
		seriesLatestOrNaN(src.Close),
		seriesLatestOrZero(src.Volume),
		seriesLatestOrZero(src.Quote),
		seriesLatestOrZero(src.BuyVolume),
		int64(math.Round(seriesLatestOrZero(src.TradeNum))),
		onBrick,
	)
}

// Step processes one source candle without a per-call callback (still invoking b.OnBrick if set).
func (b *VolumeBarBuilder) Step(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64) int {
	return b.Update(barMS, open, high, low, close, volume, quote, buyVol, tradeNum, nil)
}

// StepFromEnv reads the latest bar from src without a per-call callback (still invoking b.OnBrick if set).
func (b *VolumeBarBuilder) StepFromEnv(src *BarEnv) int {
	return b.UpdateFromEnv(src, nil)
}

/*
DollarBarBuilder accumulates OHLCV across source candles and emits synthetic bars every quoteThreshold
quote-volume units (falling back to close * volume when quote <= 0 && volume > 0).
*/
type DollarBarBuilder struct {
	OnBrick func(*BarEnv)

	env   *BarEnv
	clock brickClock
	acc   thresholdAccum
}

// NewDollarBarBuilder creates a dollar/quote-volume-clock synthetic bar builder.
func NewDollarBarBuilder(quoteThreshold float64) *DollarBarBuilder {
	return &DollarBarBuilder{
		env: newSyntheticBarEnv("dollar"),
		acc: thresholdAccum{
			threshold: quoteThreshold,
			isDollar:  true,
		},
	}
}

// Env returns the synthetic *BarEnv populated by emitted Dollar Bars.
func (b *DollarBarBuilder) Env() *BarEnv {
	return b.env
}

// Threshold returns the configured quote-volume threshold per synthetic bar.
func (b *DollarBarBuilder) Threshold() float64 {
	return b.acc.threshold
}

// PendingQuote returns the un-emitted remainder quote volume currently accumulated.
func (b *DollarBarBuilder) PendingQuote() float64 {
	return b.acc.curMetric
}

// Clone deep-copies the builder and its underlying synthetic *BarEnv.
func (b *DollarBarBuilder) Clone() *DollarBarBuilder {
	if b == nil {
		return nil
	}
	cp := *b
	if b.env != nil {
		cp.env = b.env.Clone()
	}
	return &cp
}

// Update accumulates one source candle and emits 0..k Dollar Bars, invoking onBrick after each emission.
func (b *DollarBarBuilder) Update(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64, onBrick func(*BarEnv)) int {
	if b == nil {
		return 0
	}
	bricks := b.acc.step(open, high, low, close, volume, quote, buyVol, tradeNum)
	if len(bricks) == 0 {
		return 0
	}
	return emitBricksToEnv(b.env, &b.clock, barMS, bricks, onBrick, b.OnBrick)
}

// UpdateFromEnv reads the latest bar from src and feeds it to Update.
func (b *DollarBarBuilder) UpdateFromEnv(src *BarEnv, onBrick func(*BarEnv)) int {
	if b == nil || src == nil || src.Close == nil || src.Close.Len() == 0 {
		return 0
	}
	return b.Update(
		src.TimeStart,
		seriesLatestOrNaN(src.Open),
		seriesLatestOrNaN(src.High),
		seriesLatestOrNaN(src.Low),
		seriesLatestOrNaN(src.Close),
		seriesLatestOrZero(src.Volume),
		seriesLatestOrZero(src.Quote),
		seriesLatestOrZero(src.BuyVolume),
		int64(math.Round(seriesLatestOrZero(src.TradeNum))),
		onBrick,
	)
}

// Step processes one source candle without a per-call callback (still invoking b.OnBrick if set).
func (b *DollarBarBuilder) Step(barMS int64, open, high, low, close, volume, quote, buyVol float64, tradeNum int64) int {
	return b.Update(barMS, open, high, low, close, volume, quote, buyVol, tradeNum, nil)
}

// StepFromEnv reads the latest bar from src without a per-call callback (still invoking b.OnBrick if set).
func (b *DollarBarBuilder) StepFromEnv(src *BarEnv) int {
	return b.UpdateFromEnv(src, nil)
}
