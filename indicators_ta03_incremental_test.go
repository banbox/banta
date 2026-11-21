package banta

import (
	"fmt"
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

func buildTA03LongStream(n int, withNaNs bool) []Kline {
	ks := make([]Kline, n)
	for i := 0; i < n; i++ {
		fi := float64(i)
		// Multi-frequency wave + regime shifts to exercise trend flips and clamping.
		regime := 0.0
		switch {
		case i >= 400 && i < 800:
			regime = float64(i-400) * 0.45
		case i >= 800 && i < 1200:
			regime = 180.0 - float64(i-800)*0.55
		case i >= 2000 && i < 2450:
			regime = float64(i-2000) * 0.60
		case i >= 2450 && i < 2900:
			regime = 270.0 - float64(i-2450)*0.70
		}
		base := 300.0 + regime + 22.0*math.Sin(fi*0.13) + 9.5*math.Cos(fi*0.037)
		spread := 3.2 + 1.8*math.Abs(math.Sin(fi*0.21))
		o := base - 0.4*math.Sin(fi*0.5)
		h := base + spread
		l := base - spread*0.95
		c := base + 0.65*spread*math.Sin(fi*0.29)
		v := 120.0 + 65.0*math.Sin(fi*0.19) + float64((i*13)%37)

		// Flat price windows (zero High-Low range & zero gain+loss).
		if (i >= 500 && i <= 506) || (i >= 2600 && i <= 2606) {
			o, h, l, c = 350.0, 350.0, 350.0, 350.0
		}
		// Zero volume windows (zero VWMA weight & zero variance in volume).
		if (i >= 720 && i <= 726) || (i >= 2720 && i <= 2726) {
			v = 0.0
		}

		if withNaNs {
			switch i {
			case 0, 1, 2:
				// Leading NaNs.
				o, h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()
			case 85, 640, 1499, 2248, 2249, 2250, 2999, 3000, 3310:
				// Isolated full-bar NaNs, including right on Cut(1500) boundaries (2250 & 3000).
				o, h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()
			case 310, 2410:
				// Partial NaN: Volume only (tests Correlation & VPCI independent alignment).
				v = math.NaN()
			case 920:
				// Partial NaN: Close only.
				c = math.NaN()
			case 1210:
				// Partial NaN: High only.
				h = math.NaN()
			case 1710:
				// Partial NaN: Low only.
				l = math.NaN()
			case 1100:
				// Zero close (tests KST prev==0 and KeltnerWBand).
				c = 0.0
				l = 0.0
			}
		}

		ks[i] = Kline{
			Time:      int64(i+1) * 60_000,
			Open:      o,
			High:      h,
			Low:       l,
			Close:     c,
			Volume:    v,
			Quote:     v * 300.0,
			BuyVolume: v * 0.52,
			TradeNum:  100,
		}
	}
	return ks
}

type ta03Outputs struct {
	donU, donM, donD []float64
	pband            []float64
	kcU, kcM, kcL    []float64
	wband            []float64
	pmax, pmaxDir    []float64
	mama, fama       []float64
	ssf              []float64
	vidya            []float64
	fisher           []float64
	williams         []float64
	corr             []float64
	kst              []float64
	dx               []float64
	vpci             []float64
}

func collectTA03Stream(t *testing.T, ks []Kline, maxCache int) (*BarEnv, ta03Outputs) {
	t.Helper()
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	e.MaxCache = maxCache

	n := len(ks)
	out := ta03Outputs{
		donU:     make([]float64, 0, n),
		donM:     make([]float64, 0, n),
		donD:     make([]float64, 0, n),
		pband:    make([]float64, 0, n),
		kcU:      make([]float64, 0, n),
		kcM:      make([]float64, 0, n),
		kcL:      make([]float64, 0, n),
		wband:    make([]float64, 0, n),
		pmax:     make([]float64, 0, n),
		pmaxDir:  make([]float64, 0, n),
		mama:     make([]float64, 0, n),
		fama:     make([]float64, 0, n),
		ssf:      make([]float64, 0, n),
		vidya:    make([]float64, 0, n),
		fisher:   make([]float64, 0, n),
		williams: make([]float64, 0, n),
		corr:     make([]float64, 0, n),
		kst:      make([]float64, 0, n),
		dx:       make([]float64, 0, n),
		vpci:     make([]float64, 0, n),
	}

	RunFakeEnv(e, ks, func(_ int, _ Kline) {
		du, dm, dd := Donchian(e.High, e.Low, 20)
		out.donU = append(out.donU, du.Get(0))
		out.donM = append(out.donM, dm.Get(0))
		out.donD = append(out.donD, dd.Get(0))

		out.pband = append(out.pband, DonchianPBand(e.High, e.Low, e.Close, 20).Get(0))

		ku, km, kl := KeltnerChannel(e.High, e.Low, e.Close, 20, 2.0)
		out.kcU = append(out.kcU, ku.Get(0))
		out.kcM = append(out.kcM, km.Get(0))
		out.kcL = append(out.kcL, kl.Get(0))

		out.wband = append(out.wband, KeltnerWBand(e.High, e.Low, e.Close, 20, 2.0).Get(0))

		pm, pd := PMAX(e.High, e.Low, e.Close, 14, 2.5)
		out.pmax = append(out.pmax, pm.Get(0))
		out.pmaxDir = append(out.pmaxDir, pd.Get(0))

		mm, fm := MAMA(e.Close, 10, 30)
		out.mama = append(out.mama, mm.Get(0))
		out.fama = append(out.fama, fm.Get(0))

		out.ssf = append(out.ssf, SSF(e.Close, 18).Get(0))
		out.vidya = append(out.vidya, VIDYA(e.Close, 14).Get(0))
		out.fisher = append(out.fisher, Fisher(e.High, e.Low, 14).Get(0))
		out.williams = append(out.williams, WilliamsPercent(e.High, e.Low, e.Close, 14).Get(0))
		out.corr = append(out.corr, Correlation(e.Close, e.Volume, 20).Get(0))
		out.kst = append(out.kst, KST(e.Close, 10, 15, 20, 30, 10, 10, 10, 15).Get(0))
		out.dx = append(out.dx, DX(e.High, e.Low, e.Close, 14).Get(0))
		out.vpci = append(out.vpci, VPCI(e.Close, e.Volume, 20).Get(0))
	})

	return e, out
}

func computeTA03Vector(ks []Kline) ta03Outputs {
	_, h, l, c, v, _ := extractOHLCV(ks)
	du, dm, dd := tav.Donchian(h, l, 20)
	ku, km, kl := tav.KeltnerChannel(h, l, c, 20, 2.0)
	pm, pd := tav.PMAX(h, l, c, 14, 2.5)
	mm, fm := tav.MAMA(c, 10, 30)
	return ta03Outputs{
		donU:     du,
		donM:     dm,
		donD:     dd,
		pband:    tav.DonchianPBand(h, l, c, 20),
		kcU:      ku,
		kcM:      km,
		kcL:      kl,
		wband:    tav.KeltnerWBand(h, l, c, 20, 2.0),
		pmax:     pm,
		pmaxDir:  pd,
		mama:     mm,
		fama:     fm,
		ssf:      tav.SSF(c, 18),
		vidya:    tav.VIDYA(c, 14),
		fisher:   tav.Fisher(h, l, 14),
		williams: tav.WilliamsPercent(h, l, c, 14),
		corr:     tav.Correlation(c, v, 20),
		kst:      tav.KST(c, 10, 15, 20, 30, 10, 10, 10, 15),
		dx:       tav.DX(h, l, c, 14),
		vpci:     tav.VPCI(c, v, 20),
	}
}

func assertTA03Parity(t *testing.T, prefix string, got, want ta03Outputs, tol float64, minFinite int) {
	t.Helper()
	pairs := []struct {
		name string
		g, w []float64
	}{
		{"Donchian.upper", got.donU, want.donU},
		{"Donchian.middle", got.donM, want.donM},
		{"Donchian.lower", got.donD, want.donD},
		{"DonchianPBand", got.pband, want.pband},
		{"KeltnerChannel.upper", got.kcU, want.kcU},
		{"KeltnerChannel.middle", got.kcM, want.kcM},
		{"KeltnerChannel.lower", got.kcL, want.kcL},
		{"KeltnerWBand", got.wband, want.wband},
		{"PMAX.line", got.pmax, want.pmax},
		{"PMAX.dir", got.pmaxDir, want.pmaxDir},
		{"MAMA.mama", got.mama, want.mama},
		{"MAMA.fama", got.fama, want.fama},
		{"SSF", got.ssf, want.ssf},
		{"VIDYA", got.vidya, want.vidya},
		{"Fisher", got.fisher, want.fisher},
		{"WilliamsPercent", got.williams, want.williams},
		{"Correlation", got.corr, want.corr},
		{"KST", got.kst, want.kst},
		{"DX", got.dx, want.dx},
		{"VPCI", got.vpci, want.vpci},
	}
	for _, p := range pairs {
		assertExactOrTol(t, prefix+"/"+p.name, p.g, p.w, tol)
		finite := 0
		for _, v := range p.g {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				finite++
			}
		}
		if finite < minFinite {
			t.Fatalf("%s/%s produced too few finite values: got %d, want >= %d", prefix, p.name, finite, minFinite)
		}
	}
}

func TestTA03LongStreamCutParityWithNaNs(t *testing.T) {
	const totalBars = 3500
	ks := buildTA03LongStream(totalBars, true)
	want := computeTA03Vector(ks)

	env, got := collectTA03Stream(t, ks, 1500)
	if env.Close.Len() >= totalBars {
		t.Fatalf("expected Series.Cut to trim Close.Data below %d, got len=%d", totalBars, env.Close.Len())
	}
	assertTA03Parity(t, "NaNStream3500/MaxCache1500", got, want, 1e-10, 3000)
}

func TestTA03RecursiveNoCutDriftExtremeCache(t *testing.T) {
	const totalBars = 3500
	ks := buildTA03LongStream(totalBars, false)
	want := computeTA03Vector(ks)

	for _, cache := range []int{1500, 64} {
		t.Run(fmt.Sprintf("MaxCache%d", cache), func(t *testing.T) {
			env, got := collectTA03Stream(t, ks, cache)
			if env.Close.Len() > int(float64(cache)*1.5) {
				t.Fatalf("expected Close.Len <= %d, got %d", int(float64(cache)*1.5), env.Close.Len())
			}
			assertTA03Parity(t, fmt.Sprintf("Clean3500/MaxCache%d", cache), got, want, 1e-10, 3300)
		})
	}

	// Verify that naive truncated-slice recomputation at Cut boundaries actually diverges
	// on recursive filters, proving true stateful continuity across Cut.
	_, _, _, c, _, _ := extractOHLCV(ks)
	fullSSF := tav.SSF(c[:2251], 40)
	truncSSF := tav.SSF(c[2251-64:2251], 40)
	if math.Abs(fullSSF[2250]-truncSSF[len(truncSSF)-1]) < 1e-6 {
		t.Fatal("expected truncated SSF(40) to differ from full-history SSF(40)")
	}
	env, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	env.MaxCache = 64
	var streamLast float64
	RunFakeEnv(env, ks[:2251], func(_ int, _ Kline) {
		streamLast = SSF(env.Close, 40).Get(0)
	})
	if math.Abs(streamLast-fullSSF[2250]) > 1e-12 {
		t.Fatalf("incremental SSF(40) drifted after Cut(64): got %.17g, want %.17g", streamLast, fullSSF[2250])
	}
}

func TestTA03CloneIsolationAndChainedNaNs(t *testing.T) {
	ks := buildTA03LongStream(2800, true)
	want := computeTA03Vector(ks)

	const split = 1200
	env, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	env.MaxCache = 1500

	stepAll := func(e *BarEnv) [20]float64 {
		du, dm, dd := Donchian(e.High, e.Low, 20)
		pb := DonchianPBand(e.High, e.Low, e.Close, 20)
		ku, km, kl := KeltnerChannel(e.High, e.Low, e.Close, 20, 2.0)
		wb := KeltnerWBand(e.High, e.Low, e.Close, 20, 2.0)
		pm, pd := PMAX(e.High, e.Low, e.Close, 14, 2.5)
		mm, fm := MAMA(e.Close, 10, 30)
		sf := SSF(e.Close, 18)
		vy := VIDYA(e.Close, 14)
		fi := Fisher(e.High, e.Low, 14)
		wp := WilliamsPercent(e.High, e.Low, e.Close, 14)
		cr := Correlation(e.Close, e.Volume, 20)
		ksInd := KST(e.Close, 10, 15, 20, 30, 10, 10, 10, 15)
		dxInd := DX(e.High, e.Low, e.Close, 14)
		vp := VPCI(e.Close, e.Volume, 20)
		return [20]float64{
			du.Get(0), dm.Get(0), dd.Get(0), pb.Get(0),
			ku.Get(0), km.Get(0), kl.Get(0), wb.Get(0),
			pm.Get(0), pd.Get(0), mm.Get(0), fm.Get(0),
			sf.Get(0), vy.Get(0), fi.Get(0), wp.Get(0),
			cr.Get(0), ksInd.Get(0), dxInd.Get(0), vp.Get(0),
		}
	}

	for i := 0; i <= split; i++ {
		b := ks[i]
		if err := env.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		_ = stepAll(env)
	}

	cloned := env.Clone()

	// Heavily mutate original env with extreme outlier bars to detect any shared slice in DupMore.
	for i := split + 1; i < split+600; i++ {
		shock := 90_000.0 + float64((i*97)%1000)*50.0
		if err := env.OnBar(int64(i+1)*60_000, shock, shock+500, shock-500, shock+120, float64(i*100), 0, 0, 1); err != nil {
			t.Fatal(err)
		}
		_ = stepAll(env)
	}

	// Advance cloned env along the true trajectory (including across Cut at bar 2250).
	rem := len(ks) - (split + 1)
	gotClone := ta03Outputs{
		donU: make([]float64, 0, rem), donM: make([]float64, 0, rem), donD: make([]float64, 0, rem),
		pband: make([]float64, 0, rem),
		kcU: make([]float64, 0, rem), kcM: make([]float64, 0, rem), kcL: make([]float64, 0, rem),
		wband: make([]float64, 0, rem),
		pmax: make([]float64, 0, rem), pmaxDir: make([]float64, 0, rem),
		mama: make([]float64, 0, rem), fama: make([]float64, 0, rem),
		ssf: make([]float64, 0, rem), vidya: make([]float64, 0, rem),
		fisher: make([]float64, 0, rem), williams: make([]float64, 0, rem),
		corr: make([]float64, 0, rem), kst: make([]float64, 0, rem),
		dx: make([]float64, 0, rem), vpci: make([]float64, 0, rem),
	}
	for i := split + 1; i < len(ks); i++ {
		b := ks[i]
		if err := cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum); err != nil {
			t.Fatal(err)
		}
		v := stepAll(cloned)
		gotClone.donU = append(gotClone.donU, v[0])
		gotClone.donM = append(gotClone.donM, v[1])
		gotClone.donD = append(gotClone.donD, v[2])
		gotClone.pband = append(gotClone.pband, v[3])
		gotClone.kcU = append(gotClone.kcU, v[4])
		gotClone.kcM = append(gotClone.kcM, v[5])
		gotClone.kcL = append(gotClone.kcL, v[6])
		gotClone.wband = append(gotClone.wband, v[7])
		gotClone.pmax = append(gotClone.pmax, v[8])
		gotClone.pmaxDir = append(gotClone.pmaxDir, v[9])
		gotClone.mama = append(gotClone.mama, v[10])
		gotClone.fama = append(gotClone.fama, v[11])
		gotClone.ssf = append(gotClone.ssf, v[12])
		gotClone.vidya = append(gotClone.vidya, v[13])
		gotClone.fisher = append(gotClone.fisher, v[14])
		gotClone.williams = append(gotClone.williams, v[15])
		gotClone.corr = append(gotClone.corr, v[16])
		gotClone.kst = append(gotClone.kst, v[17])
		gotClone.dx = append(gotClone.dx, v[18])
		gotClone.vpci = append(gotClone.vpci, v[19])
	}

	wantTail := ta03Outputs{
		donU:     want.donU[split+1:],
		donM:     want.donM[split+1:],
		donD:     want.donD[split+1:],
		pband:    want.pband[split+1:],
		kcU:      want.kcU[split+1:],
		kcM:      want.kcM[split+1:],
		kcL:      want.kcL[split+1:],
		wband:    want.wband[split+1:],
		pmax:     want.pmax[split+1:],
		pmaxDir:  want.pmaxDir[split+1:],
		mama:     want.mama[split+1:],
		fama:     want.fama[split+1:],
		ssf:      want.ssf[split+1:],
		vidya:    want.vidya[split+1:],
		fisher:   want.fisher[split+1:],
		williams: want.williams[split+1:],
		corr:     want.corr[split+1:],
		kst:      want.kst[split+1:],
		dx:       want.dx[split+1:],
		vpci:     want.vpci[split+1:],
	}
	assertTA03Parity(t, "CloneIsolation", gotClone, wantTail, 1e-10, 1400)

	// Verify SSF and VIDYA chained onto warmup-NaN series (RSI/EMA) match tav and produce finite values.
	_, _, _, cSlice, _, _ := extractOHLCV(DataKline)
	wantSSFRSI := tav.SSF(tav.RSI(cSlice, 14), 8)
	wantVIDYAEMA := tav.VIDYA(tav.EMA(cSlice, 10), 8)
	eChain, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	var gotSSFRSI, gotVIDYAEMA []float64
	RunFakeEnv(eChain, DataKline, func(_ int, _ Kline) {
		gotSSFRSI = append(gotSSFRSI, SSF(RSI(eChain.Close, 14), 8).Get(0))
		gotVIDYAEMA = append(gotVIDYAEMA, VIDYA(EMA(eChain.Close, 10), 8).Get(0))
	})
	assertExactOrTol(t, "SSF(RSI)", gotSSFRSI, wantSSFRSI, 1e-10)
	assertExactOrTol(t, "VIDYA(EMA)", gotVIDYAEMA, wantVIDYAEMA, 1e-10)
	if math.IsNaN(gotSSFRSI[len(gotSSFRSI)-1]) || math.IsNaN(gotVIDYAEMA[len(gotVIDYAEMA)-1]) {
		t.Fatal("chained SSF(RSI) or VIDYA(EMA) unexpectedly stayed NaN")
	}

	// Verify invalid period <= 0 returns NaN cleanly without panic.
	for _, badP := range []int{0, -3} {
		if !math.IsNaN(DonchianPBand(eChain.High, eChain.Low, eChain.Close, badP).Get(0)) ||
			!math.IsNaN(KeltnerWBand(eChain.High, eChain.Low, eChain.Close, badP, 2.0).Get(0)) ||
			!math.IsNaN(SSF(eChain.Close, badP).Get(0)) ||
			!math.IsNaN(VIDYA(eChain.Close, badP).Get(0)) ||
			!math.IsNaN(Fisher(eChain.High, eChain.Low, badP).Get(0)) ||
			!math.IsNaN(WilliamsPercent(eChain.High, eChain.Low, eChain.Close, badP).Get(0)) ||
			!math.IsNaN(Correlation(eChain.Close, eChain.Volume, badP).Get(0)) ||
			!math.IsNaN(KST(eChain.Close, 10, 15, 20, 30, badP, 10, 10, 15).Get(0)) ||
			!math.IsNaN(DX(eChain.High, eChain.Low, eChain.Close, badP).Get(0)) ||
			!math.IsNaN(VPCI(eChain.Close, eChain.Volume, badP).Get(0)) {
			t.Fatalf("expected NaN for invalid period=%d", badP)
		}
		pm, pd := PMAX(eChain.High, eChain.Low, eChain.Close, badP, 2.0)
		if !math.IsNaN(pm.Get(0)) || !math.IsNaN(pd.Get(0)) {
			t.Fatalf("expected NaN for PMAX invalid period=%d", badP)
		}
		mm, fm := MAMA(eChain.Close, math.NaN(), 20)
		if !math.IsNaN(mm.Get(0)) || !math.IsNaN(fm.Get(0)) {
			t.Fatal("expected NaN for MAMA NaN limit")
		}
	}
}

var ta03BenchSink float64

func BenchmarkTA03IncrementalSteadyState(b *testing.B) {
	cases := []struct {
		name string
		run  func(*BarEnv) float64
	}{
		{"PMAX", func(e *BarEnv) float64 { p, _ := PMAX(e.High, e.Low, e.Close, 14, 2.5); return p.Get(0) }},
		{"KeltnerChannel", func(e *BarEnv) float64 { u, _, _ := KeltnerChannel(e.High, e.Low, e.Close, 20, 2.0); return u.Get(0) }},
		{"KeltnerWBand", func(e *BarEnv) float64 { return KeltnerWBand(e.High, e.Low, e.Close, 20, 2.0).Get(0) }},
		{"DonchianPBand", func(e *BarEnv) float64 { return DonchianPBand(e.High, e.Low, e.Close, 20).Get(0) }},
		{"VIDYA", func(e *BarEnv) float64 { return VIDYA(e.Close, 14).Get(0) }},
		{"SSF", func(e *BarEnv) float64 { return SSF(e.Close, 18).Get(0) }},
		{"MAMA", func(e *BarEnv) float64 { m, _ := MAMA(e.Close, 10, 30); return m.Get(0) }},
		{"Correlation", func(e *BarEnv) float64 { return Correlation(e.Close, e.Volume, 20).Get(0) }},
		{"Fisher", func(e *BarEnv) float64 { return Fisher(e.High, e.Low, 14).Get(0) }},
		{"WilliamsPercent", func(e *BarEnv) float64 { return WilliamsPercent(e.High, e.Low, e.Close, 14).Get(0) }},
		{"KST", func(e *BarEnv) float64 { return KST(e.Close, 10, 15, 20, 30, 10, 10, 10, 15).Get(0) }},
		{"DX", func(e *BarEnv) float64 { return DX(e.High, e.Low, e.Close, 14).Get(0) }},
		{"VPCI", func(e *BarEnv) float64 { return VPCI(e.Close, e.Volume, 20).Get(0) }},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			e, err := NewBarEnv("bench", "spot", "BTC/USDT", "1m")
			if err != nil {
				b.Fatal(err)
			}
			e.MaxCache = 1500
			const warm = 2000
			for i := 0; i < warm; i++ {
				p := 100.0 + float64(i%97)*0.5
				_ = e.OnBar(int64(i+1)*60_000, p-1, p+2, p-2, p, 10+float64(i%11), 1000, 5, 1)
				ta03BenchSink = tc.run(e)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				idx := warm + i
				p := 100.0 + float64(idx%97)*0.5
				_ = e.OnBar(int64(idx+1)*60_000, p-1, p+2, p-2, p, 10+float64(idx%11), 1000, 5, 1)
				ta03BenchSink = tc.run(e)
			}
		})
	}
}
