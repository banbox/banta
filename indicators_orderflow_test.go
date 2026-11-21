package banta

import (
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

func makeOrderflowKlines() []Kline {
	// Spans multiple UTC sessions (1-hour bars starting at 2026-01-01 06:00 UTC)
	// with leading NaNs, isolated interior NaNs, zero-volume/zero-trade bars, and
	// varied taker buy ratios and trade sizes.
	const baseMS int64 = 1767247200000 // 2026-01-01 06:00:00 UTC
	const hourMS int64 = 3_600_000
	n := 60
	ks := make([]Kline, n)
	for i := 0; i < n; i++ {
		price := 30000.0 + float64((i*17)%29)*15.0
		vol := 100.0 + float64((i*13)%40)*5.0
		ratio := 0.25 + 0.05*float64(i%11) // in [0.25, 0.75]
		buyVol := vol * ratio
		trades := int64(20 + (i*7)%35)
		quote := vol * price

		switch i {
		case 0, 1:
			// Leading NaNs
			vol, buyVol, quote = math.NaN(), math.NaN(), math.NaN()
			trades = 0
		case 11:
			// Both volume and buyVolume NaN mid-stream
			vol, buyVol = math.NaN(), math.NaN()
		case 18:
			// Partial NaN: valid volume, NaN buyVolume, NaN quote
			buyVol = math.NaN()
			quote = math.NaN()
		case 23, 24, 25:
			// Three consecutive zero-volume, zero-trade quiet bars
			vol, buyVol, quote = 0, 0, 0
			trades = 0
		case 37:
			// Single isolated zero-volume bar inside active window
			vol, buyVol, quote = 0, 0, 0
			trades = 0
		case 42:
			// Session boundary bar (06:00 + 42h = Day 3 00:00 UTC) with NaN volume!
			vol, buyVol = math.NaN(), math.NaN()
		}

		ks[i] = Kline{
			Time:      baseMS + int64(i)*hourMS,
			Open:      price - 10,
			High:      price + 25,
			Low:       price - 20,
			Close:     price,
			Volume:    vol,
			Quote:     quote,
			BuyVolume: buyVol,
			TradeNum:  trades,
		}
	}
	return ks
}

func extractOrderflowCols(ks []Kline) (times []int64, vol, buyVol, quote, tradeNum []float64) {
	n := len(ks)
	times = make([]int64, n)
	vol = make([]float64, n)
	buyVol = make([]float64, n)
	quote = make([]float64, n)
	tradeNum = make([]float64, n)
	for i, k := range ks {
		times[i] = k.Time
		vol[i] = k.Volume
		buyVol[i] = k.BuyVolume
		quote[i] = k.Quote
		tradeNum[i] = float64(k.TradeNum)
	}
	return
}

func TestVolumeDeltaAndCVDHandOracleAndClone(t *testing.T) {
	nan := math.NaN()
	// Hand-calculated fixture:
	// Bar 0: vol=NaN, buy=NaN -> delta=NaN, cvd=NaN
	// Bar 1: vol=100, buy=65  -> delta=+30, cvd=+30
	// Bar 2: vol=80,  buy=20  -> delta=-40, cvd=-10
	// Bar 3: vol=50,  buy=NaN -> delta=NaN, cvd=NaN (isolated NaN skipped!)
	// Bar 4: vol=0,   buy=0   -> delta=0,   cvd=-10
	// Bar 5: vol=120, buy=90  -> delta=+60, cvd=+50
	// Bar 6: vol=40,  buy=40  -> delta=+40, cvd=+90 (pure taker buy)
	// Bar 7: vol=30,  buy=0   -> delta=-30, cvd=+60 (pure taker sell)
	ks := []Kline{
		{Time: 60_000, Close: 100, Volume: nan, BuyVolume: nan},
		{Time: 120_000, Close: 101, Volume: 100, BuyVolume: 65},
		{Time: 180_000, Close: 102, Volume: 80, BuyVolume: 20},
		{Time: 240_000, Close: 103, Volume: 50, BuyVolume: nan},
		{Time: 300_000, Close: 104, Volume: 0, BuyVolume: 0},
		{Time: 360_000, Close: 105, Volume: 120, BuyVolume: 90},
		{Time: 420_000, Close: 106, Volume: 40, BuyVolume: 40},
		{Time: 480_000, Close: 107, Volume: 30, BuyVolume: 0},
	}
	wantDelta := []float64{nan, 30, -40, nan, 0, 60, 40, -30}
	wantCVD := []float64{nan, 30, -10, nan, -10, 50, 90, 60}
	wantRoll3 := []float64{nan, nan, nan, nan, -10, 20, 100, 70}

	_, vol, buyVol, _, _ := extractOrderflowCols(ks)
	volCopy := append([]float64(nil), vol...)
	buyCopy := append([]float64(nil), buyVol...)

	assertExactOrTol(t, "tav.VolumeDelta hand", tav.VolumeDelta(vol, buyVol), wantDelta, 1e-12)
	assertExactOrTol(t, "tav.CVD hand", tav.CVD(vol, buyVol), wantCVD, 1e-12)
	assertExactOrTol(t, "tav.RollingCVD(3) hand", tav.RollingCVD(vol, buyVol, 3), wantRoll3, 1e-12)
	assertExactOrTol(t, "tav.RollingCVD(1)==VolumeDelta", tav.RollingCVD(vol, buyVol, 1), wantDelta, 1e-12)
	assertExactOrTol(t, "tav input immutability vol", vol, volCopy, 0)
	assertExactOrTol(t, "tav input immutability buyVol", buyVol, buyCopy, 0)

	if bad := tav.RollingCVD(vol, buyVol, 0); !math.IsNaN(bad[len(bad)-1]) {
		t.Fatalf("RollingCVD period=0 expected NaN, got %v", bad)
	}

	e, err := NewBarEnv("binance", "linear", "BTC/USDT:USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	var gotDelta, gotEnvDelta, gotCVD, gotEnvCVD, gotRoll3, gotEnvRoll3, gotRoll0 []float64
	var cloned *BarEnv
	split := 4
	RunFakeEnv(e, ks, func(i int, _ Kline) {
		gotDelta = append(gotDelta, VolumeDelta(e.Volume, e.BuyVolume).Get(0))
		gotEnvDelta = append(gotEnvDelta, EnvVolumeDelta(e).Get(0))
		gotCVD = append(gotCVD, CVD(e.Volume, e.BuyVolume).Get(0))
		gotEnvCVD = append(gotEnvCVD, EnvCVD(e).Get(0))
		gotRoll3 = append(gotRoll3, RollingCVD(e.Volume, e.BuyVolume, 3).Get(0))
		gotEnvRoll3 = append(gotEnvRoll3, EnvRollingCVD(e, 3).Get(0))
		gotRoll0 = append(gotRoll0, RollingCVD(e.Volume, e.BuyVolume, 0).Get(0))
		if i == split {
			cloned = e.Clone()
		}
	})

	assertExactOrTol(t, "banta.VolumeDelta hand", gotDelta, wantDelta, 1e-12)
	assertExactOrTol(t, "banta.EnvVolumeDelta hand", gotEnvDelta, wantDelta, 1e-12)
	assertExactOrTol(t, "banta.CVD hand", gotCVD, wantCVD, 1e-12)
	assertExactOrTol(t, "banta.EnvCVD hand", gotEnvCVD, wantCVD, 1e-12)
	assertExactOrTol(t, "banta.RollingCVD(3) hand", gotRoll3, wantRoll3, 1e-12)
	assertExactOrTol(t, "banta.EnvRollingCVD(3) hand", gotEnvRoll3, wantRoll3, 1e-12)
	for i, v := range gotRoll0 {
		if !math.IsNaN(v) {
			t.Fatalf("banta.RollingCVD(0)[%d] = %v, want NaN", i, v)
		}
	}

	// Mutate original env heavily first, then replay original fixture tail on cloned env
	// to prove Clone() has zero shared state/slice aliasing.
	_ = e.OnBar(600_000, 100, 110, 90, 105, 99999, 0, 99999, 10)
	_ = EnvCVD(e)
	_ = EnvRollingCVD(e, 3)

	var cloneCVD, cloneRoll3 []float64
	for i := split + 1; i < len(ks); i++ {
		b := ks[i]
		if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		cloneCVD = append(cloneCVD, EnvCVD(cloned).Get(0))
		cloneRoll3 = append(cloneRoll3, EnvRollingCVD(cloned, 3).Get(0))
	}
	assertExactOrTol(t, "CVD Clone isolation", cloneCVD, wantCVD[split+1:], 1e-12)
	assertExactOrTol(t, "RollingCVD Clone isolation", cloneRoll3, wantRoll3[split+1:], 1e-12)
}

func TestSessionCVDAnchorsAndEdgeCases(t *testing.T) {
	nan := math.NaN()
	const minMS int64 = 60_000
	const dayMS int64 = 86_400_000

	// 1. Test 00:00 UTC anchor (anchorMinutesUTC = 0) and 08:00 UTC anchor (anchorMinutesUTC = 480)
	// including small epoch timestamps where (ms - anchorMS) < 0 to verify floor division!
	// Timestamps on 1970-01-01 & 1970-01-02:
	// Bar 0: Day 0 07:30 UTC (450m)  -> vol=100, buy=70 (delta=+40)
	// Bar 1: Day 0 07:59 UTC (479m)  -> vol=60,  buy=20 (delta=-20)
	// Bar 2: Day 0 08:00 UTC (480m)  -> vol=50,  buy=40 (delta=+30) -> 08:00 UTC anchor resets here!
	// Bar 3: Day 0 23:59 UTC (1439m) -> vol=40,  buy=10 (delta=-20)
	// Bar 4: Day 1 00:00 UTC (1440m) -> vol=NaN, buy=NaN            -> 00:00 UTC anchor resets here (even on NaN first bar!)
	// Bar 5: Day 1 00:01 UTC (1441m) -> vol=80,  buy=55 (delta=+30) -> 00:00 UTC session starts fresh at +30!
	// Bar 6: Day 1 08:00 UTC (1920m) -> vol=90,  buy=30 (delta=-30) -> 08:00 UTC anchor resets here!
	ks := []Kline{
		{Time: 450 * minMS, Close: 10, Volume: 100, BuyVolume: 70},
		{Time: 479 * minMS, Close: 10, Volume: 60, BuyVolume: 20},
		{Time: 480 * minMS, Close: 10, Volume: 50, BuyVolume: 40},
		{Time: 1439 * minMS, Close: 10, Volume: 40, BuyVolume: 10},
		{Time: dayMS + 0*minMS, Close: 10, Volume: nan, BuyVolume: nan},
		{Time: dayMS + 1*minMS, Close: 10, Volume: 80, BuyVolume: 55},
		{Time: dayMS + 480*minMS, Close: 10, Volume: 90, BuyVolume: 30},
	}

	// Expected for anchor=0 (00:00 UTC):
	// Day 0 (bars 0..3): +40, +20, +50, +30
	// Day 1 (bars 4..6): NaN (reset!), +30, 0
	wantUTC0 := []float64{40, 20, 50, 30, nan, 30, 0}

	// Expected for anchor=480 (08:00 UTC):
	// Bucket -1 (bars 0..1, before Day 0 08:00): +40, +20
	// Bucket 0  (bars 2..5, Day 0 08:00 .. Day 1 07:59): +30, +10, NaN, +40
	// Bucket 1  (bar 6, Day 1 08:00): -30
	wantUTC480 := []float64{40, 20, 30, 10, nan, 40, -30}

	times, vol, buyVol, _, _ := extractOrderflowCols(ks)
	assertExactOrTol(t, "tav.SessionCVD(0)", tav.SessionCVD(times, vol, buyVol, 0), wantUTC0, 1e-12)
	assertExactOrTol(t, "tav.SessionCVD(480)", tav.SessionCVD(times, vol, buyVol, 480), wantUTC480, 1e-12)

	e, err := NewBarEnv("binance", "linear", "ETH/USDT:USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	var got0, got480 []float64
	var cloned *BarEnv
	split := 4 // Clone right at the NaN session-reset bar!
	RunFakeEnv(e, ks, func(i int, _ Kline) {
		s0 := SessionCVD(e, 0)
		s480 := SessionCVD(e, 480)
		if s0 == s480 {
			t.Fatal("SessionCVD reused cached Series across distinct anchorMinutesUTC")
		}
		got0 = append(got0, s0.Get(0))
		got480 = append(got480, s480.Get(0))
		if i == split {
			cloned = e.Clone()
		}
	})
	assertExactOrTol(t, "banta.SessionCVD(0)", got0, wantUTC0, 1e-12)
	assertExactOrTol(t, "banta.SessionCVD(480)", got480, wantUTC480, 1e-12)

	// Poison original env after Clone, then verify cloned env continues identically.
	_ = e.OnBar(dayMS+2*minMS, 10, 10, 10, 10, 5000, 0, 5000, 1)
	_ = SessionCVD(e, 0)
	_ = SessionCVD(e, 480)

	var clone0, clone480 []float64
	for i := split + 1; i < len(ks); i++ {
		b := ks[i]
		if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		clone0 = append(clone0, SessionCVD(cloned, 0).Get(0))
		clone480 = append(clone480, SessionCVD(cloned, 480).Get(0))
	}
	assertExactOrTol(t, "SessionCVD(0) Clone", clone0, wantUTC0[split+1:], 1e-12)
	assertExactOrTol(t, "SessionCVD(480) Clone", clone480, wantUTC480[split+1:], 1e-12)
}

func TestTakerBuyRatioAndAvgTradeQuoteHandOracle(t *testing.T) {
	nan := math.NaN()
	// Hand-calculated test including float cancellation down to all-zero window:
	// Bar 0: vol=0.1, buy=0.06, quote=1000, trades=10 -> r1=0.6,   r2=NaN, q1=100, q2=NaN
	// Bar 1: vol=0.2, buy=0.09, quote=3000, trades=10 -> r1=0.45,  r2=0.5, q1=300, q2=200
	// Bar 2: vol=0.0, buy=0.0,  quote=0,    trades=0  -> r1=NaN,   r2=0.45 (0.09/0.2), q1=NaN, q2=300 (3000/10)
	// Bar 3: vol=0.0, buy=0.0,  quote=0,    trades=0  -> r1=NaN,   r2=NaN (window [0,0] must not emit float residual!), q1=NaN, q2=NaN
	// Bar 4: vol=NaN, buy=0.5,  quote=NaN,  trades=5  -> r1=NaN,   r2=NaN, q1=NaN, q2=NaN
	// Bar 5: vol=0.4, buy=0.3,  quote=1500, trades=15 -> r1=0.75,  r2=0.75 (window [0, 0.4] -> 0.3/0.4), q1=100, q2=100 (1500/15)
	ks := []Kline{
		{Time: 1 * 60_000, Close: 10, Volume: 0.1, BuyVolume: 0.06, Quote: 1000, TradeNum: 10},
		{Time: 2 * 60_000, Close: 10, Volume: 0.2, BuyVolume: 0.09, Quote: 3000, TradeNum: 10},
		{Time: 3 * 60_000, Close: 10, Volume: 0.0, BuyVolume: 0.0, Quote: 0, TradeNum: 0},
		{Time: 4 * 60_000, Close: 10, Volume: 0.0, BuyVolume: 0.0, Quote: 0, TradeNum: 0},
		{Time: 5 * 60_000, Close: 10, Volume: nan, BuyVolume: 0.5, Quote: nan, TradeNum: 5},
		{Time: 6 * 60_000, Close: 10, Volume: 0.4, BuyVolume: 0.3, Quote: 1500, TradeNum: 15},
	}
	wantR1 := []float64{0.6, 0.45, nan, nan, nan, 0.75}
	wantR2 := []float64{nan, 0.5, 0.45, nan, nan, 0.75}
	wantQ1 := []float64{100, 300, nan, nan, nan, 100}
	wantQ2 := []float64{nan, 200, 300, nan, nan, 100}
	wantS1 := []float64{0.01, 0.02, nan, nan, nan, 0.4 / 15.0}

	_, vol, buyVol, quote, tradeNum := extractOrderflowCols(ks)
	assertExactOrTol(t, "tav.TakerBuyRatio(1)", tav.TakerBuyRatio(vol, buyVol, 1), wantR1, 1e-12)
	assertExactOrTol(t, "tav.TakerBuyRatio(0)", tav.TakerBuyRatio(vol, buyVol, 0), wantR1, 1e-12)
	assertExactOrTol(t, "tav.TakerBuyRatio(2)", tav.TakerBuyRatio(vol, buyVol, 2), wantR2, 1e-12)
	assertExactOrTol(t, "tav.AvgTradeQuote(1)", tav.AvgTradeQuote(quote, tradeNum, 1), wantQ1, 1e-12)
	assertExactOrTol(t, "tav.AvgTradeQuote(0)", tav.AvgTradeQuote(quote, tradeNum, 0), wantQ1, 1e-12)
	assertExactOrTol(t, "tav.AvgTradeQuote(2)", tav.AvgTradeQuote(quote, tradeNum, 2), wantQ2, 1e-12)
	assertExactOrTol(t, "tav.AvgTradeSize(1)", tav.AvgTradeSize(vol, tradeNum, 1), wantS1, 1e-12)

	// Negative volume / negative tradeNum must output NaN.
	assertExactOrTol(t, "tav.TakerBuyRatio neg vol", tav.TakerBuyRatio([]float64{-10, 10}, []float64{5, 4}, 1), []float64{nan, 0.4}, 1e-12)
	assertExactOrTol(t, "tav.AvgTradeQuote neg trades", tav.AvgTradeQuote([]float64{100, 200}, []float64{-5, 10}, 1), []float64{nan, 20}, 1e-12)

	e, err := NewBarEnv("binance", "linear", "SOL/USDT:USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	var gotR1, gotR0, gotR2, gotQ1, gotQ2, gotS1 []float64
	RunFakeEnv(e, ks, func(_ int, _ Kline) {
		gotR1 = append(gotR1, EnvTakerBuyRatio(e, 1).Get(0))
		gotR0 = append(gotR0, TakerBuyRatio(e.Volume, e.BuyVolume, 0).Get(0))
		gotR2 = append(gotR2, EnvTakerBuyRatio(e, 2).Get(0))
		gotQ1 = append(gotQ1, EnvAvgTradeQuote(e, 1).Get(0))
		gotQ2 = append(gotQ2, EnvAvgTradeQuote(e, 2).Get(0))
		gotS1 = append(gotS1, EnvAvgTradeSize(e, 1).Get(0))
	})
	assertExactOrTol(t, "banta.EnvTakerBuyRatio(1)", gotR1, wantR1, 1e-12)
	assertExactOrTol(t, "banta.TakerBuyRatio(0)", gotR0, wantR1, 1e-12)
	assertExactOrTol(t, "banta.EnvTakerBuyRatio(2)", gotR2, wantR2, 1e-12)
	assertExactOrTol(t, "banta.EnvAvgTradeQuote(1)", gotQ1, wantQ1, 1e-12)
	assertExactOrTol(t, "banta.EnvAvgTradeQuote(2)", gotQ2, wantQ2, 1e-12)
	assertExactOrTol(t, "banta.EnvAvgTradeSize(1)", gotS1, wantS1, 1e-12)
}

func TestOrderflowStateVectorExactParityAndClone(t *testing.T) {
	ks := makeOrderflowKlines()
	times, vol, buyVol, quote, tradeNum := extractOrderflowCols(ks)

	wantVD := tav.VolumeDelta(vol, buyVol)
	wantCVD := tav.CVD(vol, buyVol)
	wantRCVD5 := tav.RollingCVD(vol, buyVol, 5)
	wantSCVD0 := tav.SessionCVD(times, vol, buyVol, 0)
	wantSCVD480 := tav.SessionCVD(times, vol, buyVol, 480)
	wantSCVD810 := tav.SessionCVD(times, vol, buyVol, 810)
	wantTBR1 := tav.TakerBuyRatio(vol, buyVol, 1)
	wantTBR6 := tav.TakerBuyRatio(vol, buyVol, 6)
	wantATQ1 := tav.AvgTradeQuote(quote, tradeNum, 1)
	wantATQ5 := tav.AvgTradeQuote(quote, tradeNum, 5)
	wantATS4 := tav.AvgTradeSize(vol, tradeNum, 4)

	e, err := NewBarEnv("binance", "linear", "BTC/USDT:USDT", "1h")
	if err != nil {
		t.Fatal(err)
	}
	e.MaxCache = 16 // Also exercise TrimOverflow / Cut during streaming!

	var (
		gotVD, gotCVD, gotRCVD5          []float64
		gotSCVD0, gotSCVD480, gotSCVD810 []float64
		gotTBR1, gotTBR6                 []float64
		gotATQ1, gotATQ5, gotATS4        []float64
		cloned                           *BarEnv
		split                            = len(ks) / 2
	)
	RunFakeEnv(e, ks, func(i int, _ Kline) {
		gotVD = append(gotVD, VolumeDelta(e.Volume, e.BuyVolume).Get(0))
		gotCVD = append(gotCVD, CVD(e.Volume, e.BuyVolume).Get(0))
		gotRCVD5 = append(gotRCVD5, RollingCVD(e.Volume, e.BuyVolume, 5).Get(0))
		gotSCVD0 = append(gotSCVD0, SessionCVD(e, 0).Get(0))
		gotSCVD480 = append(gotSCVD480, SessionCVD(e, 480).Get(0))
		gotSCVD810 = append(gotSCVD810, SessionCVD(e, 810).Get(0))
		gotTBR1 = append(gotTBR1, TakerBuyRatio(e.Volume, e.BuyVolume, 1).Get(0))
		gotTBR6 = append(gotTBR6, TakerBuyRatio(e.Volume, e.BuyVolume, 6).Get(0))
		gotATQ1 = append(gotATQ1, AvgTradeQuote(e.Quote, e.TradeNum, 1).Get(0))
		gotATQ5 = append(gotATQ5, AvgTradeQuote(e.Quote, e.TradeNum, 5).Get(0))
		gotATS4 = append(gotATS4, AvgTradeSize(e.Volume, e.TradeNum, 4).Get(0))
		if i == split {
			cloned = e.Clone()
		}
	})

	assertExactOrTol(t, "VolumeDelta parity", gotVD, wantVD, 0)
	assertExactOrTol(t, "CVD parity", gotCVD, wantCVD, 0)
	assertExactOrTol(t, "RollingCVD(5) parity", gotRCVD5, wantRCVD5, 0)
	assertExactOrTol(t, "SessionCVD(0) parity", gotSCVD0, wantSCVD0, 0)
	assertExactOrTol(t, "SessionCVD(480) parity", gotSCVD480, wantSCVD480, 0)
	assertExactOrTol(t, "SessionCVD(810) parity", gotSCVD810, wantSCVD810, 0)
	assertExactOrTol(t, "TakerBuyRatio(1) parity", gotTBR1, wantTBR1, 0)
	assertExactOrTol(t, "TakerBuyRatio(6) parity", gotTBR6, wantTBR6, 0)
	assertExactOrTol(t, "AvgTradeQuote(1) parity", gotATQ1, wantATQ1, 0)
	assertExactOrTol(t, "AvgTradeQuote(5) parity", gotATQ5, wantATQ5, 0)
	assertExactOrTol(t, "AvgTradeSize(4) parity", gotATS4, wantATS4, 0)

	// Verify CVD and SessionCVD recovered after interior NaNs at bars 11, 18, 42.
	if math.IsNaN(gotCVD[len(gotCVD)-1]) || math.IsNaN(gotSCVD0[len(gotSCVD0)-1]) {
		t.Fatal("CVD or SessionCVD was permanently poisoned by interior NaN")
	}

	// Verify cloned environment produces exact tail outputs independently of original env.
	var cCVD, cRCVD5, cSCVD480, cTBR6, cATQ5, cATS4 []float64
	for i := split + 1; i < len(ks); i++ {
		b := ks[i]
		if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		cCVD = append(cCVD, CVD(cloned.Volume, cloned.BuyVolume).Get(0))
		cRCVD5 = append(cRCVD5, RollingCVD(cloned.Volume, cloned.BuyVolume, 5).Get(0))
		cSCVD480 = append(cSCVD480, SessionCVD(cloned, 480).Get(0))
		cTBR6 = append(cTBR6, TakerBuyRatio(cloned.Volume, cloned.BuyVolume, 6).Get(0))
		cATQ5 = append(cATQ5, AvgTradeQuote(cloned.Quote, cloned.TradeNum, 5).Get(0))
		cATS4 = append(cATS4, AvgTradeSize(cloned.Volume, cloned.TradeNum, 4).Get(0))
	}
	assertExactOrTol(t, "Clone CVD", cCVD, wantCVD[split+1:], 0)
	assertExactOrTol(t, "Clone RollingCVD(5)", cRCVD5, wantRCVD5[split+1:], 0)
	assertExactOrTol(t, "Clone SessionCVD(480)", cSCVD480, wantSCVD480[split+1:], 0)
	assertExactOrTol(t, "Clone TakerBuyRatio(6)", cTBR6, wantTBR6[split+1:], 0)
	assertExactOrTol(t, "Clone AvgTradeQuote(5)", cATQ5, wantATQ5[split+1:], 0)
	assertExactOrTol(t, "Clone AvgTradeSize(4)", cATS4, wantATS4[split+1:], 0)
}

func TestOrderflowCacheKeysNoCollision(t *testing.T) {
	e, err := NewBarEnv("binance", "linear", "BTC/USDT:USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.OnBar(60_000, 100, 105, 95, 102, 200, 20400, 120, 40); err != nil {
		t.Fatal(err)
	}
	assertDistinct := func(name string, a, b *Series) {
		t.Helper()
		if a == b {
			t.Fatalf("%s reused cached Series across distinct inputs or parameters", name)
		}
	}

	buyAlt := e.BuyVolume.Mul(0.8)
	volAlt := e.Volume.Mul(1.5)
	tradesAlt := e.TradeNum.Add(10.0)

	assertDistinct("VolumeDelta buyVol", VolumeDelta(e.Volume, e.BuyVolume), VolumeDelta(e.Volume, buyAlt))
	assertDistinct("VolumeDelta vol", VolumeDelta(e.Volume, e.BuyVolume), VolumeDelta(volAlt, e.BuyVolume))
	assertDistinct("CVD buyVol", CVD(e.Volume, e.BuyVolume), CVD(e.Volume, buyAlt))
	assertDistinct("CVD vol", CVD(e.Volume, e.BuyVolume), CVD(volAlt, e.BuyVolume))
	assertDistinct("RollingCVD buyVol", RollingCVD(e.Volume, e.BuyVolume, 5), RollingCVD(e.Volume, buyAlt, 5))
	assertDistinct("RollingCVD period", RollingCVD(e.Volume, e.BuyVolume, 5), RollingCVD(e.Volume, e.BuyVolume, 10))
	assertDistinct("SessionCVD anchor", SessionCVD(e, 0), SessionCVD(e, 480))
	assertDistinct("SessionCVD anchor 480 vs 810", SessionCVD(e, 480), SessionCVD(e, 810))
	assertDistinct("TakerBuyRatio buyVol", TakerBuyRatio(e.Volume, e.BuyVolume, 5), TakerBuyRatio(e.Volume, buyAlt, 5))
	assertDistinct("TakerBuyRatio period", TakerBuyRatio(e.Volume, e.BuyVolume, 1), TakerBuyRatio(e.Volume, e.BuyVolume, 5))
	assertDistinct("AvgTradeQuote tradeNum", AvgTradeQuote(e.Quote, e.TradeNum, 5), AvgTradeQuote(e.Quote, tradesAlt, 5))
	assertDistinct("AvgTradeQuote period", AvgTradeQuote(e.Quote, e.TradeNum, 1), AvgTradeQuote(e.Quote, e.TradeNum, 5))
	assertDistinct("AvgTradeSize tradeNum", AvgTradeSize(e.Volume, e.TradeNum, 5), AvgTradeSize(e.Volume, tradesAlt, 5))
	assertDistinct("AvgTradeSize period", AvgTradeSize(e.Volume, e.TradeNum, 1), AvgTradeSize(e.Volume, e.TradeNum, 5))
	assertDistinct("TakerBuyRatio vs AvgTradeQuote same args",
		TakerBuyRatio(e.Volume, e.BuyVolume, 1),
		AvgTradeQuote(e.Volume, e.BuyVolume, 1))
	assertDistinct("AvgTradeQuote vs AvgTradeSize same args",
		AvgTradeQuote(e.Volume, e.TradeNum, 1),
		AvgTradeSize(e.Volume, e.TradeNum, 1))
}
