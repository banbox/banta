package banta

import (
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

func makeMultiWeekIntradayKlines() []Kline {
	// 120 4-hour bars (20 days = ~3 weeks) starting at 2026-01-01 00:00 UTC (Thursday),
	// crossing multiple daily anchors (00:00 UTC, 08:00 UTC) and UTC Monday 00:00 boundaries,
	// with leading NaNs, isolated middle NaNs, and zero-volume bars.
	const baseMS int64 = 1767225600000 // 2026-01-01 00:00:00 UTC (Thursday)
	const stepMS int64 = 4 * 3_600_000
	n := 120
	ks := make([]Kline, n)
	for i := 0; i < n; i++ {
		wave := 18.0*math.Sin(float64(i)*0.27) + 6.0*math.Cos(float64(i)*0.61)
		drift := float64(i) * 0.35
		o := 200.0 + wave + drift
		c := o + 3.5*math.Sin(float64(i)*0.9)
		h := math.Max(o, c) + 2.2 + float64(i%5)*0.6
		l := math.Min(o, c) - 2.0 - float64((i+2)%4)*0.5
		v := 120.0 + float64((i*19)%80)*4.0

		switch i {
		case 0, 1:
			o, h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()
		case 19:
			o, h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()
		case 31:
			v = 0
		case 54: // Session boundary with isolated NaN
			o, h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()
		case 83:
			v = math.NaN()
		}

		ks[i] = Kline{
			Time:   baseMS + int64(i)*stepMS,
			Open:   o,
			High:   h,
			Low:    l,
			Close:  c,
			Volume: v,
		}
	}
	return ks
}

func extractTimesOHLCV(ks []Kline) (times []int64, o, h, l, c, v []float64) {
	n := len(ks)
	times = make([]int64, n)
	o = make([]float64, n)
	h = make([]float64, n)
	l = make([]float64, n)
	c = make([]float64, n)
	v = make([]float64, n)
	for i, k := range ks {
		times[i] = k.Time
		o[i] = k.Open
		h[i] = k.High
		l[i] = k.Low
		c[i] = k.Close
		v[i] = k.Volume
	}
	return
}

func TestPineStateOperatorsHandOracleAndClone(t *testing.T) {
	nan := math.NaN()
	// Hand-crafted sequence:
	// idx:  0    1     2     3     4     5     6     7     8
	// cond: 0    NaN   1     0     -2    NaN   0     5     0
	// src:  10   20    30    35    40    NaN   38    32    25
	cond := []float64{0, nan, 1, 0, -2, nan, 0, 5, 0}
	src := []float64{10, 20, 30, 35, 40, nan, 38, 32, 25}

	wantBarsSince := []float64{nan, nan, 0, 1, 0, 1, 2, 0, 1}
	wantVW0 := []float64{nan, nan, 30, 30, 40, 40, 40, 32, 32}
	wantVW1 := []float64{nan, nan, nan, nan, 30, 30, 30, 40, 40}
	wantVW2 := []float64{nan, nan, nan, nan, nan, nan, nan, 30, 30}
	wantCum := []float64{10, 30, 60, 95, 135, nan, 173, 205, 230}
	// Rising(2): 3 valid bars, 2 consecutive strict rises:
	// idx 0: [10] -> NaN
	// idx 1: [10,20] -> NaN
	// idx 2: [10,20,30] -> 1.0
	// idx 3: [20,30,35] -> 1.0
	// idx 4: [30,35,40] -> 1.0
	// idx 5: NaN -> NaN
	// idx 6: [38] -> NaN
	// idx 7: [38,32] -> NaN
	// idx 8: [38,32,25] -> 0.0 (for Rising(2)), 1.0 (for Falling(2))!
	wantRise2 := []float64{nan, nan, 1, 1, 1, nan, nan, nan, 0}
	wantFall2 := []float64{nan, nan, 0, 0, 0, nan, nan, nan, 1}
	wantRise1 := []float64{nan, 1, 1, 1, 1, nan, nan, 0, 0}
	wantFall1 := []float64{nan, 0, 0, 0, 0, nan, nan, 1, 1}

	assertExactOrTol(t, "tav.BarsSince", tav.BarsSince(cond), wantBarsSince, 0)
	assertExactOrTol(t, "tav.ValueWhen(0)", tav.ValueWhen(cond, src, 0), wantVW0, 0)
	assertExactOrTol(t, "tav.ValueWhen(1)", tav.ValueWhen(cond, src, 1), wantVW1, 0)
	assertExactOrTol(t, "tav.ValueWhen(2)", tav.ValueWhen(cond, src, 2), wantVW2, 0)
	assertExactOrTol(t, "tav.Cum", tav.Cum(src), wantCum, 1e-12)
	assertExactOrTol(t, "tav.Rising(2)", tav.Rising(src, 2), wantRise2, 0)
	assertExactOrTol(t, "tav.Falling(2)", tav.Falling(src, 2), wantFall2, 0)
	assertExactOrTol(t, "tav.Rising(1)", tav.Rising(src, 1), wantRise1, 0)
	assertExactOrTol(t, "tav.Falling(1)", tav.Falling(src, 1), wantFall1, 0)

	// Ties must return 0.0 (strict monotonicity required).
	assertExactOrTol(t, "tav.Rising tie", tav.Rising([]float64{10, 12, 12}, 2), []float64{nan, nan, 0}, 0)
	assertExactOrTol(t, "tav.Falling tie", tav.Falling([]float64{12, 10, 10}, 2), []float64{nan, nan, 0}, 0)

	// Replay through BarEnv + Clone isolation at bar 4.
	ks := make([]Kline, len(src))
	for i := range src {
		ks[i] = Kline{Time: int64(i+1) * 60_000, Open: cond[i], High: src[i], Low: src[i], Close: src[i], Volume: 1}
	}
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	var gotBS, gotVW0, gotVW1, gotVW2, gotCum, gotR2, gotF2 []float64
	var cloned *BarEnv
	split := 4
	RunFakeEnv(e, ks, func(i int, _ Kline) {
		gotBS = append(gotBS, BarsSince(e.Open).Get(0))
		gotVW0 = append(gotVW0, ValueWhen(e.Open, e.Close, 0).Get(0))
		gotVW1 = append(gotVW1, ValueWhen(e.Open, e.Close, 1).Get(0))
		gotVW2 = append(gotVW2, ValueWhen(e.Open, e.Close, 2).Get(0))
		gotCum = append(gotCum, Cum(e.Close).Get(0))
		gotR2 = append(gotR2, Rising(e.Close, 2).Get(0))
		gotF2 = append(gotF2, Falling(e.Close, 2).Get(0))
		if i == split {
			cloned = e.Clone()
		}
	})
	assertExactOrTol(t, "banta.BarsSince", gotBS, wantBarsSince, 0)
	assertExactOrTol(t, "banta.ValueWhen(0)", gotVW0, wantVW0, 0)
	assertExactOrTol(t, "banta.ValueWhen(1)", gotVW1, wantVW1, 0)
	assertExactOrTol(t, "banta.ValueWhen(2)", gotVW2, wantVW2, 0)
	assertExactOrTol(t, "banta.Cum", gotCum, wantCum, 1e-12)
	assertExactOrTol(t, "banta.Rising(2)", gotR2, wantRise2, 0)
	assertExactOrTol(t, "banta.Falling(2)", gotF2, wantFall2, 0)

	// Poison original env and verify cloned env produces exact tail.
	_ = e.OnBar(999_000, 1, 9999, 9999, 9999, 1, 0, 0, 0)
	_ = BarsSince(e.Open)
	_ = ValueWhen(e.Open, e.Close, 1)
	_ = Cum(e.Close)
	_ = Rising(e.Close, 2)
	_ = Falling(e.Close, 2)

	var cBS, cVW1, cCum, cF2 []float64
	for i := split + 1; i < len(ks); i++ {
		b := ks[i]
		_ = cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, 0, 0, 0)
		cBS = append(cBS, BarsSince(cloned.Open).Get(0))
		cVW1 = append(cVW1, ValueWhen(cloned.Open, cloned.Close, 1).Get(0))
		cCum = append(cCum, Cum(cloned.Close).Get(0))
		cF2 = append(cF2, Falling(cloned.Close, 2).Get(0))
	}
	assertExactOrTol(t, "Clone BarsSince", cBS, wantBarsSince[split+1:], 0)
	assertExactOrTol(t, "Clone ValueWhen(1)", cVW1, wantVW1[split+1:], 0)
	assertExactOrTol(t, "Clone Cum", cCum, wantCum[split+1:], 1e-12)
	assertExactOrTol(t, "Clone Falling(2)", cF2, wantFall2[split+1:], 0)
}

func TestSessionWeeklyVWAPAndPivotsHandOracle(t *testing.T) {
	nan := math.NaN()
	const dayMS int64 = 86_400_000
	const hourMS int64 = 3_600_000

	// Construct 5 bars spanning Sun 1970-01-04 (Day 3) -> Mon 1970-01-05 (Day 4):
	// Bar 0: Sun 10:00 UTC -> O=98,  H=105, L=95,  C=100 (hlc3=100), V=10
	// Bar 1: Sun 20:00 UTC -> O=100, H=116, L=104, C=110 (hlc3=110), V=30
	//   End of Sun (Day 3): PrevO=98, PrevH=116, PrevL=95, PrevC=110 (range=21)
	//   Sun VWAP: bar0=100 (std=0), bar1=(100*10+110*30)/40 = 107.5
	//   Sun bar1 var = (10*10000 + 30*12100)/40 - 107.5^2 = 11575 - 11556.25 = 18.75 -> std = sqrt(18.75)
	// Bar 2: Mon 00:00 UTC -> O=110, H=122, L=118, C=120 (hlc3=120), V=20 -> New Day AND New UTC Week!
	// Bar 3: Mon 06:00 UTC -> O=nan, H=nan, L=nan, C=nan,            V=nan -> Isolated NaN: VWAP=NaN, but DailyPivots remain fixed!
	// Bar 4: Mon 12:00 UTC -> O=120, H=132, L=128, C=130 (hlc3=130), V=20 -> Mon VWAP = (120*20 + 130*20)/40 = 125
	ks := []Kline{
		{Time: 3*dayMS + 10*hourMS, Open: 98, High: 105, Low: 95, Close: 100, Volume: 10},
		{Time: 3*dayMS + 20*hourMS, Open: 100, High: 116, Low: 104, Close: 110, Volume: 30},
		{Time: 4*dayMS + 0*hourMS, Open: 110, High: 122, Low: 118, Close: 120, Volume: 20},
		{Time: 4*dayMS + 6*hourMS, Open: nan, High: nan, Low: nan, Close: nan, Volume: nan},
		{Time: 4*dayMS + 12*hourMS, Open: 120, High: 132, Low: 128, Close: 130, Volume: 20},
	}

	sd1 := math.Sqrt(18.75)
	sd4 := 5.0 // var = (20*14400 + 20*16900)/40 - 125^2 = 15650 - 15625 = 25 -> sqrt(25) = 5!
	wantVWAP := []float64{100, 107.5, 120, nan, 125}
	wantUp2 := []float64{100, 107.5 + 2*sd1, 120, nan, 125 + 2*sd4}
	wantDn2 := []float64{100, 107.5 - 2*sd1, 120, nan, 125 - 2*sd4}

	times, o, h, l, c, v := extractTimesOHLCV(ks)
	assertExactOrTol(t, "tav.SessionVWAP", tav.SessionVWAP(times, h, l, c, v, 0), wantVWAP, 1e-12)
	assertExactOrTol(t, "tav.WeeklyVWAP", tav.WeeklyVWAP(times, h, l, c, v), wantVWAP, 1e-12)
	gotV, gotU, gotL := tav.SessionVWAPBands(times, h, l, c, v, 0, 2.0)
	assertExactOrTol(t, "tav.SessionVWAPBands mid", gotV, wantVWAP, 1e-12)
	assertExactOrTol(t, "tav.SessionVWAPBands up", gotU, wantUp2, 1e-12)
	assertExactOrTol(t, "tav.SessionVWAPBands dn", gotL, wantDn2, 1e-12)

	// Verify Classic, Fibonacci, Camarilla, Woodie pivot levels on Day 4 from Day 3 (H=116, L=95, C=110, R=21):
	// Classic: P = (116+95+110)/3 = 107; R1=2*107-95=119; S1=2*107-116=98; R2=107+21=128; S2=107-21=86; R3=116+2*(107-95)=140; S3=95-2*(116-107)=77
	pC, r1C, r2C, r3C, s1C, s2C, s3C := tav.DailyPivotPoints(times, o, h, l, c, "classic", 0)
	assertExactOrTol(t, "Classic P", pC, []float64{nan, nan, 107, 107, 107}, 1e-12)
	assertExactOrTol(t, "Classic R1", r1C, []float64{nan, nan, 119, 119, 119}, 1e-12)
	assertExactOrTol(t, "Classic R2", r2C, []float64{nan, nan, 128, 128, 128}, 1e-12)
	assertExactOrTol(t, "Classic R3", r3C, []float64{nan, nan, 140, 140, 140}, 1e-12)
	assertExactOrTol(t, "Classic S1", s1C, []float64{nan, nan, 98, 98, 98}, 1e-12)
	assertExactOrTol(t, "Classic S2", s2C, []float64{nan, nan, 86, 86, 86}, 1e-12)
	assertExactOrTol(t, "Classic S3", s3C, []float64{nan, nan, 77, 77, 77}, 1e-12)

	// Fibonacci: P=107, R1=107+0.382*21, R2=107+0.618*21, R3=128
	pF, r1F, r2F, r3F, s1F, _, _ := tav.DailyPivotPoints(times, o, h, l, c, "fibonacci", 0)
	assertExactOrTol(t, "Fib P", pF, []float64{nan, nan, 107, 107, 107}, 1e-12)
	assertExactOrTol(t, "Fib R1", r1F, []float64{nan, nan, 107 + 0.382*21, 107 + 0.382*21, 107 + 0.382*21}, 1e-12)
	assertExactOrTol(t, "Fib R2", r2F, []float64{nan, nan, 107 + 0.618*21, 107 + 0.618*21, 107 + 0.618*21}, 1e-12)
	assertExactOrTol(t, "Fib R3", r3F, []float64{nan, nan, 128, 128, 128}, 1e-12)
	assertExactOrTol(t, "Fib S1", s1F, []float64{nan, nan, 107 - 0.382*21, 107 - 0.382*21, 107 - 0.382*21}, 1e-12)

	// Camarilla: P=107, R3=110 + 21*1.1/4 = 115.775, S3=110 - 21*1.1/4 = 104.225
	_, _, _, r3Cam, _, _, s3Cam := tav.DailyPivotPoints(times, o, h, l, c, "camarilla", 0)
	assertExactOrTol(t, "Camarilla R3", r3Cam, []float64{nan, nan, 115.775, 115.775, 115.775}, 1e-12)
	assertExactOrTol(t, "Camarilla S3", s3Cam, []float64{nan, nan, 104.225, 104.225, 104.225}, 1e-12)

	// Woodie: P = (116 + 95 + 2*110)/4 = 431/4 = 107.75; R1 = 2*107.75 - 95 = 120.5; S1 = 2*107.75 - 116 = 99.5
	pW, r1W, _, _, s1W, _, _ := tav.DailyPivotPoints(times, o, h, l, c, "woodie", 0)
	assertExactOrTol(t, "Woodie P", pW, []float64{nan, nan, 107.75, 107.75, 107.75}, 1e-12)
	assertExactOrTol(t, "Woodie R1", r1W, []float64{nan, nan, 120.5, 120.5, 120.5}, 1e-12)
	assertExactOrTol(t, "Woodie S1", s1W, []float64{nan, nan, 99.5, 99.5, 99.5}, 1e-12)
}

func TestModernTrendHandOracles(t *testing.T) {
	nan := math.NaN()

	// 1. McGinleyDynamic hand-calculated 4-bar oracle (period=4):
	// bar 0: NaN -> NaN
	// bar 1: 100 -> 100
	// bar 2: 110 -> 100 + (110-100)/(4*(1.1)^4) = 100 + 10 / (4 * 1.4641)
	// bar 3: 110 -> md2 + (110-md2)/(4*(110/md2)^4)
	md2 := 100.0 + 10.0/(4.0*math.Pow(1.1, 4))
	md3 := md2 + (110.0-md2)/(4.0*math.Pow(110.0/md2, 4))
	gotMD := tav.McGinleyDynamic([]float64{nan, 100, 110, nan, 110}, 4)
	assertExactOrTol(t, "McGinleyDynamic hand", gotMD, []float64{nan, 100, md2, nan, md3}, 1e-12)

	// 2. Vortex hand-calculated 3-bar oracle (period=2):
	// bar 0: H=12, L=8,  C=10 -> NaN
	// bar 1: H=15, L=11, C=14 -> vm+=|15-8|=7, vm-=|11-12|=1, tr=max(4,5,1)=5 -> warmup NaN
	// bar 2: H=18, L=13, C=17 -> vm+=|18-11|=7, vm-=|13-15|=2, tr=max(5,4,1)=5 -> VI+=(7+7)/10=1.4, VI-=(1+2)/10=0.3
	vip, vim := tav.Vortex([]float64{12, 15, 18}, []float64{8, 11, 13}, []float64{10, 14, 17}, 2)
	assertExactOrTol(t, "Vortex VI+ hand", vip, []float64{nan, nan, 1.4}, 1e-12)
	assertExactOrTol(t, "Vortex VI- hand", vim, []float64{nan, nan, 0.3}, 1e-12)

	// 3. Fractals (n=2, 5-bar window) causal confirmation & tie rejection:
	fh := []float64{10, 12, 20, 15, 11, 16, 16, 12, 10}
	fl := []float64{9, 8, 5, 7, 8, 6, 4, 7, 9}
	upF, dnF := tav.Fractals(fh, fl, 2)
	// Peak 20 at idx 2 confirmed at idx 4; tied highs 16,16 at idx 5,6 rejected!
	// Trough 5 at idx 2 confirmed at idx 4; trough 4 at idx 6 confirmed at idx 8!
	assertExactOrTol(t, "Fractals up", upF, []float64{nan, nan, nan, nan, 20, nan, nan, nan, nan}, 0)
	assertExactOrTol(t, "Fractals dn", dnF, []float64{nan, nan, nan, nan, 5, nan, nan, nan, 4}, 0)

	// 4. RollingVolumeProfile hand-calculated POC / VAH / VAL (period=3, numBins=4, vaPct=0.70):
	// Range [100, 140], binSize = 10 -> bins [100..110], [110..120], [120..130], [130..140]
	// Bar 0: H=140, L=100, C=120, V=40 -> 10 in each of the 4 bins
	// Bar 1: H=130, L=120, C=125, V=100 -> all 100 in bin 2 ([120..130])!
	// Bar 2: H=120, L=110, C=115, V=60 -> all 60 in bin 1 ([110..120])!
	// Total vol = 200, target = 140. Bins = [10, 70, 110, 10].
	// POC = bin 2 midpoint = 125.0 (vol=110 < 140).
	// Next neighbor: bin 1 (vol=70) vs bin 3 (vol=10) -> expand to bin 1 -> cumVol = 180 >= 140!
	// VAL = 110.0, VAH = 130.0!
	poc, vah, val := tav.RollingVolumeProfile(
		[]float64{140, 130, 120},
		[]float64{100, 120, 110},
		[]float64{120, 125, 115},
		[]float64{40, 100, 60},
		3, 4, 0, // 0 triggers default 0.70!
	)
	assertExactOrTol(t, "RVP POC hand", poc, []float64{nan, nan, 125.0}, 1e-12)
	assertExactOrTol(t, "RVP VAH hand", vah, []float64{nan, nan, 130.0}, 1e-12)
	assertExactOrTol(t, "RVP VAL hand", val, []float64{nan, nan, 110.0}, 1e-12)

	// 5. ChandelierExit uptrend + sharp breakdown flip:
	ceKlines := []Kline{
		{Time: 1 * 60_000, Open: 100, High: 102, Low: 99, Close: 101},
		{Time: 2 * 60_000, Open: 101, High: 105, Low: 100, Close: 104},
		{Time: 3 * 60_000, Open: 104, High: 108, Low: 103, Close: 107},
		{Time: 4 * 60_000, Open: 107, High: 111, Low: 106, Close: 110},
		{Time: 5 * 60_000, Open: 110, High: 115, Low: 109, Close: 114},
		{Time: 6 * 60_000, Open: 114, High: 114, Low: 88, Close: 89},
	}
	_, ch, cl, cc, _ := extractOHLCVShort(ceKlines)
	ls, ss, dir := tav.ChandelierExit(ch, cl, cc, 3, 2.0)
	if dir[4] != 1.0 || dir[5] != -1.0 || !(ls[4] > ls[3]) || ls[5] != ls[4] || !(ss[5] > ls[5]) {
		t.Fatalf("ChandelierExit unexpected ratchet/flip: ls=%v ss=%v dir=%v", ls, ss, dir)
	}

	// 6. SSLChannel state memory inside channel and flip:
	sh := []float64{110, 110, 110, 110, 110}
	sl := []float64{90, 90, 90, 90, 90}
	sc := []float64{100, 115, 100, 85, 100} // bar1 > 110 -> hlv=+1; bar2 inside -> stays +1; bar3 < 90 -> hlv=-1; bar4 inside -> stays -1!
	sslDn, sslUp := tav.SSLChannel(sh, sl, sc, 2)
	assertExactOrTol(t, "SSLChannel dn", sslDn, []float64{nan, 90, 90, 110, 110}, 1e-12)
	assertExactOrTol(t, "SSLChannel up", sslUp, []float64{nan, 110, 110, 90, 90}, 1e-12)
}

func extractOHLCVShort(ks []Kline) (o, h, l, c, v []float64) {
	_, o, h, l, c, v = extractTimesOHLCV(ks)
	return
}

func TestTA02CandlestickPatternsOracleAndParity(t *testing.T) {
	// Textbook candlestick fixtures covering all 8 new patterns (+100 / -100 / 0):
	ks := []Kline{
		// 0: Doji (O=100, H=110, L=90, C=100.5 -> body=0.5 <= 2.0)
		{Time: 1 * 3_600_000, Open: 100, High: 110, Low: 90, Close: 100.5},
		// 1: Bullish Marubozu (O=100, H=120, L=100, C=120)
		{Time: 2 * 3_600_000, Open: 100, High: 120, Low: 100, Close: 120},
		// 2: Bearish Harami inside bar 1 (O=115, H=116, L=104, C=105) + Bearish Marubozu on bar 3
		{Time: 3 * 3_600_000, Open: 115, High: 116, Low: 104, Close: 105},
		// 3: Bearish Marubozu (O=120, H=120, L=100, C=100)
		{Time: 4 * 3_600_000, Open: 120, High: 120, Low: 100, Close: 100},
		// 4: Bullish Harami inside bar 3 (O=104, H=113, L=103, C=112)
		{Time: 5 * 3_600_000, Open: 104, High: 113, Low: 103, Close: 112},
		// 5..7: Evening Star (bar5 bull 100->120, bar6 small star 121->122 above mid 110, bar7 bear 119->104 below 110)
		{Time: 6 * 3_600_000, Open: 100, High: 121, Low: 99, Close: 120},
		{Time: 7 * 3_600_000, Open: 121, High: 124, Low: 120, Close: 122},
		{Time: 8 * 3_600_000, Open: 119, High: 120, Low: 103, Close: 104},
		// 8..10: Three White Soldiers
		{Time: 9 * 3_600_000, Open: 100, High: 111, Low: 99, Close: 110},
		{Time: 10 * 3_600_000, Open: 105, High: 119, Low: 104, Close: 118},
		{Time: 11 * 3_600_000, Open: 112, High: 129, Low: 111, Close: 128},
		// 11..13: Three Black Crows
		{Time: 12 * 3_600_000, Open: 130, High: 131, Low: 119, Close: 120},
		{Time: 13 * 3_600_000, Open: 125, High: 126, Low: 111, Close: 112},
		{Time: 14 * 3_600_000, Open: 118, High: 119, Low: 101, Close: 102},
		// 14..15: Piercing Pattern (bar14 bear 120->100, bar15 bull 98->114 > mid 110 & < 120)
		{Time: 15 * 3_600_000, Open: 120, High: 121, Low: 99, Close: 100},
		{Time: 16 * 3_600_000, Open: 98, High: 115, Low: 97, Close: 114},
		// 16..17: Dark Cloud Cover (bar16 bull 100->120, bar17 bear 122->106 < mid 110 & > 100)
		{Time: 17 * 3_600_000, Open: 100, High: 121, Low: 99, Close: 120},
		{Time: 18 * 3_600_000, Open: 122, High: 123, Low: 105, Close: 106},
	}

	o, h, l, c, _ := extractOHLCVShort(ks)
	if tav.CDLDOJI(o, h, l, c)[0] != 100 {
		t.Fatal("expected CDLDOJI=100 at bar 0")
	}
	if tav.CDLMARUBOZU(o, h, l, c)[1] != 100 || tav.CDLMARUBOZU(o, h, l, c)[3] != -100 {
		t.Fatal("expected CDLMARUBOZU +100 at bar 1 and -100 at bar 3")
	}
	if tav.CDLHARAMI(o, h, l, c)[2] != -100 || tav.CDLHARAMI(o, h, l, c)[4] != 100 {
		t.Fatal("expected CDLHARAMI -100 at bar 2 and +100 at bar 4")
	}
	if tav.CDLEVENINGSTAR(o, h, l, c)[7] != -100 {
		t.Fatal("expected CDLEVENINGSTAR=-100 at bar 7")
	}
	if tav.CDL3WHITESOLDIERS(o, h, l, c)[10] != 100 {
		t.Fatal("expected CDL3WHITESOLDIERS=100 at bar 10")
	}
	if tav.CDL3BLACKCROWS(o, h, l, c)[13] != -100 {
		t.Fatal("expected CDL3BLACKCROWS=-100 at bar 13")
	}
	if tav.CDLPIERCING(o, h, l, c)[15] != 100 {
		t.Fatal("expected CDLPIERCING=100 at bar 15")
	}
	if tav.CDLDARKCLOUDCOVER(o, h, l, c)[17] != -100 {
		t.Fatal("expected CDLDARKCLOUDCOVER=-100 at bar 17")
	}

	// Verify exact parity across synthetic, DataKline, and NaNRich!
	for _, ds := range []struct {
		name string
		ks   []Kline
	}{
		{"Synthetic", ks},
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		do, dh, dl, dc, _ := extractOHLCVShort(ds.ks)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		var gDoji, gMaru, gHarami, gEve, g3WS, g3BC, gPierc, gDCC []float64
		RunFakeEnv(e, ds.ks, func(_ int, _ Kline) {
			gDoji = append(gDoji, CDLDOJI(e.Open, e.High, e.Low, e.Close).Get(0))
			gMaru = append(gMaru, CDLMARUBOZU(e.Open, e.High, e.Low, e.Close).Get(0))
			gHarami = append(gHarami, CDLHARAMI(e.Open, e.High, e.Low, e.Close).Get(0))
			gEve = append(gEve, CDLEVENINGSTAR(e.Open, e.High, e.Low, e.Close).Get(0))
			g3WS = append(g3WS, CDL3WHITESOLDIERS(e.Open, e.High, e.Low, e.Close).Get(0))
			g3BC = append(g3BC, CDL3BLACKCROWS(e.Open, e.High, e.Low, e.Close).Get(0))
			gPierc = append(gPierc, CDLPIERCING(e.Open, e.High, e.Low, e.Close).Get(0))
			gDCC = append(gDCC, CDLDARKCLOUDCOVER(e.Open, e.High, e.Low, e.Close).Get(0))
		})
		assertExactOrTol(t, "CDLDOJI/"+ds.name, gDoji, tav.CDLDOJI(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDLMARUBOZU/"+ds.name, gMaru, tav.CDLMARUBOZU(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDLHARAMI/"+ds.name, gHarami, tav.CDLHARAMI(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDLEVENINGSTAR/"+ds.name, gEve, tav.CDLEVENINGSTAR(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDL3WHITESOLDIERS/"+ds.name, g3WS, tav.CDL3WHITESOLDIERS(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDL3BLACKCROWS/"+ds.name, g3BC, tav.CDL3BLACKCROWS(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDLPIERCING/"+ds.name, gPierc, tav.CDLPIERCING(do, dh, dl, dc), 0)
		assertExactOrTol(t, "CDLDARKCLOUDCOVER/"+ds.name, gDCC, tav.CDLDARKCLOUDCOVER(do, dh, dl, dc), 0)
	}
}

func TestTA02FullParityCloneAndTrimOverflow(t *testing.T) {
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"MultiWeekNaN", makeMultiWeekIntradayKlines()},
	} {
		times, o, h, l, c, v := extractTimesOHLCV(tc.ks)
		hl2 := tav.HL2(h, l)

		wSVWAP := tav.SessionVWAP(times, h, l, c, v, 480)
		wSVBM, wSVBU, wSVBL := tav.SessionVWAPBands(times, h, l, c, v, 0, 2.0)
		wWVWAP := tav.WeeklyVWAP(times, h, l, c, v)
		wRise3 := tav.Rising(c, 3)
		wFall2 := tav.Falling(c, 2)
		wCum := tav.Cum(c)
		wBS := tav.BarsSince(wRise3)
		wVW1 := tav.ValueWhen(wRise3, c, 1)

		wDP, wDR1, wDR2, wDR3, wDS1, wDS2, wDS3 := tav.DailyPivotPoints(times, o, h, l, c, "classic", 0)
		wWP, _, _, _, _, _, _ := tav.DailyPivotPoints(times, o, h, l, c, "woodie", 480)

		wCEL, wCES, wCED := tav.ChandelierExit(h, l, c, 10, 3.0)
		wSQM, wSQZ := tav.SqueezeMomentum(h, l, c, 10, 2.0, 10, 1.5)
		wJaw, wTeeth, wLips := tav.Alligator(hl2, 13, 8, 5, 8, 5, 3)
		wFrU, wFrD := tav.Fractals(h, l, 2)
		wVIP, wVIM := tav.Vortex(h, l, c, 7)
		wPPO, wPPOS, wPPOH := tav.PPO(c, 6, 13, 5)
		wWT1, wWT2 := tav.WaveTrend(h, l, c, 6, 10, 4)
		wQRM, wQTL, wQDir := tav.QQE(c, 6, 3, 4.236)
		wSSLD, wSSLU := tav.SSLChannel(h, l, c, 8)
		wWAET, wWAEE := tav.WaddahAttar(c, 8, 16, 10, 2.0, 150.0)
		wMCGD := tav.McGinleyDynamic(c, 10)
		wBull, wBear := tav.ElderRay(h, l, c, 9)
		wPOC, wVAH, wVAL := tav.RollingVolumeProfile(h, l, c, v, 12, 10, 0.70)

		e, err := NewBarEnv("binance", "linear", "BTC/USDT:USDT", "4h")
		if err != nil {
			t.Fatal(err)
		}
		e.MaxCache = 24 // Exercise TrimOverflow / Cut heavily during streaming!

		var (
			gSVWAP, gSVBM, gSVBU, gSVBL, gWVWAP     []float64
			gRise3, gFall2, gCum, gBS, gVW1         []float64
			gDP, gDR1, gDR2, gDR3, gDS1, gDS2, gDS3 []float64
			gWP                                     []float64
			gCEL, gCES, gCED                        []float64
			gSQM, gSQZ                              []float64
			gJaw, gTeeth, gLips                     []float64
			gFrU, gFrD                              []float64
			gVIP, gVIM                              []float64
			gPPO, gPPOS, gPPOH                      []float64
			gWT1, gWT2                              []float64
			gQRM, gQTL, gQDir                       []float64
			gSSLD, gSSLU                            []float64
			gWAET, gWAEE                            []float64
			gMCGD, gBull, gBear                     []float64
			gPOC, gVAH, gVAL                        []float64
			cloned                                  *BarEnv
			split                                   = len(tc.ks) / 2
		)

		RunFakeEnv(e, tc.ks, func(i int, _ Kline) {
			gSVWAP = append(gSVWAP, SessionVWAP(e, 480).Get(0))
			vm, vu, vl := SessionVWAPBands(e, 0, 2.0)
			gSVBM = append(gSVBM, vm.Get(0))
			gSVBU = append(gSVBU, vu.Get(0))
			gSVBL = append(gSVBL, vl.Get(0))
			gWVWAP = append(gWVWAP, WeeklyVWAP(e).Get(0))

			r3 := Rising(e.Close, 3)
			gRise3 = append(gRise3, r3.Get(0))
			gFall2 = append(gFall2, Falling(e.Close, 2).Get(0))
			gCum = append(gCum, Cum(e.Close).Get(0))
			gBS = append(gBS, BarsSince(r3).Get(0))
			gVW1 = append(gVW1, ValueWhen(r3, e.Close, 1).Get(0))

			dp, dr1, dr2, dr3, ds1, ds2, ds3 := DailyPivotPoints(e, "classic", 0)
			gDP = append(gDP, dp.Get(0))
			gDR1 = append(gDR1, dr1.Get(0))
			gDR2 = append(gDR2, dr2.Get(0))
			gDR3 = append(gDR3, dr3.Get(0))
			gDS1 = append(gDS1, ds1.Get(0))
			gDS2 = append(gDS2, ds2.Get(0))
			gDS3 = append(gDS3, ds3.Get(0))
			wp, _, _, _, _, _, _ := DailyPivotPoints(e, "woodie", 480)
			gWP = append(gWP, wp.Get(0))

			cel, ces, ced := ChandelierExit(e.High, e.Low, e.Close, 10, 3.0)
			gCEL = append(gCEL, cel.Get(0))
			gCES = append(gCES, ces.Get(0))
			gCED = append(gCED, ced.Get(0))

			sqm, sqz := SqueezeMomentum(e.High, e.Low, e.Close, 10, 2.0, 10, 1.5)
			gSQM = append(gSQM, sqm.Get(0))
			gSQZ = append(gSQZ, sqz.Get(0))

			jaw, teeth, lips := Alligator(HL2(e.High, e.Low), 13, 8, 5, 8, 5, 3)
			gJaw = append(gJaw, jaw.Get(0))
			gTeeth = append(gTeeth, teeth.Get(0))
			gLips = append(gLips, lips.Get(0))

			fru, frd := Fractals(e.High, e.Low, 2)
			gFrU = append(gFrU, fru.Get(0))
			gFrD = append(gFrD, frd.Get(0))

			vip, vim := Vortex(e.High, e.Low, e.Close, 7)
			gVIP = append(gVIP, vip.Get(0))
			gVIM = append(gVIM, vim.Get(0))

			ppo, ppos, ppoh := PPO(e.Close, 6, 13, 5)
			gPPO = append(gPPO, ppo.Get(0))
			gPPOS = append(gPPOS, ppos.Get(0))
			gPPOH = append(gPPOH, ppoh.Get(0))

			wt1, wt2 := WaveTrend(e.High, e.Low, e.Close, 6, 10, 4)
			gWT1 = append(gWT1, wt1.Get(0))
			gWT2 = append(gWT2, wt2.Get(0))

			qrm, qtl, qdir := QQE(e.Close, 6, 3, 4.236)
			gQRM = append(gQRM, qrm.Get(0))
			gQTL = append(gQTL, qtl.Get(0))
			gQDir = append(gQDir, qdir.Get(0))

			ssld, sslu := SSLChannel(e.High, e.Low, e.Close, 8)
			gSSLD = append(gSSLD, ssld.Get(0))
			gSSLU = append(gSSLU, sslu.Get(0))

			waet, waee := WaddahAttar(e.Close, 8, 16, 10, 2.0, 150.0)
			gWAET = append(gWAET, waet.Get(0))
			gWAEE = append(gWAEE, waee.Get(0))

			gMCGD = append(gMCGD, McGinleyDynamic(e.Close, 10).Get(0))
			bull, bear := ElderRay(e.High, e.Low, e.Close, 9)
			gBull = append(gBull, bull.Get(0))
			gBear = append(gBear, bear.Get(0))

			poc, vah, val := RollingVolumeProfile(e.High, e.Low, e.Close, e.Volume, 12, 10, 0.70)
			gPOC = append(gPOC, poc.Get(0))
			gVAH = append(gVAH, vah.Get(0))
			gVAL = append(gVAL, val.Get(0))

			if !math.IsNaN(poc.Get(0)) && !(val.Get(0) <= poc.Get(0) && poc.Get(0) <= vah.Get(0)) {
				t.Fatalf("RVP invariant VAL<=POC<=VAH violated at %d: %v <= %v <= %v", i, val.Get(0), poc.Get(0), vah.Get(0))
			}

			if i == split {
				cloned = e.Clone()
			}
		})

		tol := 1e-8
		assertRelTol := func(name string, got, want []float64, bound float64) {
			t.Helper()
			if len(got) != len(want) {
				t.Fatalf("%s length mismatch: got %d, want %d", name, len(got), len(want))
			}
			for i := range got {
				if math.IsNaN(got[i]) && math.IsNaN(want[i]) {
					continue
				}
				if math.IsNaN(got[i]) != math.IsNaN(want[i]) {
					t.Fatalf("%s[%d] NaN mismatch: got %v, want %v", name, i, got[i], want[i])
				}
				diff := math.Abs(got[i] - want[i])
				limit := bound * math.Max(1.0, math.Abs(want[i]))
				if diff > limit {
					t.Fatalf("%s[%d] mismatch: got %.17g, want %.17g (diff %.3e > %.3e)", name, i, got[i], want[i], diff, limit)
				}
			}
		}
		assertRelTol("SessionVWAP/"+tc.name, gSVWAP, wSVWAP, tol)
		assertRelTol("SessionVWAPBands.mid/"+tc.name, gSVBM, wSVBM, tol)
		assertRelTol("SessionVWAPBands.up/"+tc.name, gSVBU, wSVBU, tol)
		assertRelTol("SessionVWAPBands.dn/"+tc.name, gSVBL, wSVBL, tol)
		assertRelTol("WeeklyVWAP/"+tc.name, gWVWAP, wWVWAP, tol)
		assertExactOrTol(t, "Rising(3)/"+tc.name, gRise3, wRise3, 0)
		assertExactOrTol(t, "Falling(2)/"+tc.name, gFall2, wFall2, 0)
		assertRelTol("Cum/"+tc.name, gCum, wCum, tol)
		assertExactOrTol(t, "BarsSince/"+tc.name, gBS, wBS, 0)
		assertRelTol("ValueWhen/"+tc.name, gVW1, wVW1, tol)
		assertRelTol("DailyPivot.P/"+tc.name, gDP, wDP, tol)
		assertRelTol("DailyPivot.R1/"+tc.name, gDR1, wDR1, tol)
		assertRelTol("DailyPivot.R2/"+tc.name, gDR2, wDR2, tol)
		assertRelTol("DailyPivot.R3/"+tc.name, gDR3, wDR3, tol)
		assertRelTol("DailyPivot.S1/"+tc.name, gDS1, wDS1, tol)
		assertRelTol("DailyPivot.S2/"+tc.name, gDS2, wDS2, tol)
		assertRelTol("DailyPivot.S3/"+tc.name, gDS3, wDS3, tol)
		assertRelTol("DailyPivot.Woodie/"+tc.name, gWP, wWP, tol)
		assertRelTol("ChandelierExit.long/"+tc.name, gCEL, wCEL, tol)
		assertRelTol("ChandelierExit.short/"+tc.name, gCES, wCES, tol)
		assertExactOrTol(t, "ChandelierExit.dir/"+tc.name, gCED, wCED, 0)
		assertRelTol("SqueezeMomentum.mom/"+tc.name, gSQM, wSQM, tol)
		assertExactOrTol(t, "SqueezeMomentum.sqz/"+tc.name, gSQZ, wSQZ, 0)
		assertRelTol("Alligator.jaw/"+tc.name, gJaw, wJaw, tol)
		assertRelTol("Alligator.teeth/"+tc.name, gTeeth, wTeeth, tol)
		assertRelTol("Alligator.lips/"+tc.name, gLips, wLips, tol)
		assertRelTol("Fractals.up/"+tc.name, gFrU, wFrU, tol)
		assertRelTol("Fractals.dn/"+tc.name, gFrD, wFrD, tol)
		assertRelTol("Vortex.VI+/"+tc.name, gVIP, wVIP, tol)
		assertRelTol("Vortex.VI-/"+tc.name, gVIM, wVIM, tol)
		assertRelTol("PPO.line/"+tc.name, gPPO, wPPO, tol)
		assertRelTol("PPO.sig/"+tc.name, gPPOS, wPPOS, tol)
		assertRelTol("PPO.hist/"+tc.name, gPPOH, wPPOH, tol)
		assertRelTol("WaveTrend.wt1/"+tc.name, gWT1, wWT1, tol)
		assertRelTol("WaveTrend.wt2/"+tc.name, gWT2, wWT2, tol)
		assertRelTol("QQE.rsiMa/"+tc.name, gQRM, wQRM, tol)
		assertRelTol("QQE.tl/"+tc.name, gQTL, wQTL, tol)
		assertExactOrTol(t, "QQE.dir/"+tc.name, gQDir, wQDir, 0)
		assertRelTol("SSLChannel.dn/"+tc.name, gSSLD, wSSLD, tol)
		assertRelTol("SSLChannel.up/"+tc.name, gSSLU, wSSLU, tol)
		assertRelTol("WaddahAttar.trend/"+tc.name, gWAET, wWAET, tol)
		assertRelTol("WaddahAttar.expl/"+tc.name, gWAEE, wWAEE, tol)
		assertRelTol("McGinleyDynamic/"+tc.name, gMCGD, wMCGD, tol)
		assertRelTol("ElderRay.bull/"+tc.name, gBull, wBull, tol)
		assertRelTol("ElderRay.bear/"+tc.name, gBear, wBear, tol)
		assertRelTol("RVP.poc/"+tc.name, gPOC, wPOC, tol)
		assertRelTol("RVP.vah/"+tc.name, gVAH, wVAH, tol)
		assertRelTol("RVP.val/"+tc.name, gVAL, wVAL, tol)

		// Mutate original env heavily, then replay tail on cloned env to prove DupMore deep-copy isolation.
		lastTS := tc.ks[len(tc.ks)-1].Time + 999_999_999
		_ = e.OnBar(lastTS, 50000, 90000, 10000, 80000, 999999, 0, 0, 0)
		_, _, _ = SessionVWAPBands(e, 0, 2.0)
		_, _, _, _, _, _, _ = DailyPivotPoints(e, "classic", 0)
		_, _, _ = ChandelierExit(e.High, e.Low, e.Close, 10, 3.0)
		_, _, _ = Alligator(HL2(e.High, e.Low), 13, 8, 5, 8, 5, 3)
		_, _ = Fractals(e.High, e.Low, 2)
		_, _ = Vortex(e.High, e.Low, e.Close, 7)
		_, _, _ = QQE(e.Close, 6, 3, 4.236)
		_, _ = SSLChannel(e.High, e.Low, e.Close, 8)
		_, _ = WaddahAttar(e.Close, 8, 16, 10, 2.0, 150.0)
		_ = McGinleyDynamic(e.Close, 10)
		_, _, _ = RollingVolumeProfile(e.High, e.Low, e.Close, e.Volume, 12, 10, 0.70)

		var cSVBU, cDP, cCEL, cJaw, cFrU, cVIP, cQTL, cSSLD, cWAET, cMCGD, cPOC []float64
		for i := split + 1; i < len(tc.ks); i++ {
			b := tc.ks[i]
			if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
				t.Fatal(err)
			}
			_, vu, _ := SessionVWAPBands(cloned, 0, 2.0)
			cSVBU = append(cSVBU, vu.Get(0))
			dp, _, _, _, _, _, _ := DailyPivotPoints(cloned, "classic", 0)
			cDP = append(cDP, dp.Get(0))
			cel, _, _ := ChandelierExit(cloned.High, cloned.Low, cloned.Close, 10, 3.0)
			cCEL = append(cCEL, cel.Get(0))
			jaw, _, _ := Alligator(HL2(cloned.High, cloned.Low), 13, 8, 5, 8, 5, 3)
			cJaw = append(cJaw, jaw.Get(0))
			fru, _ := Fractals(cloned.High, cloned.Low, 2)
			cFrU = append(cFrU, fru.Get(0))
			vip, _ := Vortex(cloned.High, cloned.Low, cloned.Close, 7)
			cVIP = append(cVIP, vip.Get(0))
			_, qtl, _ := QQE(cloned.Close, 6, 3, 4.236)
			cQTL = append(cQTL, qtl.Get(0))
			ssld, _ := SSLChannel(cloned.High, cloned.Low, cloned.Close, 8)
			cSSLD = append(cSSLD, ssld.Get(0))
			waet, _ := WaddahAttar(cloned.Close, 8, 16, 10, 2.0, 150.0)
			cWAET = append(cWAET, waet.Get(0))
			cMCGD = append(cMCGD, McGinleyDynamic(cloned.Close, 10).Get(0))
			poc, _, _ := RollingVolumeProfile(cloned.High, cloned.Low, cloned.Close, cloned.Volume, 12, 10, 0.70)
			cPOC = append(cPOC, poc.Get(0))
		}
		assertRelTol("Clone SessionVWAPBands.up/"+tc.name, cSVBU, wSVBU[split+1:], tol)
		assertRelTol("Clone DailyPivot.P/"+tc.name, cDP, wDP[split+1:], tol)
		assertRelTol("Clone ChandelierExit/"+tc.name, cCEL, wCEL[split+1:], tol)
		assertRelTol("Clone Alligator.jaw/"+tc.name, cJaw, wJaw[split+1:], tol)
		assertRelTol("Clone Fractals.up/"+tc.name, cFrU, wFrU[split+1:], tol)
		assertRelTol("Clone Vortex.VI+/"+tc.name, cVIP, wVIP[split+1:], tol)
		assertRelTol("Clone QQE.tl/"+tc.name, cQTL, wQTL[split+1:], tol)
		assertRelTol("Clone SSLChannel.dn/"+tc.name, cSSLD, wSSLD[split+1:], tol)
		assertRelTol("Clone WaddahAttar.trend/"+tc.name, cWAET, wWAET[split+1:], tol)
		assertRelTol("Clone McGinleyDynamic/"+tc.name, cMCGD, wMCGD[split+1:], tol)
		assertRelTol("Clone RVP.poc/"+tc.name, cPOC, wPOC[split+1:], tol)
	}
}

func TestTA02CacheKeysNoCollision(t *testing.T) {
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1h")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.OnBar(3_600_000, 100, 105, 95, 102, 500, 51000, 250, 50); err != nil {
		t.Fatal(err)
	}
	assertDistinct := func(name string, a, b *Series) {
		t.Helper()
		if a == b {
			t.Fatalf("%s reused cached Series across distinct parameters or inputs", name)
		}
	}

	altH := e.High.Add(5.0)
	altL := e.Low.Sub(5.0)
	altC := e.Close.Add(1.0)
	altV := e.Volume.Mul(2.0)

	assertDistinct("SessionVWAP anchor", SessionVWAP(e, 0), SessionVWAP(e, 480))
	v1, _, _ := SessionVWAPBands(e, 0, 2.01)
	v2, _, _ := SessionVWAPBands(e, 0, 2.09)
	v3, _, _ := SessionVWAPBands(e, 480, 2.01)
	assertDistinct("SessionVWAPBands mult", v1, v2)
	assertDistinct("SessionVWAPBands anchor", v1, v3)

	assertDistinct("ValueWhen occ", ValueWhen(e.Open, e.Close, 0), ValueWhen(e.Open, e.Close, 1))
	assertDistinct("ValueWhen cond", ValueWhen(e.Open, e.Close, 0), ValueWhen(altC, e.Close, 0))
	assertDistinct("Rising len", Rising(e.Close, 2), Rising(e.Close, 3))
	assertDistinct("Falling len", Falling(e.Close, 2), Falling(e.Close, 3))
	assertDistinct("Rising vs Falling", Rising(e.Close, 2), Falling(e.Close, 2))

	dp1, _, _, _, _, _, _ := DailyPivotPoints(e, "classic", 0)
	dp2, _, _, _, _, _, _ := DailyPivotPoints(e, "fibonacci", 0)
	dp3, _, _, _, _, _, _ := DailyPivotPoints(e, "camarilla", 0)
	dp4, _, _, _, _, _, _ := DailyPivotPoints(e, "woodie", 0)
	dp5, _, _, _, _, _, _ := DailyPivotPoints(e, "classic", 480)
	assertDistinct("DailyPivotPoints classic vs fib", dp1, dp2)
	assertDistinct("DailyPivotPoints fib vs camarilla", dp2, dp3)
	assertDistinct("DailyPivotPoints camarilla vs woodie", dp3, dp4)
	assertDistinct("DailyPivotPoints anchor", dp1, dp5)
	if dpDef, _, _, _, _, _, _ := DailyPivotPoints(e, "", 0); dpDef != dp1 {
		t.Fatal("DailyPivotPoints empty method should share canonical 'classic' cache key")
	}

	ce1, _, _ := ChandelierExit(e.High, e.Low, e.Close, 10, 3.01)
	ce2, _, _ := ChandelierExit(e.High, e.Low, e.Close, 10, 3.09)
	ce3, _, _ := ChandelierExit(altH, altL, e.Close, 10, 3.01)
	assertDistinct("ChandelierExit mult", ce1, ce2)
	assertDistinct("ChandelierExit HL", ce1, ce3)

	sq1, _ := SqueezeMomentum(e.High, e.Low, e.Close, 20, 2.0, 20, 1.51)
	sq2, _ := SqueezeMomentum(e.High, e.Low, e.Close, 20, 2.0, 20, 1.59)
	sq3, _ := SqueezeMomentum(e.High, e.Low, e.Close, 20, 2.1, 20, 1.51)
	assertDistinct("SqueezeMomentum kcMult", sq1, sq2)
	assertDistinct("SqueezeMomentum bbMult", sq1, sq3)

	al1, _, _ := Alligator(e.Close, 13, 8, 5, 8, 5, 3)
	al2, _, _ := Alligator(e.Close, 13, 8, 5, 8, 5, 4)
	assertDistinct("Alligator lipsOff", al1, al2)

	fr1, _ := Fractals(e.High, e.Low, 2)
	fr2, _ := Fractals(e.High, e.Low, 3)
	fr3, _ := Fractals(e.High, altL, 2)
	assertDistinct("Fractals n", fr1, fr2)
	assertDistinct("Fractals low", fr1, fr3)

	vx1, _ := Vortex(e.High, e.Low, e.Close, 14)
	vx2, _ := Vortex(e.High, e.Low, e.Close, 21)
	assertDistinct("Vortex period", vx1, vx2)

	p1, _, _ := PPO(e.Close, 12, 26, 9)
	p2, _, _ := PPO(e.Close, 12, 26, 10)
	assertDistinct("PPO signal", p1, p2)

	wt1a, _ := WaveTrend(e.High, e.Low, e.Close, 10, 21, 4)
	wt1b, _ := WaveTrend(e.High, e.Low, e.Close, 10, 21, 6)
	assertDistinct("WaveTrend maLen", wt1a, wt1b)

	q1, _, _ := QQE(e.Close, 14, 5, 4.236)
	q2, _, _ := QQE(e.Close, 14, 5, 4.238)
	assertDistinct("QQE wp", q1, q2)

	s1, _ := SSLChannel(e.High, e.Low, e.Close, 10)
	s2, _ := SSLChannel(e.High, e.Low, e.Close, 20)
	assertDistinct("SSLChannel period", s1, s2)

	wa1, _ := WaddahAttar(e.Close, 20, 40, 20, 2.0, 150.0)
	wa2, _ := WaddahAttar(e.Close, 20, 40, 20, 2.0, 180.0)
	assertDistinct("WaddahAttar mult", wa1, wa2)

	assertDistinct("McGinleyDynamic period", McGinleyDynamic(e.Close, 10), McGinleyDynamic(e.Close, 14))

	er1, _ := ElderRay(e.High, e.Low, e.Close, 13)
	er2, _ := ElderRay(altH, altL, e.Close, 13)
	assertDistinct("ElderRay HL", er1, er2)

	rvp1, _, _ := RollingVolumeProfile(e.High, e.Low, e.Close, e.Volume, 20, 24, 0.70)
	rvp2, _, _ := RollingVolumeProfile(e.High, e.Low, e.Close, e.Volume, 20, 24, 0.68)
	rvp3, _, _ := RollingVolumeProfile(e.High, e.Low, e.Close, altV, 20, 24, 0.70)
	if rvpDef, _, _ := RollingVolumeProfile(e.High, e.Low, e.Close, e.Volume, 20, 24, 0); rvpDef != rvp1 {
		t.Fatal("RollingVolumeProfile vaPct=0 should normalize to 0.70 before cache key")
	}
	assertDistinct("RollingVolumeProfile vaPct", rvp1, rvp2)
	assertDistinct("RollingVolumeProfile vol", rvp1, rvp3)

	assertDistinct("CDLDOJI vs CDLMARUBOZU", CDLDOJI(e.Open, e.High, e.Low, e.Close), CDLMARUBOZU(e.Open, e.High, e.Low, e.Close))
	assertDistinct("CDLHARAMI open", CDLHARAMI(e.Open, e.High, e.Low, e.Close), CDLHARAMI(altC, e.High, e.Low, e.Close))
}
