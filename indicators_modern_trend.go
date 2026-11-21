package banta

import "math"

type chandelierState struct {
	longStop  float64
	shortStop float64
	prevClose float64
	dir       float64
	init      bool
}

type shiftBufState struct {
	buf []float64
}

type fractalState struct {
	highs []float64
	lows  []float64
}

type vortexState struct {
	vmP     []float64
	vmM     []float64
	trs     []float64
	sumP    float64
	sumM    float64
	sumTR   float64
	prevH   float64
	prevL   float64
	prevC   float64
	hasPrev bool
}

type qqeState struct {
	prevRsiMa     float64
	longBand      float64
	shortBand     float64
	lastBandRsiMa float64
	dir           float64
	hasPrevRsiMa  bool
	bandInit      bool
}

type sslState struct {
	hlv int
}

type waeState struct {
	prevMacd float64
	hasPrev  bool
}

type mcginleyState struct {
	md     float64
	hasVal bool
}

type rvpState struct {
	hs []float64
	ls []float64
	cs []float64
	vs []float64
}

// ChandelierExit computes Chuck LeBeau / Everget Chandelier Exit:
// longStop = ratcheted Highest(high, period) - mult*ATR(period),
// shortStop = ratcheted Lowest(low, period) + mult*ATR(period),
// and dir (+1 bullish, -1 bearish, NaN during warmup).
func ChandelierExit(high, low, close *Series, period int, mult float64) (*Series, *Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period), fkey(mult))
	lsOut := close.To("_ce_long", k)
	ssOut := close.To("_ce_short", k)
	dirOut := close.To("_ce_dir", k)
	if lsOut.Cached() {
		return lsOut, ssOut, dirOut
	}
	if period < 1 || math.IsNaN(mult) {
		lsOut.Append(math.NaN())
		ssOut.Append(math.NaN())
		dirOut.Append(math.NaN())
		return lsOut, ssOut, dirOut
	}
	sta, _ := lsOut.More.(*chandelierState)
	if sta == nil {
		sta = &chandelierState{prevClose: math.NaN(), dir: 1.0}
		lsOut.More = sta
		lsOut.DupMore = func(more interface{}) interface{} {
			cp := *more.(*chandelierState)
			return &cp
		}
	}
	hh := Highest(high, period).Get(0)
	ll := Lowest(low, period).Get(0)
	atr := ATR(high, low, close, period).Get(0)
	c := close.Get(0)
	if math.IsNaN(hh) || math.IsNaN(ll) || math.IsNaN(atr) || math.IsNaN(c) {
		if !math.IsNaN(c) {
			sta.prevClose = c
		}
		lsOut.Append(math.NaN())
		ssOut.Append(math.NaN())
		dirOut.Append(math.NaN())
		return lsOut, ssOut, dirOut
	}
	rawLong := hh - mult*atr
	rawShort := ll + mult*atr
	prevLS := rawLong
	prevSS := rawShort
	if sta.init {
		prevLS = sta.longStop
		prevSS = sta.shortStop
		if !math.IsNaN(sta.prevClose) {
			if sta.prevClose > prevLS {
				rawLong = math.Max(rawLong, prevLS)
			}
			if sta.prevClose < prevSS {
				rawShort = math.Min(rawShort, prevSS)
			}
		}
	}
	if c > prevSS {
		sta.dir = 1.0
	} else if c < prevLS {
		sta.dir = -1.0
	} else if !sta.init {
		sta.dir = 1.0
	}
	sta.longStop = rawLong
	sta.shortStop = rawShort
	sta.prevClose = c
	sta.init = true
	lsOut.Append(rawLong)
	ssOut.Append(rawShort)
	dirOut.Append(sta.dir)
	return lsOut, ssOut, dirOut
}

// SqueezeMomentum computes LazyBear's TTM Squeeze Momentum:
// mom = LinReg(close - avg(avg(Highest(high, kcLen), Lowest(low, kcLen)), SMA(close, kcLen)), kcLen)
// and sqz (1.0 when Bollinger Bands are strictly inside Keltner Channels, 0.0 otherwise).
func SqueezeMomentum(high, low, close *Series, bbLen int, bbMult float64, kcLen int, kcMult float64) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(bbLen), fkey(bbMult), ikey(kcLen), fkey(kcMult))
	momOut := close.To("_sqzmom_val", k)
	sqzOut := close.To("_sqzmom_sqz", k)
	if momOut.Cached() {
		return momOut, sqzOut
	}
	if bbLen < 1 || kcLen < 1 || math.IsNaN(bbMult) || math.IsNaN(kcMult) {
		momOut.Append(math.NaN())
		sqzOut.Append(math.NaN())
		return momOut, sqzOut
	}
	bbUp, _, bbLow := BBANDS(close, bbLen, bbMult, bbMult)
	kcMA := SMA(close, kcLen)
	kcRange := SMA(TR(high, low, close), kcLen)
	hh := Highest(high, kcLen)
	ll := Lowest(low, kcLen)

	kd := pkey(ikey(high.ID), ikey(low.ID), ikey(kcLen))
	deltaSer := close.To("_sqzmom_delta", kd)
	if !deltaSer.Cached() {
		c, hhv, llv, mav := close.Get(0), hh.Get(0), ll.Get(0), kcMA.Get(0)
		if math.IsNaN(c) || math.IsNaN(hhv) || math.IsNaN(llv) || math.IsNaN(mav) {
			deltaSer.Append(math.NaN())
		} else {
			baseline := ((hhv+llv)*0.5 + mav) * 0.5
			deltaSer.Append(c - baseline)
		}
	}
	momVal := LinReg(deltaSer, kcLen).Get(0)

	bu, bl := bbUp.Get(0), bbLow.Get(0)
	km, kr := kcMA.Get(0), kcRange.Get(0)
	sqzVal := math.NaN()
	if !math.IsNaN(bu) && !math.IsNaN(bl) && !math.IsNaN(km) && !math.IsNaN(kr) {
		kcUp := km + kcMult*kr
		kcLow := km - kcMult*kr
		if bl > kcLow && bu < kcUp {
			sqzVal = 1.0
		} else {
			sqzVal = 0.0
		}
	}
	momOut.Append(momVal)
	sqzOut.Append(sqzVal)
	return momOut, sqzOut
}

// Alligator computes Bill Williams' Alligator lines (jaw, teeth, lips) using
// SMMA (RMA) of src shifted forward causally by (jawOff, teethOff, lipsOff) bars.
func Alligator(src *Series, jawLen, teethLen, lipsLen, jawOff, teethOff, lipsOff int) (*Series, *Series, *Series) {
	k := pkey(ikey(jawLen), ikey(teethLen), ikey(lipsLen), ikey(jawOff), ikey(teethOff), ikey(lipsOff))
	jawOut := src.To("_allig_jaw", k)
	teethOut := src.To("_allig_teeth", k)
	lipsOut := src.To("_allig_lips", k)
	if jawOut.Cached() {
		return jawOut, teethOut, lipsOut
	}
	if jawLen < 1 || teethLen < 1 || lipsLen < 1 || jawOff < 0 || teethOff < 0 || lipsOff < 0 {
		jawOut.Append(math.NaN())
		teethOut.Append(math.NaN())
		lipsOut.Append(math.NaN())
		return jawOut, teethOut, lipsOut
	}
	jawRaw := RMA(src, jawLen).Get(0)
	teethRaw := RMA(src, teethLen).Get(0)
	lipsRaw := RMA(src, lipsLen).Get(0)
	appendShifted(jawOut, jawRaw, jawOff)
	appendShifted(teethOut, teethRaw, teethOff)
	appendShifted(lipsOut, lipsRaw, lipsOff)
	return jawOut, teethOut, lipsOut
}

func appendShifted(out *Series, val float64, offset int) {
	if offset == 0 {
		out.Append(val)
		return
	}
	sta, _ := out.More.(*shiftBufState)
	if sta == nil {
		sta = &shiftBufState{}
		out.More = sta
		out.DupMore = func(more interface{}) interface{} {
			m := more.(*shiftBufState)
			return &shiftBufState{buf: append([]float64(nil), m.buf...)}
		}
	}
	need := offset + 1
	sta.buf = append(sta.buf, val)
	if len(sta.buf) > need {
		sta.buf = sta.buf[len(sta.buf)-need:]
	}
	if len(sta.buf) < need {
		out.Append(math.NaN())
	} else {
		out.Append(sta.buf[0])
	}
}

// Fractals computes Bill Williams' Fractals (upFractal, downFractal) confirmed
// causally n bars after the extremum over a (2*n + 1)-bar window. Emits the
// fractal price high[n] / low[n] on confirmation bars and NaN otherwise.
func Fractals(high, low *Series, n int) (*Series, *Series) {
	k := pkey(ikey(low.ID), ikey(n))
	upOut := high.To("_fractal_up", k)
	dnOut := high.To("_fractal_dn", k)
	if upOut.Cached() {
		return upOut, dnOut
	}
	if n < 1 {
		upOut.Append(math.NaN())
		dnOut.Append(math.NaN())
		return upOut, dnOut
	}
	sta, _ := upOut.More.(*fractalState)
	if sta == nil {
		sta = &fractalState{}
		upOut.More = sta
		upOut.DupMore = func(more interface{}) interface{} {
			m := more.(*fractalState)
			return &fractalState{
				highs: append([]float64(nil), m.highs...),
				lows:  append([]float64(nil), m.lows...),
			}
		}
	}
	win := 2*n + 1
	sta.highs = append(sta.highs, high.Get(0))
	sta.lows = append(sta.lows, low.Get(0))
	if len(sta.highs) > win {
		sta.highs = sta.highs[len(sta.highs)-win:]
		sta.lows = sta.lows[len(sta.lows)-win:]
	}
	if len(sta.highs) < win {
		upOut.Append(math.NaN())
		dnOut.Append(math.NaN())
		return upOut, dnOut
	}
	upVal := evalWindowExtremum(sta.highs, n, true)
	dnVal := evalWindowExtremum(sta.lows, n, false)
	upOut.Append(upVal)
	dnOut.Append(dnVal)
	return upOut, dnOut
}

func evalWindowExtremum(win []float64, mid int, isHigh bool) float64 {
	center := win[mid]
	if math.IsNaN(center) {
		return math.NaN()
	}
	for i, v := range win {
		if math.IsNaN(v) {
			return math.NaN()
		}
		if i == mid {
			continue
		}
		if isHigh && v >= center {
			return math.NaN()
		}
		if !isHigh && v <= center {
			return math.NaN()
		}
	}
	return center
}

// Vortex computes the Vortex Indicator (VI+, VI-) over period bars.
func Vortex(high, low, close *Series, period int) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period))
	vip := close.To("_vortex_p", k)
	vim := close.To("_vortex_m", k)
	if vip.Cached() {
		return vip, vim
	}
	if period < 1 {
		vip.Append(math.NaN())
		vim.Append(math.NaN())
		return vip, vim
	}
	sta, _ := vip.More.(*vortexState)
	if sta == nil {
		sta = &vortexState{}
		vip.More = sta
		vip.DupMore = func(more interface{}) interface{} {
			m := more.(*vortexState)
			return &vortexState{
				vmP:     append([]float64(nil), m.vmP...),
				vmM:     append([]float64(nil), m.vmM...),
				trs:     append([]float64(nil), m.trs...),
				sumP:    m.sumP,
				sumM:    m.sumM,
				sumTR:   m.sumTR,
				prevH:   m.prevH,
				prevL:   m.prevL,
				prevC:   m.prevC,
				hasPrev: m.hasPrev,
			}
		}
	}
	h, l, c := high.Get(0), low.Get(0), close.Get(0)
	if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) {
		vip.Append(math.NaN())
		vim.Append(math.NaN())
		return vip, vim
	}
	if !sta.hasPrev {
		sta.prevH, sta.prevL, sta.prevC = h, l, c
		sta.hasPrev = true
		vip.Append(math.NaN())
		vim.Append(math.NaN())
		return vip, vim
	}
	vmp := math.Abs(h - sta.prevL)
	vmm := math.Abs(l - sta.prevH)
	tr := max(h-l, math.Abs(h-sta.prevC), math.Abs(l-sta.prevC))
	sta.prevH, sta.prevL, sta.prevC = h, l, c

	if len(sta.trs) >= period {
		sta.sumP -= sta.vmP[0]
		sta.sumM -= sta.vmM[0]
		sta.sumTR -= sta.trs[0]
		sta.vmP = sta.vmP[1:]
		sta.vmM = sta.vmM[1:]
		sta.trs = sta.trs[1:]
	}
	sta.vmP = append(sta.vmP, vmp)
	sta.vmM = append(sta.vmM, vmm)
	sta.trs = append(sta.trs, tr)
	sta.sumP += vmp
	sta.sumM += vmm
	sta.sumTR += tr

	if len(sta.trs) < period || sta.sumTR <= 0 {
		vip.Append(math.NaN())
		vim.Append(math.NaN())
		return vip, vim
	}
	vip.Append(sta.sumP / sta.sumTR)
	vim.Append(sta.sumM / sta.sumTR)
	return vip, vim
}

// PPO computes the Percentage Price Oscillator:
// ppo = 100 * (EMA(src, fast) - EMA(src, slow)) / EMA(src, slow),
// signalLine = EMA(ppo, signal), hist = ppo - signalLine.
func PPO(src *Series, fast, slow, signal int) (*Series, *Series, *Series) {
	k := pkey(ikey(fast), ikey(slow), ikey(signal))
	ppoSer := src.To("_ppo_line", k)
	sigSer := src.To("_ppo_sig", k)
	histSer := src.To("_ppo_hist", k)
	if ppoSer.Cached() {
		return ppoSer, sigSer, histSer
	}
	if fast < 1 || slow < 1 || signal < 1 {
		ppoSer.Append(math.NaN())
		sigSer.Append(math.NaN())
		histSer.Append(math.NaN())
		return ppoSer, sigSer, histSer
	}
	fVal := EMA(src, fast).Get(0)
	sVal := EMA(src, slow).Get(0)
	pVal := math.NaN()
	if !math.IsNaN(fVal) && !math.IsNaN(sVal) && sVal != 0 {
		pVal = (fVal - sVal) / sVal * 100.0
	}
	ppoSer.Append(pVal)
	sigVal := EMA(ppoSer, signal).Get(0)
	sigSer.Append(sigVal)
	if math.IsNaN(pVal) || math.IsNaN(sigVal) {
		histSer.Append(math.NaN())
	} else {
		histSer.Append(pVal - sigVal)
	}
	return ppoSer, sigSer, histSer
}

// WaveTrend computes LazyBear's WaveTrend Oscillator (wt1, wt2):
// ap = HLC3, esa = EMA(ap, chLen), d = EMA(|ap - esa|, chLen),
// ci = (ap - esa) / (0.015 * d), wt1 = EMA(ci, avgLen), wt2 = SMA(wt1, maLen).
func WaveTrend(high, low, close *Series, chLen, avgLen, maLen int) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(chLen), ikey(avgLen), ikey(maLen))
	wt1Out := close.To("_wt_1", k)
	wt2Out := close.To("_wt_2", k)
	if wt1Out.Cached() {
		return wt1Out, wt2Out
	}
	if chLen < 1 || avgLen < 1 || maLen < 1 {
		wt1Out.Append(math.NaN())
		wt2Out.Append(math.NaN())
		return wt1Out, wt2Out
	}
	ap := HLC3(high, low, close)
	esa := EMA(ap, chLen)
	kCh := pkey(ikey(high.ID), ikey(low.ID), ikey(chLen))
	absSer := close.To("_wt_abs", kCh)
	if !absSer.Cached() {
		apVal, esaVal := ap.Get(0), esa.Get(0)
		if math.IsNaN(apVal) || math.IsNaN(esaVal) {
			absSer.Append(math.NaN())
		} else {
			absSer.Append(math.Abs(apVal - esaVal))
		}
	}
	d := EMA(absSer, chLen)
	ciSer := close.To("_wt_ci", kCh)
	if !ciSer.Cached() {
		apVal, esaVal, dVal := ap.Get(0), esa.Get(0), d.Get(0)
		if math.IsNaN(apVal) || math.IsNaN(esaVal) || math.IsNaN(dVal) {
			ciSer.Append(math.NaN())
		} else if dVal == 0 {
			ciSer.Append(0.0)
		} else {
			ciSer.Append((apVal - esaVal) / (0.015 * dVal))
		}
	}
	wt1Ser := EMA(ciSer, avgLen)
	wt2Ser := SMA(wt1Ser, maLen)
	wt1Out.Append(wt1Ser.Get(0))
	wt2Out.Append(wt2Ser.Get(0))
	return wt1Out, wt2Out
}

// QQE computes Quantitative Qualitative Estimation (rsiMa, trailingLine, dir)
// using Glaz / PineScript semantics with Wilders_Period = 2*rsiPeriod - 1.
func QQE(src *Series, rsiPeriod, sf int, wp float64) (*Series, *Series, *Series) {
	k := pkey(ikey(rsiPeriod), ikey(sf), fkey(wp))
	rmOut := src.To("_qqe_rsima", k)
	tlOut := src.To("_qqe_tl", k)
	dirOut := src.To("_qqe_dir", k)
	if rmOut.Cached() {
		return rmOut, tlOut, dirOut
	}
	if rsiPeriod < 1 || sf < 1 || math.IsNaN(wp) || wp <= 0 {
		rmOut.Append(math.NaN())
		tlOut.Append(math.NaN())
		dirOut.Append(math.NaN())
		return rmOut, tlOut, dirOut
	}
	sta, _ := tlOut.More.(*qqeState)
	if sta == nil {
		sta = &qqeState{dir: 1.0}
		tlOut.More = sta
		tlOut.DupMore = func(more interface{}) interface{} {
			cp := *more.(*qqeState)
			return &cp
		}
	}
	wildersPeriod := rsiPeriod*2 - 1
	rsi := RSI(src, rsiPeriod)
	rsiMaVal := EMA(rsi, sf).Get(0)

	atrRsiSer := src.To("_qqe_atrrsi", k)
	if !atrRsiSer.Cached() {
		if math.IsNaN(rsiMaVal) {
			atrRsiSer.Append(math.NaN())
		} else if !sta.hasPrevRsiMa {
			sta.prevRsiMa = rsiMaVal
			sta.hasPrevRsiMa = true
			atrRsiSer.Append(math.NaN())
		} else {
			atrRsiSer.Append(math.Abs(rsiMaVal - sta.prevRsiMa))
			sta.prevRsiMa = rsiMaVal
		}
	}
	maAtrRsi := EMA(atrRsiSer, wildersPeriod)
	darVal := EMA(maAtrRsi, wildersPeriod).Get(0) * wp

	rmOut.Append(rsiMaVal)
	if math.IsNaN(rsiMaVal) || math.IsNaN(darVal) {
		tlOut.Append(math.NaN())
		dirOut.Append(math.NaN())
		return rmOut, tlOut, dirOut
	}
	newLong := rsiMaVal - darVal
	newShort := rsiMaVal + darVal
	if !sta.bandInit {
		sta.longBand = newLong
		sta.shortBand = newShort
		sta.dir = 1.0
		sta.lastBandRsiMa = rsiMaVal
		sta.bandInit = true
	} else {
		prevLB := sta.longBand
		prevSB := sta.shortBand
		prevRM := sta.lastBandRsiMa
		if prevRM > prevLB && rsiMaVal > prevLB {
			sta.longBand = math.Max(prevLB, newLong)
		} else {
			sta.longBand = newLong
		}
		if prevRM < prevSB && rsiMaVal < prevSB {
			sta.shortBand = math.Min(prevSB, newShort)
		} else {
			sta.shortBand = newShort
		}
		if rsiMaVal > prevSB {
			sta.dir = 1.0
		} else if rsiMaVal < prevLB {
			sta.dir = -1.0
		}
		sta.lastBandRsiMa = rsiMaVal
	}
	tl := sta.shortBand
	if sta.dir == 1.0 {
		tl = sta.longBand
	}
	tlOut.Append(tl)
	dirOut.Append(sta.dir)
	return rmOut, tlOut, dirOut
}

// SSLChannel computes ErwinBeckers' SSL Channel (sslDown, sslUp) from SMA(high, period)
// and SMA(low, period) with Hlv state persistence.
func SSLChannel(high, low, close *Series, period int) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period))
	dnOut := close.To("_ssl_dn", k)
	upOut := close.To("_ssl_up", k)
	if dnOut.Cached() {
		return dnOut, upOut
	}
	if period < 1 {
		dnOut.Append(math.NaN())
		upOut.Append(math.NaN())
		return dnOut, upOut
	}
	sta, _ := dnOut.More.(*sslState)
	if sta == nil {
		sta = &sslState{}
		dnOut.More = sta
		dnOut.DupMore = func(more interface{}) interface{} {
			cp := *more.(*sslState)
			return &cp
		}
	}
	smaH := SMA(high, period).Get(0)
	smaL := SMA(low, period).Get(0)
	c := close.Get(0)
	if math.IsNaN(smaH) || math.IsNaN(smaL) || math.IsNaN(c) {
		dnOut.Append(math.NaN())
		upOut.Append(math.NaN())
		return dnOut, upOut
	}
	if c > smaH {
		sta.hlv = 1
	} else if c < smaL {
		sta.hlv = -1
	}
	if sta.hlv < 0 {
		dnOut.Append(smaH)
		upOut.Append(smaL)
	} else {
		dnOut.Append(smaL)
		upOut.Append(smaH)
	}
	return dnOut, upOut
}

// WaddahAttar computes LazyBear's Waddah Attar Explosion:
// trendHeight = (MACD(close, fast, slow) - prevMACD) * mult (signed momentum delta),
// explosionLine = BBUpper(close, bbLen, bbMult) - BBLower(close, bbLen, bbMult).
func WaddahAttar(close *Series, fast, slow, bbLen int, bbMult, mult float64) (*Series, *Series) {
	k := pkey(ikey(fast), ikey(slow), ikey(bbLen), fkey(bbMult), fkey(mult))
	trOut := close.To("_wae_trend", k)
	exOut := close.To("_wae_expl", k)
	if trOut.Cached() {
		return trOut, exOut
	}
	if fast < 1 || slow < 1 || bbLen < 1 || math.IsNaN(bbMult) || math.IsNaN(mult) {
		trOut.Append(math.NaN())
		exOut.Append(math.NaN())
		return trOut, exOut
	}
	sta, _ := trOut.More.(*waeState)
	if sta == nil {
		sta = &waeState{}
		trOut.More = sta
		trOut.DupMore = func(more interface{}) interface{} {
			cp := *more.(*waeState)
			return &cp
		}
	}
	fEMA := EMA(close, fast).Get(0)
	sEMA := EMA(close, slow).Get(0)
	macd := fEMA - sEMA
	trendVal := math.NaN()
	if !math.IsNaN(macd) {
		if sta.hasPrev {
			trendVal = (macd - sta.prevMacd) * mult
		}
		sta.prevMacd = macd
		sta.hasPrev = true
	}
	bbUp, _, bbLow := BBANDS(close, bbLen, bbMult, bbMult)
	bu, bl := bbUp.Get(0), bbLow.Get(0)
	explVal := math.NaN()
	if !math.IsNaN(bu) && !math.IsNaN(bl) {
		explVal = bu - bl
	}
	trOut.Append(trendVal)
	exOut.Append(explVal)
	return trOut, exOut
}

// McGinleyDynamic computes John McGinley's adaptive moving average:
// MD_t = MD_{t-1} + (src_t - MD_{t-1}) / (period * (src_t / MD_{t-1})^4).
func McGinleyDynamic(src *Series, period int) *Series {
	res := src.To("_mcginley", period)
	if res.Cached() {
		return res
	}
	if period < 1 {
		res.Append(math.NaN())
		return res
	}
	sta, _ := res.More.(*mcginleyState)
	if sta == nil {
		sta = &mcginleyState{}
		res.More = sta
		res.DupMore = func(more interface{}) interface{} {
			cp := *more.(*mcginleyState)
			return &cp
		}
	}
	v := src.Get(0)
	if math.IsNaN(v) {
		res.Append(math.NaN())
		return res
	}
	if !sta.hasVal {
		sta.md = v
		sta.hasVal = true
		res.Append(v)
		return res
	}
	ratio := 1.0
	if sta.md > 0 && v > 0 {
		ratio = v / sta.md
	}
	r2 := ratio * ratio
	denom := float64(period) * r2 * r2
	if denom == 0 {
		sta.md = v
	} else {
		sta.md = sta.md + (v-sta.md)/denom
	}
	res.Append(sta.md)
	return res
}

// ElderRay computes Alexander Elder's Bull Power (high - EMA(close, period))
// and Bear Power (low - EMA(close, period)).
func ElderRay(high, low, close *Series, period int) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period))
	bull := close.To("_elder_bull", k)
	bear := close.To("_elder_bear", k)
	if bull.Cached() {
		return bull, bear
	}
	if period < 1 {
		bull.Append(math.NaN())
		bear.Append(math.NaN())
		return bull, bear
	}
	emaVal := EMA(close, period).Get(0)
	h, l := high.Get(0), low.Get(0)
	if math.IsNaN(emaVal) || math.IsNaN(h) {
		bull.Append(math.NaN())
	} else {
		bull.Append(h - emaVal)
	}
	if math.IsNaN(emaVal) || math.IsNaN(l) {
		bear.Append(math.NaN())
	} else {
		bear.Append(l - emaVal)
	}
	return bull, bear
}

// RollingVolumeProfile computes a rolling Volume Profile over the past period
// valid bars partitioned into numBins equal-width price bins, returning
// (poc, vah, val). If valueAreaPct <= 0, it defaults to 0.70.
func RollingVolumeProfile(high, low, close, volume *Series, period, numBins int, valueAreaPct float64) (*Series, *Series, *Series) {
	vaPct := valueAreaPct
	if vaPct <= 0 {
		vaPct = 0.70
	}
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(volume.ID), ikey(period), ikey(numBins), fkey(vaPct))
	pocOut := close.To("_rvp_poc", k)
	vahOut := close.To("_rvp_vah", k)
	valOut := close.To("_rvp_val", k)
	if pocOut.Cached() {
		return pocOut, vahOut, valOut
	}
	if period < 1 || numBins < 1 || math.IsNaN(vaPct) || vaPct > 1.0 {
		pocOut.Append(math.NaN())
		vahOut.Append(math.NaN())
		valOut.Append(math.NaN())
		return pocOut, vahOut, valOut
	}
	sta, _ := pocOut.More.(*rvpState)
	if sta == nil {
		sta = &rvpState{}
		pocOut.More = sta
		pocOut.DupMore = func(more interface{}) interface{} {
			m := more.(*rvpState)
			return &rvpState{
				hs: append([]float64(nil), m.hs...),
				ls: append([]float64(nil), m.ls...),
				cs: append([]float64(nil), m.cs...),
				vs: append([]float64(nil), m.vs...),
			}
		}
	}
	h, l, c, v := high.Get(0), low.Get(0), close.Get(0), volume.Get(0)
	if math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) || v < 0 || h < l {
		pocOut.Append(math.NaN())
		vahOut.Append(math.NaN())
		valOut.Append(math.NaN())
		return pocOut, vahOut, valOut
	}
	if len(sta.hs) >= period {
		sta.hs = sta.hs[1:]
		sta.ls = sta.ls[1:]
		sta.cs = sta.cs[1:]
		sta.vs = sta.vs[1:]
	}
	sta.hs = append(sta.hs, h)
	sta.ls = append(sta.ls, l)
	sta.cs = append(sta.cs, c)
	sta.vs = append(sta.vs, v)
	if len(sta.hs) < period {
		pocOut.Append(math.NaN())
		vahOut.Append(math.NaN())
		valOut.Append(math.NaN())
		return pocOut, vahOut, valOut
	}
	poc, vah, val := computeVolumeProfileWindow(sta.hs, sta.ls, sta.cs, sta.vs, numBins, vaPct)
	pocOut.Append(poc)
	vahOut.Append(vah)
	valOut.Append(val)
	return pocOut, vahOut, valOut
}

func computeVolumeProfileWindow(hs, ls, cs, vs []float64, numBins int, vaPct float64) (poc, vah, val float64) {
	minLow := ls[0]
	maxHigh := hs[0]
	var totalVol float64
	for i := range vs {
		if ls[i] < minLow {
			minLow = ls[i]
		}
		if hs[i] > maxHigh {
			maxHigh = hs[i]
		}
		totalVol += vs[i]
	}
	if totalVol <= 0 {
		nan := math.NaN()
		return nan, nan, nan
	}
	if maxHigh <= minLow {
		return minLow, maxHigh, minLow
	}
	if numBins == 1 {
		return (minLow + maxHigh) * 0.5, maxHigh, minLow
	}
	binSize := (maxHigh - minLow) / float64(numBins)
	bins := make([]float64, numBins)
	clampBin := func(idx int) int {
		if idx < 0 {
			return 0
		}
		if idx >= numBins {
			return numBins - 1
		}
		return idx
	}
	for i, bv := range vs {
		if bv <= 0 {
			continue
		}
		bh, bl, bc := hs[i], ls[i], cs[i]
		if bh <= bl {
			idx := clampBin(int((bc - minLow) / binSize))
			bins[idx] += bv
			continue
		}
		bStart := clampBin(int((bl - minLow) / binSize))
		bEnd := clampBin(int((bh - minLow) / binSize))
		if bStart == bEnd {
			bins[bStart] += bv
			continue
		}
		barRange := bh - bl
		for b := bStart; b <= bEnd; b++ {
			loEdge := minLow + float64(b)*binSize
			hiEdge := loEdge + binSize
			overlap := math.Min(bh, hiEdge) - math.Max(bl, loEdge)
			if overlap > 0 {
				bins[b] += bv * (overlap / barRange)
			}
		}
	}
	pocIdx := 0
	maxBinVol := bins[0]
	for b := 1; b < numBins; b++ {
		if bins[b] > maxBinVol {
			maxBinVol = bins[b]
			pocIdx = b
		}
	}
	poc = minLow + (float64(pocIdx)+0.5)*binSize

	targetVol := totalVol * vaPct
	loIdx, hiIdx := pocIdx, pocIdx
	cumVol := bins[pocIdx]
	for cumVol < targetVol && (loIdx > 0 || hiIdx < numBins-1) {
		downVol := -1.0
		if loIdx > 0 {
			downVol = bins[loIdx-1]
		}
		upVol := -1.0
		if hiIdx < numBins-1 {
			upVol = bins[hiIdx+1]
		}
		if upVol >= downVol && hiIdx < numBins-1 {
			hiIdx++
			cumVol += bins[hiIdx]
		} else {
			loIdx--
			cumVol += bins[loIdx]
		}
	}
	val = minLow + float64(loIdx)*binSize
	vah = minLow + float64(hiIdx+1)*binSize
	return poc, vah, val
}
