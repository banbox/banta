package banta

import (
	"math"
	"testing"
)

func TestStatefulIndicatorCacheKeysIncludeAllParameters(t *testing.T) {
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1d")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.OnBar(1, 99, 101, 98, 100, 10, 1000, 5, 1); err != nil {
		t.Fatal(err)
	}

	assertDistinct := func(name string, first, second *Series) {
		t.Helper()
		if first == second {
			t.Fatalf("%s reused a cached series for different parameters", name)
		}
	}

	macd1, _ := MACD(e.Close, 12, 26, 9)
	macd2, _ := MACD(e.Close, 12, 25, 19)
	assertDistinct("MACD", macd1, macd2)

	stc1 := STC(e.Close, 12, 26, 50, 0.1)
	stc2 := STC(e.Close, 12, 26, 50, 0.2)
	assertDistinct("STC", stc1, stc2)

	alma1 := ALMA(e.Close, 5, 1.00, 0.02)
	alma2 := ALMA(e.Close, 5, 0.99, 0.03)
	assertDistinct("ALMA", alma1, alma2)

	rma1 := RMABy(e.Close, 3, 0, 1.1)
	rma2 := RMABy(e.Close, 3, 0, 1.9)
	assertDistinct("RMABy", rma1, rma2)

	bb1, _, _ := BBANDS(e.Close, 5, 2.0, 0.11)
	bb2, _, _ := BBANDS(e.Close, 5, 2.0, 0.19)
	assertDistinct("BBANDS", bb1, bb2)

	atr := ATR(e.High, e.Low, e.Close, 3)
	ut1 := UTBot(e.Close, atr, 0.11)
	ut2 := UTBot(e.Close, atr, 0.19)
	assertDistinct("UTBot", ut1, ut2)

	sar1 := SAR(e.High, e.Low, 0.0101, 0.2)
	sar2 := SAR(e.High, e.Low, 0.0109, 0.2)
	assertDistinct("SAR", sar1, sar2)

	mama1, _ := MAMA(e.Close, 1.001, 2.01)
	mama2, _ := MAMA(e.Close, 1.002, 1.91)
	assertDistinct("MAMA", mama1, mama2)

	emama1, efama1 := EhlersMAMA(e.Close, 0.51, 0.051)
	emama2, efama2 := EhlersMAMA(e.Close, 0.52, 0.052)
	assertDistinct("EhlersMAMA", emama1, emama2)
	assertDistinct("EhlersFAMA", efama1, efama2)

	super1 := Supertrend(e.High, e.Low, e.Close, 5, 1.0011)
	super2 := Supertrend(e.High, e.Low, e.Close, 5, 1.0019)
	assertDistinct("Supertrend", super1, super2)

	sline1, sdir1 := SupertrendDir(e.High, e.Low, e.Close, 5, 2.0011)
	sline2, sdir2 := SupertrendDir(e.High, e.Low, e.Close, 5, 2.0019)
	assertDistinct("SupertrendDir line", sline1, sline2)
	assertDistinct("SupertrendDir dir", sdir1, sdir2)

	keltner1 := KeltnerWBand(e.High, e.Low, e.Close, 5, 1.111)
	keltner2 := KeltnerWBand(e.High, e.Low, e.Close, 5, 1.119)
	assertDistinct("KeltnerWBand", keltner1, keltner2)

	stiff1 := Stiffness(e.Close, 5, 3, 2)
	stiff2 := Stiffness(e.Close, 5, 3, 4)
	assertDistinct("Stiffness", stiff1, stiff2)
}

func TestSeriesArithmeticAndCrossCacheKeysNoCollision(t *testing.T) {
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	prices := []float64{100.0, 100.115, 100.125, 100.105}
	for i, p := range prices {
		if err := e.OnBar(int64(i+1)*60000, 0, p+2, p-2, p, 10, 1000, 5, 1); err != nil {
			t.Fatal(err)
		}
		// Float64 constants within 0.1 must not collide in Add/Sub/Mul/Div/Min/Max.
		if got1, got2 := e.Close.Add(0.11).Get(0), e.Close.Add(0.14).Get(0); math.Abs((got2-got1)-0.03) > 1e-12 {
			t.Fatalf("bar %d Add float64 collision: got %v vs %v", i, got1, got2)
		}
		if got1, got2 := e.Close.Sub(0.11).Get(0), e.Close.Sub(0.14).Get(0); math.Abs((got1-got2)-0.03) > 1e-12 {
			t.Fatalf("bar %d Sub float64 collision: got %v vs %v", i, got1, got2)
		}
		if got1, got2 := e.Close.Mul(1.01).Get(0), e.Close.Mul(1.04).Get(0); math.Abs(got2-got1-0.03*p) > 1e-10 {
			t.Fatalf("bar %d Mul float64 collision: got %v vs %v", i, got1, got2)
		}
		if got1, got2 := e.Close.Div(1.01).Get(0), e.Close.Div(1.04).Get(0); got1 == got2 {
			t.Fatalf("bar %d Div float64 collision: both %v", i, got1)
		}
		if got1, got2 := e.Close.Min(100.112).Get(0), e.Close.Min(100.118).Get(0); p > 100.12 && got1 == got2 {
			t.Fatalf("bar %d Min float64 collision: both %v", i, got1)
		}
		if got1, got2 := e.Close.Max(100.112).Get(0), e.Close.Max(100.118).Get(0); p < 100.11 && got1 == got2 {
			t.Fatalf("bar %d Max float64 collision: both %v", i, got1)
		}
		// Float32 constants within 0.1 must not collide either.
		if e.Close.Add(float32(0.11)) == e.Close.Add(float32(0.14)) {
			t.Fatal("Add float32 collision")
		}

		// Series vs scalar with matching numeric ID, and non-commutative Sub/Div.
		sA := e.Close.Add(10.0)
		sB := e.Close.Add(25.0)
		if math.Abs(sA.Sub(sB).Get(0)-(-15.0)) > 1e-12 || math.Abs(sB.Sub(sA).Get(0)-15.0) > 1e-12 {
			t.Fatalf("Sub(Series) non-commutative or parent-ID collision: %v vs %v", sA.Sub(sB).Get(0), sB.Sub(sA).Get(0))
		}
		if math.Abs(sA.Sub(e.Low).Get(0)-(p+10-(p-2))) > 1e-12 || math.Abs(sB.Sub(e.Low).Get(0)-(p+25-(p-2))) > 1e-12 {
			t.Fatalf("Sub(Series) shared smaller-ID operand collision")
		}
		if e.Close.Add(e.Low) == e.Close.Add(e.Low.ID) {
			t.Fatal("Add(Series) collided with Add(int) of same Series.ID")
		}

		// Cross with close float constants (100.111 vs 100.119) and Series ID 0 vs int 0.
		c1 := e.Close.Cross(100.111)
		c2 := e.Close.Cross(100.119)
		_ = e.Close.Cross(float32(100.111))
		_ = e.Close.Cross(float32(100.119))
		cOpen := e.Close.Cross(e.Open) // e.Open.ID == 0, Open == 0
		cZero := e.Close.Cross(0)
		if cOpen != cZero {
			t.Fatalf("bar %d Cross(e.Open) vs Cross(0) unexpected mismatch: %d vs %d", i, cOpen, cZero)
		}
		if i == 1 {
			// p went from 100.0 -> 100.115: crosses UP 100.111 (+1), still BELOW 100.119 (0)!
			if c1 != 1 || c2 != 0 {
				t.Fatalf("Cross float64 collision at bar 1: Cross(100.111)=%d Cross(100.119)=%d", c1, c2)
			}
		}
	}
	if len(e.Close.XLogs) < 6 {
		t.Fatalf("expected distinct XLogs entries, got %d", len(e.Close.XLogs))
	}
}

func TestMultiInputIndicatorsIncludeAllSeriesIDsInCacheKey(t *testing.T) {
	e, err := NewBarEnv("test", "spot", "BTC/USDT", "1m")
	if err != nil {
		t.Fatal(err)
	}
	assertDistinct := func(name string, a, b *Series) {
		t.Helper()
		if a == b {
			t.Fatalf("%s reused cached Series when secondary input Series changed", name)
		}
	}

	var corrEth, corrSol float64
	var vwma1, vwma2 float64
	for i := 0; i < 15; i++ {
		btc := 100.0 + float64(i)*2.0 + float64(i%3)
		if err := e.OnBar(int64(i+1)*60000, btc-1, btc+3, btc-3, btc, 10+float64(i), 1000, 5+float64(i*2), 1); err != nil {
			t.Fatal(err)
		}
		eth := e.Close.Mul(1.5).Add(7.0)
		sol := e.Close.Mul(-1.2).Add(500.0)
		volAlt := e.BuyVolume.Mul(3.0).Add(5.0)
		highAlt := e.High.Add(10.0)
		lowAlt := e.Low.Sub(10.0)
		closeAlt := e.Close.Add(5.0)

		c1 := Correlation(e.Close, eth, 5)
		c2 := Correlation(e.Close, sol, 5)
		assertDistinct("Correlation", c1, c2)
		corrEth, corrSol = c1.Get(0), c2.Get(0)

		vw1 := VWMA(e.Close, e.Volume, 5)
		vw2 := VWMA(e.Close, volAlt, 5)
		assertDistinct("VWMA", vw1, vw2)
		vwma1, vwma2 = vw1.Get(0), vw2.Get(0)

		assertDistinct("VWAP vol", VWAP(e.Close, e.Volume), VWAP(e.Close, volAlt))
		assertDistinct("VWAP 2arg vs 4arg", VWAP(e.Close, e.Volume), VWAP(e.High, e.Low, e.Close, e.Volume))
		assertDistinct("HLC3", HLC3(e.High, e.Low, e.Close), HLC3(highAlt, lowAlt, e.Close))
		assertDistinct("HL2", HL2(e.High, e.Low), HL2(highAlt, e.Low))
		assertDistinct("Supertrend", Supertrend(e.High, e.Low, e.Close, 4, 2.0), Supertrend(highAlt, lowAlt, e.Close, 4, 2.0))
		stL1, stD1 := SupertrendDir(e.High, e.Low, e.Close, 4, 2.0)
		stL2, stD2 := SupertrendDir(highAlt, lowAlt, e.Close, 4, 2.0)
		assertDistinct("SupertrendDir line", stL1, stL2)
		assertDistinct("SupertrendDir dir", stD1, stD2)
		assertDistinct("Fisher", Fisher(e.High, e.Low, 5), Fisher(e.High, lowAlt, 5))
		ft1, ftr1 := FisherTransform(e.High, e.Low, 5)
		ft2, ftr2 := FisherTransform(e.High, lowAlt, 5)
		assertDistinct("FisherTransform", ft1, ft2)
		assertDistinct("FisherTransform trigger", ftr1, ftr2)

		atr := ATR(e.High, e.Low, e.Close, 4)
		assertDistinct("ATR", atr, ATR(e.High, lowAlt, closeAlt, 4))
		assertDistinct("TR", TR(e.High, e.Low, e.Close), TR(e.High, lowAlt, closeAlt))
		assertDistinct("UTBot", UTBot(e.Close, atr, 2.0), UTBot(closeAlt, atr, 2.0))
		assertDistinct("DX", DX(e.High, e.Low, e.Close, 4), DX(highAlt, lowAlt, e.Close, 4))
		assertDistinct("WilderDX", WilderDX(e.High, e.Low, e.Close, 4), WilderDX(highAlt, lowAlt, e.Close, 4))
		assertDistinct("VPCI", VPCI(e.Close, e.Volume, 4), VPCI(e.Close, volAlt, 4))
		assertDistinct("StandardVPCI", StandardVPCI(e.Close, e.Volume, 3, 6), StandardVPCI(e.Close, volAlt, 3, 6))
		assertDistinct("OBV", OBV(e.Close, e.Volume), OBV(e.Close, volAlt))
		assertDistinct("WillRHL", WillRHL(e.High, e.Low, e.Close, 5), WillRHL(highAlt, lowAlt, e.Close, 5))
		assertDistinct("MFIHLCV", MFIHLCV(e.High, e.Low, e.Close, e.Volume, 5), MFIHLCV(e.High, e.Low, e.Close, volAlt, 5))
		assertDistinct("CHOPHLC", CHOPHLC(e.High, e.Low, e.Close, 5), CHOPHLC(highAlt, lowAlt, e.Close, 5))
		assertDistinct("CMFHLCV", CMFHLCV(e.High, e.Low, e.Close, e.Volume, 5), CMFHLCV(highAlt, lowAlt, e.Close, volAlt, 5))
		assertDistinct("ADLHLCV", ADLHLCV(e.High, e.Low, e.Close, e.Volume), ADLHLCV(highAlt, lowAlt, e.Close, volAlt))
		assertDistinct("EFICV", EFICV(e.Close, e.Volume, 5), EFICV(e.Close, volAlt, 5))
		du1, _, _ := Donchian(e.High, e.Low, 4)
		du2, _, _ := Donchian(e.High, lowAlt, 4)
		assertDistinct("Donchian", du1, du2)
		ku1, _, _ := KeltnerChannel(e.High, e.Low, e.Close, 4, 1.5)
		ku2, _, _ := KeltnerChannel(highAlt, lowAlt, e.Close, 4, 1.5)
		assertDistinct("KeltnerChannel", ku1, ku2)
		pm1, _ := PMAX(e.High, e.Low, e.Close, 4, 2.0)
		pm2, _ := PMAX(highAlt, lowAlt, e.Close, 4, 2.0)
		assertDistinct("PMAX", pm1, pm2)
		assertDistinct("Stoch", Stoch(e.High, e.Low, e.Close, 5), Stoch(e.High, e.Low, closeAlt, 5))
		k1, _, _ := KDJ(e.High, e.Low, e.Close, 5, 3, 3)
		k2, _, _ := KDJ(e.High, e.Low, closeAlt, 5, 3, 3)
		assertDistinct("KDJ", k1, k2)
		assertDistinct("AO", AO(e.High, e.Low, 2, 5), AO(e.High, lowAlt, 2, 5))
		assertDistinct("CCI 1arg vs 4arg", CCI(e.High, 5), CCI(e.High, e.Low, e.Close, 5))
	}
	if !(corrEth > 0.9 && corrSol < -0.9) {
		t.Fatalf("Correlation values polluted across series: eth=%v sol=%v", corrEth, corrSol)
	}
	if math.Abs(vwma1-vwma2) < 1e-6 {
		t.Fatalf("VWMA values unexpectedly identical across distinct volume series: %v vs %v", vwma1, vwma2)
	}
}
