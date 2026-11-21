// Package tav provides a gopy-compatible wrapper for the github.com/banbox/banta/tav library.
// It modifies functions with multiple return values to return a single array of slices,
// making them suitable for Python bindings generation.
package tav

import (
	banta_tav "github.com/banbox/banta/tav"
)

// HL2 calculates the average of two series (e.g., high and low).
func HL2(a, b []float64) []float64 {
	return banta_tav.HL2(a, b)
}

// HLC3 calculates the average of three series (e.g., high, low, and close).
func HLC3(a, b, c []float64) []float64 {
	return banta_tav.HLC3(a, b, c)
}

// Sum calculates the rolling sum of a series over a given period.
func Sum(data []float64, period int) []float64 {
	return banta_tav.Sum(data, period)
}

// SMA calculates the Simple Moving Average.
func SMA(data []float64, period int) []float64 {
	return banta_tav.SMA(data, period)
}

// VWMA calculates the Volume Weighted Moving Average.
func VWMA(price []float64, volume []float64, period int) []float64 {
	return banta_tav.VWMA(price, volume, period)
}

// EMA calculates the Exponential Moving Average.
func EMA(data []float64, period int) []float64 {
	return banta_tav.EMA(data, period)
}

// EMABy calculates the Exponential Moving Average with a specified initialization type.
func EMABy(data []float64, period int, initType int) []float64 {
	return banta_tav.EMABy(data, period, initType)
}

// RMA calculates the Wilder's Smoothing Average (Relative Moving Average).
func RMA(data []float64, period int) []float64 {
	return banta_tav.RMA(data, period)
}

// RMABy calculates the Wilder's Smoothing Average with specified initialization.
func RMABy(data []float64, period int, initType int, initVal float64) []float64 {
	return banta_tav.RMABy(data, period, initType, initVal)
}

// WMA calculates the Weighted Moving Average.
func WMA(data []float64, period int) []float64 {
	return banta_tav.WMA(data, period)
}

// HMA calculates the Hull Moving Average.
func HMA(data []float64, period int) []float64 {
	return banta_tav.HMA(data, period)
}

// TR calculates the True Range.
func TR(high, low, close []float64) []float64 {
	return banta_tav.TR(high, low, close)
}

// ATR calculates the Average True Range.
func ATR(high, low, close []float64, period int) []float64 {
	return banta_tav.ATR(high, low, close, period)
}

// RSI calculates the Relative Strength Index.
func RSI(data []float64, period int) []float64 {
	return banta_tav.RSI(data, period)
}

// RSIBy calculates the Relative Strength Index with a subtraction value.
func RSIBy(data []float64, period int, subVal float64) []float64 {
	return banta_tav.RSIBy(data, period, subVal)
}

// MACD calculates the Moving Average Convergence Divergence.
// Returns [2][]float64{macd, signal}.
func MACD(data []float64, fast, slow, smooth int) [2][]float64 {
	macd, signal := banta_tav.MACD(data, fast, slow, smooth)
	return [2][]float64{macd, signal}
}

// MACDBy calculates the MACD with a specified initialization type.
// Returns [2][]float64{macd, signal}.
func MACDBy(data []float64, fast, slow, smooth, initType int) [2][]float64 {
	macd, signal := banta_tav.MACDBy(data, fast, slow, smooth, initType)
	return [2][]float64{macd, signal}
}

// StdDev calculates the Standard Deviation.
func StdDev(data []float64, period int) []float64 {
	return banta_tav.StdDev(data, period)
}

// StdDevBy calculates the Standard Deviation with a specified delta degrees of freedom (ddof).
// Returns [2][]float64{stddev, mean}.
func StdDevBy(data []float64, period int, ddof int) [2][]float64 {
	stddev, mean := banta_tav.StdDevBy(data, period, ddof)
	return [2][]float64{stddev, mean}
}

// BBANDS calculates Bollinger Bands.
// Returns [3][]float64{upperBand, middleBand, lowerBand}.
func BBANDS(data []float64, period int, stdUp, stdDn float64) [3][]float64 {
	upper, middle, lower := banta_tav.BBANDS(data, period, stdUp, stdDn)
	return [3][]float64{upper, middle, lower}
}

// TD calculates the Tom DeMark Sequential.
func TD(data []float64) []float64 {
	return banta_tav.TD(data)
}

// ADX calculates the Average Directional Index.
func ADX(high, low, close []float64, period int) []float64 {
	return banta_tav.ADX(high, low, close, period)
}

// ADXBy calculates the ADX with specified smoothing and method.
func ADXBy(high, low, close []float64, period, smoothing, method int) []float64 {
	return banta_tav.ADXBy(high, low, close, period, smoothing, method)
}

// PluMinDI calculates the Plus Directional Indicator (+DI) and Minus Directional Indicator (-DI).
// Returns [2][]float64{plusDI, minusDI}.
func PluMinDI(high, low, close []float64, period int) [2][]float64 {
	plusDI, minusDI := banta_tav.PluMinDI(high, low, close, period)
	return [2][]float64{plusDI, minusDI}
}

// PluMinDM calculates the Plus Directional Movement (+DM) and Minus Directional Movement (-DM).
// Returns [2][]float64{plusDM, minusDM}.
func PluMinDM(high, low, cls []float64, period int) [2][]float64 {
	plusDM, minusDM := banta_tav.PluMinDM(high, low, cls, period)
	return [2][]float64{plusDM, minusDM}
}

// Highest finds the highest value over a specified period.
func Highest(data []float64, period int) []float64 {
	return banta_tav.Highest(data, period)
}

// Lowest finds the lowest value over a specified period.
func Lowest(data []float64, period int) []float64 {
	return banta_tav.Lowest(data, period)
}

// HighestBar finds the offset to the highest value bar over a specified period.
func HighestBar(data []float64, period int) []float64 {
	return banta_tav.HighestBar(data, period)
}

// LowestBar finds the offset to the lowest value bar over a specified period.
func LowestBar(data []float64, period int) []float64 {
	return banta_tav.LowestBar(data, period)
}

// Stoch calculates the Stochastic Oscillator.
func Stoch(high, low, close []float64, period int) []float64 {
	return banta_tav.Stoch(high, low, close, period)
}

func MOM(data []float64, period int) []float64  { return banta_tav.MOM(data, period) }
func OBV(close, volume []float64) []float64     { return banta_tav.OBV(close, volume) }
func DEMA(data []float64, period int) []float64 { return banta_tav.DEMA(data, period) }
func T3(data []float64, period int) []float64   { return banta_tav.T3(data, period) }
func AroonOsc(high, low []float64, period int) []float64 {
	return banta_tav.AroonOsc(high, low, period)
}
func AROONOSC(high, low []float64, period int) []float64 {
	return banta_tav.AROONOSC(high, low, period)
}
func StochF(high, low, close []float64, period int, smooth ...int) [2][]float64 {
	k, d := banta_tav.StochF(high, low, close, period, smooth...)
	return [2][]float64{k, d}
}
func STOCHF(close, high, low []float64, period int, smooth ...int) [2][]float64 {
	k, d := banta_tav.STOCHF(close, high, low, period, smooth...)
	return [2][]float64{k, d}
}

func AO(high, low []float64, fast, slow int) []float64 {
	return banta_tav.AO(high, low, fast, slow)
}
func ADOSC(high, low, close, volume []float64, fast, slow int) []float64 {
	return banta_tav.ADOSC(high, low, close, volume, fast, slow)
}
func ULTOSC(high, low, close []float64, shortPeriod, mediumPeriod, longPeriod int) []float64 {
	return banta_tav.ULTOSC(high, low, close, shortPeriod, mediumPeriod, longPeriod)
}
func SAR(high, low []float64, step, max float64) []float64 {
	return banta_tav.SAR(high, low, step, max)
}
func PSAR(high, low []float64, step, max float64) []float64 {
	return banta_tav.PSAR(high, low, step, max)
}

// KDJ calculates the KDJ indicator.
// Returns [3][]float64{k, d, j}.
func KDJ(high, low, close []float64, period, sm1, sm2 int) [3][]float64 {
	k, d, j := banta_tav.KDJ(high, low, close, period, sm1, sm2)
	return [3][]float64{k, d, j}
}

// KDJBy calculates the KDJ indicator with a specified MA type.
// Returns [3][]float64{k, d, rsv}.
func KDJBy(high, low, close []float64, period int, sm1 int, sm2 int, maBy string) [3][]float64 {
	k, d, rsv := banta_tav.KDJBy(high, low, close, period, sm1, sm2, maBy)
	return [3][]float64{k, d, rsv}
}

// Aroon calculates the Aroon Indicator.
// Returns [3][]float64{aroonUp, aroonDown, aroonOscillator}.
func Aroon(high, low []float64, period int) [3][]float64 {
	up, down, osc := banta_tav.Aroon(high, low, period)
	return [3][]float64{up, down, osc}
}

// ROC calculates the Rate of Change.
func ROC(data []float64, period int) []float64 {
	return banta_tav.ROC(data, period)
}

// UpDown classifies price movement as up, down, or flat.
func UpDown(data []float64, vtype int) []float64 {
	return banta_tav.UpDown(data, vtype)
}

// PercentRank calculates the percentile rank of the current value over a period.
func PercentRank(data []float64, period int) []float64 {
	return banta_tav.PercentRank(data, period)
}

// CRSI calculates the Connors RSI.
func CRSI(data []float64, period, upDn, rocVal int) []float64 {
	return banta_tav.CRSI(data, period, upDn, rocVal)
}

// CRSIBy calculates the Connors RSI with a specified type.
func CRSIBy(data []float64, period, upDn, rocVal, vtype int) []float64 {
	return banta_tav.CRSIBy(data, period, upDn, rocVal, vtype)
}

// ER calculates the Efficiency Ratio (Kaufman).
func ER(data []float64, period int) []float64 {
	return banta_tav.ER(data, period)
}

// AvgDev calculates the Average Deviation.
func AvgDev(data []float64, period int) []float64 {
	return banta_tav.AvgDev(data, period)
}

// CCI calculates the Commodity Channel Index.
func CCI(data []float64, period int) []float64 {
	return banta_tav.CCI(data, period)
}

// CMF calculates the Chaikin Money Flow.
func CMF(high, low, close, volume []float64, period int) []float64 {
	return banta_tav.CMF(high, low, close, volume, period)
}

// KAMA calculates the Kaufman's Adaptive Moving Average.
func KAMA(data []float64, period int) []float64 {
	return banta_tav.KAMA(data, period)
}

// KAMABy calculates the KAMA with fast and slow periods.
func KAMABy(data []float64, period int, fast, slow int) []float64 {
	return banta_tav.KAMABy(data, period, fast, slow)
}

// WillR calculates the Williams %R.
func WillR(high, low, close []float64, period int) []float64 {
	return banta_tav.WillR(high, low, close, period)
}

// StochRSI calculates the Stochastic RSI.
// Returns [2][]float64{k, d}.
func StochRSI(obj []float64, rsiLen int, stochLen int, maK int, maD int) [2][]float64 {
	k, d := banta_tav.StochRSI(obj, rsiLen, stochLen, maK, maD)
	return [2][]float64{k, d}
}

// MFI calculates the Money Flow Index.
func MFI(high, low, close, volume []float64, period int) []float64 {
	return banta_tav.MFI(high, low, close, volume, period)
}

// RMI calculates the Relative Momentum Index.
func RMI(data []float64, period int, montLen int) []float64 {
	return banta_tav.RMI(data, period, montLen)
}

// LinReg calculates the Linear Regression.
func LinReg(data []float64, period int) []float64 {
	return banta_tav.LinReg(data, period)
}

// LinRegAdv calculates advanced Linear Regression values.
func LinRegAdv(data []float64, period int, angle, intercept, degrees, r, slope, tsf bool) []float64 {
	return banta_tav.LinRegAdv(data, period, angle, intercept, degrees, r, slope, tsf)
}

func LinearRegAngle(data []float64, period int) []float64 {
	return banta_tav.LinearRegAngle(data, period)
}

func LINEARREG_ANGLE(data []float64, period int) []float64 {
	return banta_tav.LINEARREG_ANGLE(data, period)
}

func DPO(data []float64, period int) []float64 { return banta_tav.DPO(data, period) }

// CTI calculates the Correlation Trend Indicator.
func CTI(data []float64, period int) []float64 {
	return banta_tav.CTI(data, period)
}

// CMO calculates the Chande Momentum Oscillator.
func CMO(data []float64, period int) []float64 {
	return banta_tav.CMO(data, period)
}

// CMOBy calculates the CMO with a specified MA type.
func CMOBy(data []float64, period int, maType int) []float64 {
	return banta_tav.CMOBy(data, period, maType)
}

// CHOP calculates the Choppiness Index.
func CHOP(high, low, close []float64, period int) []float64 {
	return banta_tav.CHOP(high, low, close, period)
}

// ALMA calculates the Arnaud Legoux Moving Average.
func ALMA(data []float64, period int, sigma, distOff float64) []float64 {
	return banta_tav.ALMA(data, period, sigma, distOff)
}

// Stiffness calculates the Stiffness indicator.
func Stiffness(data []float64, maLen, stiffLen, stiffMa int) []float64 {
	return banta_tav.Stiffness(data, maLen, stiffLen, stiffMa)
}

// DV2 calculates the DV2 indicator.
func DV2(h, l, c []float64, period, maLen int) []float64 {
	return banta_tav.DV2(h, l, c, period, maLen)
}

// UTBot calculates the UT Bot indicator.
func UTBot(c, atr []float64, rate float64) []float64 {
	return banta_tav.UTBot(c, atr, rate)
}

// STC calculates the Schaff Trend Cycle.
func STC(data []float64, period, fast, slow int, alpha float64) []float64 {
	return banta_tav.STC(data, period, fast, slow, alpha)
}

// HeikinAshi calculates Heikin-Ashi candlesticks.
// Returns [4][]float64{haOpen, haHigh, haLow, haClose}.
func HeikinAshi(open, high, low, close []float64) [4][]float64 {
	haOpen, haHigh, haLow, haClose := banta_tav.HeikinAshi(open, high, low, close)
	return [4][]float64{haOpen, haHigh, haLow, haClose}
}

// Cross detects crossovers between two data series.
func Cross(data1 []float64, data2 []float64) []int {
	return banta_tav.Cross(data1, data2)
}

func EFI(close, volume []float64, period int) []float64 {
	return banta_tav.EFI(close, volume, period)
}

func Donchian(high, low []float64, period int) [3][]float64 {
	u, m, d := banta_tav.Donchian(high, low, period)
	return [3][]float64{u, m, d}
}

func Squeeze(high, low, close []float64, period int) []float64 {
	return banta_tav.Squeeze(high, low, close, period)
}

func Slope(data []float64, period int) []float64    { return banta_tav.Slope(data, period) }
func TRIX(data []float64, period int) []float64     { return banta_tav.TRIX(data, period) }
func TSI(data []float64, short, long int) []float64 { return banta_tav.TSI(data, short, long) }
func KST(data []float64, r1, r2, r3, r4, s1, s2, s3, s4 int) []float64 {
	return banta_tav.KST(data, r1, r2, r3, r4, s1, s2, s3, s4)
}
func DonchianPBand(high, low, close []float64, period int) []float64 {
	return banta_tav.DonchianPBand(high, low, close, period)
}
func KeltnerWBand(high, low, close []float64, period int, mult float64) []float64 {
	return banta_tav.KeltnerWBand(high, low, close, period, mult)
}
func VPCI(close, volume []float64, period int) []float64 {
	return banta_tav.VPCI(close, volume, period)
}
func WilliamsPercent(high, low, close []float64, period int) []float64 {
	return banta_tav.WilliamsPercent(high, low, close, period)
}
func DX(high, low, close []float64, period int) []float64 {
	return banta_tav.DX(high, low, close, period)
}
func Ichimoku(high, low, close []float64, conversion, base, span int) [5][]float64 {
	a, b, c, d, e := banta_tav.Ichimoku(high, low, close, conversion, base, span)
	return [5][]float64{a, b, c, d, e}
}
func MAMA(data []float64, fast, slow float64) [2][]float64 {
	a, b := banta_tav.MAMA(data, fast, slow)
	return [2][]float64{a, b}
}
func EhlersMAMA(data []float64, fastLimit, slowLimit float64) [2][]float64 {
	a, b := banta_tav.EhlersMAMA(data, fastLimit, slowLimit)
	return [2][]float64{a, b}
}
func Fisher(high, low []float64, period int) []float64 { return banta_tav.Fisher(high, low, period) }
func FisherTransform(high, low []float64, period int) [2][]float64 {
	f, t := banta_tav.FisherTransform(high, low, period)
	return [2][]float64{f, t}
}
func WilderDX(high, low, close []float64, period int) []float64 {
	return banta_tav.WilderDX(high, low, close, period)
}
func StandardVPCI(close, volume []float64, shortPeriod, longPeriod int) []float64 {
	return banta_tav.StandardVPCI(close, volume, shortPeriod, longPeriod)
}
func Supertrend(high, low, close []float64, period int, multiplier float64) []float64 {
	return banta_tav.Supertrend(high, low, close, period, multiplier)
}
func SupertrendDir(high, low, close []float64, period int, multiplier float64) [2][]float64 {
	line, dir := banta_tav.SupertrendDir(high, low, close, period, multiplier)
	return [2][]float64{line, dir}
}
func WillRHL(high, low, close []float64, period int) []float64 {
	return banta_tav.WillRHL(high, low, close, period)
}
func MFIHLCV(high, low, close, volume []float64, period int) []float64 {
	return banta_tav.MFIHLCV(high, low, close, volume, period)
}
func CHOPHLC(high, low, close []float64, period int) []float64 {
	return banta_tav.CHOPHLC(high, low, close, period)
}
func CMFHLCV(high, low, close, volume []float64, period int) []float64 {
	return banta_tav.CMFHLCV(high, low, close, volume, period)
}
func ADL(high, low, close, volume []float64) []float64 {
	return banta_tav.ADL(high, low, close, volume)
}
func ADLHLCV(high, low, close, volume []float64) []float64 {
	return banta_tav.ADLHLCV(high, low, close, volume)
}
func EFICV(close, volume []float64, period int) []float64 {
	return banta_tav.EFICV(close, volume, period)
}
func Correlation(a, b []float64, period int) []float64 { return banta_tav.Correlation(a, b, period) }

func VolumeDelta(volume, buyVolume []float64) []float64 {
	return banta_tav.VolumeDelta(volume, buyVolume)
}

func CVD(volume, buyVolume []float64) []float64 {
	return banta_tav.CVD(volume, buyVolume)
}

func RollingCVD(volume, buyVolume []float64, period int) []float64 {
	return banta_tav.RollingCVD(volume, buyVolume, period)
}

func TakerBuyRatio(volume, buyVolume []float64, period int) []float64 {
	return banta_tav.TakerBuyRatio(volume, buyVolume, period)
}

func AvgTradeQuote(quote, tradeNum []float64, period int) []float64 {
	return banta_tav.AvgTradeQuote(quote, tradeNum, period)
}

func AvgTradeSize(volume, tradeNum []float64, period int) []float64 {
	return banta_tav.AvgTradeSize(volume, tradeNum, period)
}

func SessionVWAP(times []int64, high, low, close, volume []float64, anchorMinutesUTC int) []float64 {
	return banta_tav.SessionVWAP(times, high, low, close, volume, anchorMinutesUTC)
}

func SessionVWAPBands(times []int64, high, low, close, volume []float64, anchorMinutesUTC int, mult float64) [3][]float64 {
	v, u, l := banta_tav.SessionVWAPBands(times, high, low, close, volume, anchorMinutesUTC, mult)
	return [3][]float64{v, u, l}
}

func WeeklyVWAP(times []int64, high, low, close, volume []float64) []float64 {
	return banta_tav.WeeklyVWAP(times, high, low, close, volume)
}

func BarsSince(cond []float64) []float64 {
	return banta_tav.BarsSince(cond)
}

func ValueWhen(cond, src []float64, occurrence int) []float64 {
	return banta_tav.ValueWhen(cond, src, occurrence)
}

func Cum(src []float64) []float64 {
	return banta_tav.Cum(src)
}

func Rising(src []float64, length int) []float64 {
	return banta_tav.Rising(src, length)
}

func Falling(src []float64, length int) []float64 {
	return banta_tav.Falling(src, length)
}

func DailyPivotPoints(times []int64, open, high, low, close []float64, method string, anchorMinutesUTC int) [7][]float64 {
	p, r1, r2, r3, s1, s2, s3 := banta_tav.DailyPivotPoints(times, open, high, low, close, method, anchorMinutesUTC)
	return [7][]float64{p, r1, r2, r3, s1, s2, s3}
}

func ChandelierExit(high, low, close []float64, period int, mult float64) [3][]float64 {
	ls, ss, d := banta_tav.ChandelierExit(high, low, close, period, mult)
	return [3][]float64{ls, ss, d}
}

func SqueezeMomentum(high, low, close []float64, bbLen int, bbMult float64, kcLen int, kcMult float64) [2][]float64 {
	m, s := banta_tav.SqueezeMomentum(high, low, close, bbLen, bbMult, kcLen, kcMult)
	return [2][]float64{m, s}
}

func Alligator(src []float64, jawLen, teethLen, lipsLen, jawOff, teethOff, lipsOff int) [3][]float64 {
	j, t, l := banta_tav.Alligator(src, jawLen, teethLen, lipsLen, jawOff, teethOff, lipsOff)
	return [3][]float64{j, t, l}
}

func Fractals(high, low []float64, n int) [2][]float64 {
	u, d := banta_tav.Fractals(high, low, n)
	return [2][]float64{u, d}
}

func Vortex(high, low, close []float64, period int) [2][]float64 {
	vp, vm := banta_tav.Vortex(high, low, close, period)
	return [2][]float64{vp, vm}
}

func PPO(src []float64, fast, slow, signal int) [3][]float64 {
	p, s, h := banta_tav.PPO(src, fast, slow, signal)
	return [3][]float64{p, s, h}
}

func WaveTrend(high, low, close []float64, chLen, avgLen, maLen int) [2][]float64 {
	w1, w2 := banta_tav.WaveTrend(high, low, close, chLen, avgLen, maLen)
	return [2][]float64{w1, w2}
}

func QQE(src []float64, rsiPeriod, sf int, wp float64) [3][]float64 {
	rm, tl, d := banta_tav.QQE(src, rsiPeriod, sf, wp)
	return [3][]float64{rm, tl, d}
}

func SSLChannel(high, low, close []float64, period int) [2][]float64 {
	dn, up := banta_tav.SSLChannel(high, low, close, period)
	return [2][]float64{dn, up}
}

func WaddahAttar(close []float64, fast, slow, bbLen int, bbMult, mult float64) [2][]float64 {
	tr, ex := banta_tav.WaddahAttar(close, fast, slow, bbLen, bbMult, mult)
	return [2][]float64{tr, ex}
}

func McGinleyDynamic(src []float64, period int) []float64 {
	return banta_tav.McGinleyDynamic(src, period)
}

func ElderRay(high, low, close []float64, period int) [2][]float64 {
	bull, bear := banta_tav.ElderRay(high, low, close, period)
	return [2][]float64{bull, bear}
}

func RollingVolumeProfile(high, low, close, volume []float64, period, numBins int, valueAreaPct float64) [3][]float64 {
	poc, vah, val := banta_tav.RollingVolumeProfile(high, low, close, volume, period, numBins, valueAreaPct)
	return [3][]float64{poc, vah, val}
}

func CDLDOJI(o, h, l, c []float64) []float64 {
	return banta_tav.CDLDOJI(o, h, l, c)
}

func CDLMARUBOZU(o, h, l, c []float64) []float64 {
	return banta_tav.CDLMARUBOZU(o, h, l, c)
}

func CDLHARAMI(o, h, l, c []float64) []float64 {
	return banta_tav.CDLHARAMI(o, h, l, c)
}

func CDLEVENINGSTAR(o, h, l, c []float64) []float64 {
	return banta_tav.CDLEVENINGSTAR(o, h, l, c)
}

func CDL3WHITESOLDIERS(o, h, l, c []float64) []float64 {
	return banta_tav.CDL3WHITESOLDIERS(o, h, l, c)
}

func CDL3BLACKCROWS(o, h, l, c []float64) []float64 {
	return banta_tav.CDL3BLACKCROWS(o, h, l, c)
}

func CDLPIERCING(o, h, l, c []float64) []float64 {
	return banta_tav.CDLPIERCING(o, h, l, c)
}

func CDLDARKCLOUDCOVER(o, h, l, c []float64) []float64 {
	return banta_tav.CDLDARKCLOUDCOVER(o, h, l, c)
}

func Kalman1D(src []float64, processNoise, measNoise float64) []float64 {
	return banta_tav.Kalman1D(src, processNoise, measNoise)
}

func KalmanTrend(src []float64, processNoise, measNoise float64) [2][]float64 {
	lvl, vel := banta_tav.KalmanTrend(src, processNoise, measNoise)
	return [2][]float64{lvl, vel}
}

func LaguerreFilter(src []float64, gamma float64) []float64 {
	return banta_tav.LaguerreFilter(src, gamma)
}

func LaguerreRSI(src []float64, gamma float64) []float64 {
	return banta_tav.LaguerreRSI(src, gamma)
}

func Butterworth2(src []float64, period int) []float64 {
	return banta_tav.Butterworth2(src, period)
}

func GaussianFilter(src []float64, period, poles int) []float64 {
	return banta_tav.GaussianFilter(src, period, poles)
}

func ZScore(src []float64, period int) []float64 {
	return banta_tav.ZScore(src, period)
}

func Skew(src []float64, period int) []float64 {
	return banta_tav.Skew(src, period)
}

func Kurt(src []float64, period int) []float64 {
	return banta_tav.Kurt(src, period)
}

func RollingQuantile(src []float64, period int, q float64) []float64 {
	return banta_tav.RollingQuantile(src, period, q)
}

func RollingBeta(y, x []float64, period int) [2][]float64 {
	b, a := banta_tav.RollingBeta(y, x, period)
	return [2][]float64{b, a}
}

func RSquare(src []float64, period int) []float64 {
	return banta_tav.RSquare(src, period)
}

func Hurst(src []float64, period int) []float64 {
	return banta_tav.Hurst(src, period)
}

func FDI(src []float64, period int) []float64 {
	return banta_tav.FDI(src, period)
}

func ShannonEntropy(src []float64, period, numBins int) []float64 {
	return banta_tav.ShannonEntropy(src, period, numBins)
}

func ParkinsonVol(high, low []float64, period int) []float64 {
	return banta_tav.ParkinsonVol(high, low, period)
}

func GarmanKlassVol(open, high, low, close []float64, period int) []float64 {
	return banta_tav.GarmanKlassVol(open, high, low, close, period)
}

func YangZhangVol(open, high, low, close []float64, period int) []float64 {
	return banta_tav.YangZhangVol(open, high, low, close, period)
}

func LorentzianKNN(close, f1, f2, f3, f4 []float64, lookback, k, horizon, stride int) []float64 {
	return banta_tav.LorentzianKNN(close, f1, f2, f3, f4, lookback, k, horizon, stride)
}

func RollingKMeans3(src []float64, period, maxIter int) [4][]float64 {
	cls, low, mid, high := banta_tav.RollingKMeans3(src, period, maxIter)
	return [4][]float64{cls, low, mid, high}
}

type SyntheticBarSlice = banta_tav.SyntheticBarSlice

func RenkoFixed(open, high, low, close, volume []float64, brickSize float64, useWicks bool) SyntheticBarSlice {
	return banta_tav.RenkoFixed(open, high, low, close, volume, brickSize, useWicks)
}

func RenkoPct(open, high, low, close, volume []float64, pct float64, useWicks bool) SyntheticBarSlice {
	return banta_tav.RenkoPct(open, high, low, close, volume, pct, useWicks)
}

func RenkoATR(open, high, low, close, volume []float64, atrPeriod int, atrMult float64, useWicks bool) SyntheticBarSlice {
	return banta_tav.RenkoATR(open, high, low, close, volume, atrPeriod, atrMult, useWicks)
}

func RangeBars(open, high, low, close, volume []float64, rangeSize float64) SyntheticBarSlice {
	return banta_tav.RangeBars(open, high, low, close, volume, rangeSize)
}

func RangeBarsPct(open, high, low, close, volume []float64, pct float64) SyntheticBarSlice {
	return banta_tav.RangeBarsPct(open, high, low, close, volume, pct)
}

func VolumeBars(open, high, low, close, volume []float64, volumeThreshold float64) SyntheticBarSlice {
	return banta_tav.VolumeBars(open, high, low, close, volume, volumeThreshold)
}

func DollarBars(open, high, low, close, volume, quote []float64, quoteThreshold float64) SyntheticBarSlice {
	return banta_tav.DollarBars(open, high, low, close, volume, quote, quoteThreshold)
}

