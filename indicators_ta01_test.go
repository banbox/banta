package banta

import (
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

func assertExactOrTol(t *testing.T, name string, got, want []float64, tol float64) {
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
		if math.Abs(got[i]-want[i]) > tol {
			t.Fatalf("%s[%d] mismatch: got %.17g, want %.17g (diff %.3e)", name, i, got[i], want[i], math.Abs(got[i]-want[i]))
		}
	}
}

func makeNaNRichKlines() []Kline {
	n := 45
	ks := make([]Kline, n)
	for i := 0; i < n; i++ {
		base := 100.0 + 12.0*math.Sin(float64(i)*0.35) + float64(i)*0.4
		h, l, c, v := base+2.5, base-2.0, base+0.3, 50.0+float64((i*7)%19)
		if i == 0 || i == 1 || i == 14 || i == 29 {
			h, l, c, v = math.NaN(), math.NaN(), math.NaN(), math.NaN()
		} else if i == 21 {
			v = math.NaN()
		}
		ks[i] = Kline{
			Time:   int64(i+1) * 60000,
			Open:   base,
			High:   h,
			Low:    l,
			Close:  c,
			Volume: v,
		}
	}
	return ks
}

func TestEhlersMAMACorrectnessAndParity(t *testing.T) {
	// 1. Constant series must have 6 warmup NaNs and then exact constant output.
	constIn := make([]float64, 20)
	for i := range constIn {
		constIn[i] = 250.5
	}
	vm, vf := tav.EhlersMAMA(constIn, 0.5, 0.05)
	for i := 0; i < 6; i++ {
		if !math.IsNaN(vm[i]) || !math.IsNaN(vf[i]) {
			t.Fatalf("EhlersMAMA warmup[%d] expected NaN, got (%v, %v)", i, vm[i], vf[i])
		}
	}
	for i := 6; i < len(constIn); i++ {
		if math.Abs(vm[i]-250.5) > 1e-12 || math.Abs(vf[i]-250.5) > 1e-12 {
			t.Fatalf("EhlersMAMA constant[%d] got (%v, %v), want 250.5", i, vm[i], vf[i])
		}
	}

	// 2. Step jump: MAMA responds faster than FAMA.
	stepIn := make([]float64, 15)
	for i := range stepIn {
		if i < 8 {
			stepIn[i] = 100.0
		} else {
			stepIn[i] = 150.0
		}
	}
	sm, sf := tav.EhlersMAMA(stepIn, 0.5, 0.05)
	if !(sm[8] > sf[8] && sm[8] > 100.0 && sm[8] <= 125.0+1e-9) {
		t.Fatalf("EhlersMAMA step response invalid: mama=%v fama=%v", sm[8], sf[8])
	}

	// 3. Invalid limits return all NaNs.
	badM, badF := tav.EhlersMAMA(constIn, 0.05, 0.5)
	for i := range badM {
		if !math.IsNaN(badM[i]) || !math.IsNaN(badF[i]) {
			t.Fatalf("expected NaN for slowLimit > fastLimit at %d", i)
		}
	}

	// 4. State vs Vector parity on DataKline and NaN-rich fixture + Clone/Cut safety.
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, _, _, c, _, _ := extractOHLCV(tc.ks)
		wantM, wantF := tav.EhlersMAMA(c, 0.5, 0.05)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		e.MaxCache = 16
		var gotM, gotF []float64
		var clonedEnv *BarEnv
		split := len(tc.ks) / 2
		RunFakeEnv(e, tc.ks, func(i int, _ Kline) {
			m, f := EhlersMAMA(e.Close, 0.5, 0.05)
			gotM = append(gotM, m.Get(0))
			gotF = append(gotF, f.Get(0))
			if i == split {
				clonedEnv = e.Clone()
			}
		})
		assertExactOrTol(t, "EhlersMAMA/"+tc.name, gotM, wantM, 1e-12)
		assertExactOrTol(t, "EhlersFAMA/"+tc.name, gotF, wantF, 1e-12)

		// Verify cloned environment continues identically without state sharing.
		var cloneM []float64
		for i := split + 1; i < len(tc.ks); i++ {
			b := tc.ks[i]
			_ = clonedEnv.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum)
			m, _ := EhlersMAMA(clonedEnv.Close, 0.5, 0.05)
			cloneM = append(cloneM, m.Get(0))
		}
		assertExactOrTol(t, "EhlersMAMA/Clone/"+tc.name, cloneM, wantM[split+1:], 1e-12)
	}
}

func TestFisherTransformFormulaAndParity(t *testing.T) {
	// 1. Hand-calculated 4-bar oracle (period=3): hl2 = [10, 12, 14, 12]
	high := []float64{11, 13, 15, 13}
	low := []float64{9, 11, 13, 11}
	gotF, gotT := tav.FisherTransform(high, low, 3)
	// Bar 2: x=1.0 -> val=0.33 -> fish = 0.5*ln(1.33/0.67), trig = NaN
	wantF2 := 0.5 * math.Log(1.33/0.67)
	// Bar 3: window=[12,14,12], x=-1.0 -> val=-0.33 + 0.67*0.33 = -0.1089 -> fish = 0.5*ln((1-0.1089)/(1+0.1089)) + 0.5*wantF2
	v3 := -0.33 + 0.67*0.33
	wantF3 := 0.5*math.Log((1+v3)/(1-v3)) + 0.5*wantF2
	assertExactOrTol(t, "FisherTransform hand fish", gotF, []float64{math.NaN(), math.NaN(), wantF2, wantF3}, 1e-15)
	assertExactOrTol(t, "FisherTransform hand trig", gotT, []float64{math.NaN(), math.NaN(), math.NaN(), wantF2}, 1e-15)

	// 2. Monotonic 30-bar streak must clamp at ±0.999 and never produce ±Inf/NaN.
	mh, ml := make([]float64, 30), make([]float64, 30)
	for i := range mh {
		mh[i] = float64(100 + i*10 + 1)
		ml[i] = float64(100 + i*10 - 1)
	}
	cf, _ := tav.FisherTransform(mh, ml, 3)
	for i := 2; i < len(cf); i++ {
		if math.IsNaN(cf[i]) || math.IsInf(cf[i], 0) {
			t.Fatalf("FisherTransform overflowed at bar %d: %v", i, cf[i])
		}
	}

	// 3. State vs Vector parity across DataKline and NaN-rich data + Clone safety.
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, h, l, _, _, _ := extractOHLCV(tc.ks)
		wf, wt := tav.FisherTransform(h, l, 9)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		var sf, st []float64
		var cloned *BarEnv
		split := len(tc.ks) / 2
		RunFakeEnv(e, tc.ks, func(i int, _ Kline) {
			fSer, tSer := FisherTransform(e.High, e.Low, 9)
			sf = append(sf, fSer.Get(0))
			st = append(st, tSer.Get(0))
			if i == split {
				cloned = e.Clone()
			}
		})
		assertExactOrTol(t, "FisherTransform/"+tc.name, sf, wf, 1e-12)
		assertExactOrTol(t, "FisherTrigger/"+tc.name, st, wt, 1e-12)

		var cf2 []float64
		for i := split + 1; i < len(tc.ks); i++ {
			b := tc.ks[i]
			_ = cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum)
			fSer, _ := FisherTransform(cloned.High, cloned.Low, 9)
			cf2 = append(cf2, fSer.Get(0))
		}
		assertExactOrTol(t, "FisherTransform/Clone/"+tc.name, cf2, wf[split+1:], 1e-12)
	}
}

func TestWilderDXFormulaAndADXIdentity(t *testing.T) {
	// 1. Flat bars must yield 0.0 after warmup, never NaN.
	fh := []float64{10, 10, 10, 10, 10}
	fl := []float64{8, 8, 8, 8, 8}
	fc := []float64{9, 9, 9, 9, 9}
	flatDX := tav.WilderDX(fh, fl, fc, 3)
	assertExactOrTol(t, "WilderDX flat", flatDX, []float64{math.NaN(), math.NaN(), math.NaN(), 0, 0}, 1e-15)

	// 2. Algebraic identity against TA-Lib-verified ADX on DataKline: RMA(WilderDX(9), 9) == ADX(9).
	_, h, l, c, _, _ := extractOHLCV(DataKline)
	vecDX := tav.WilderDX(h, l, c, 9)
	vecADXFromDX := tav.RMA(vecDX, 9)
	vecADX := tav.ADX(h, l, c, 9)
	assertExactOrTol(t, "RMA(WilderDX,9)==ADX(9)", vecADXFromDX, vecADX, 1e-11)

	// 3. State vs Vector parity on DataKline and NaN-rich data + invalid period.
	if bad := tav.WilderDX(h, l, c, 0); !math.IsNaN(bad[len(bad)-1]) {
		t.Fatal("WilderDX period=0 expected NaN")
	}
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, th, tl, tcClose, _, _ := extractOHLCV(tc.ks)
		want := tav.WilderDX(th, tl, tcClose, 9)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		var got []float64
		RunFakeEnv(e, tc.ks, func(_ int, _ Kline) {
			got = append(got, WilderDX(e.High, e.Low, e.Close, 9).Get(0))
		})
		assertExactOrTol(t, "WilderDX/"+tc.name, got, want, 1e-12)
	}
}

func TestStandardVPCIFormulaAndParity(t *testing.T) {
	// 1. Verify exact VPC * VPR * VM composition on clean DataKline.
	_, _, _, c, v, _ := extractOHLCV(DataKline)
	gotVec := tav.StandardVPCI(c, v, 5, 20)
	vwmaL := tav.VWMA(c, v, 20)
	smaL := tav.SMA(c, 20)
	vwmaS := tav.VWMA(c, v, 5)
	smaS := tav.SMA(c, 5)
	volS := tav.SMA(v, 5)
	volL := tav.SMA(v, 20)
	wantComp := make([]float64, len(c))
	for i := range c {
		if math.IsNaN(vwmaL[i]) || math.IsNaN(smaL[i]) || math.IsNaN(vwmaS[i]) || math.IsNaN(smaS[i]) || volL[i] == 0 || smaS[i] == 0 {
			wantComp[i] = math.NaN()
		} else {
			wantComp[i] = (vwmaL[i] - smaL[i]) * (vwmaS[i] / smaS[i]) * (volS[i] / volL[i])
		}
	}
	assertExactOrTol(t, "StandardVPCI formula", gotVec, wantComp, 1e-10)

	// 2. Zero volume yields NaN without division-by-zero Inf.
	zv := make([]float64, 10)
	zc := []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19}
	zOut := tav.StandardVPCI(zc, zv, 2, 4)
	for i, val := range zOut {
		if !math.IsNaN(val) {
			t.Fatalf("StandardVPCI zero volume[%d] = %v, want NaN", i, val)
		}
	}

	// 3. State vs Vector parity including partial-NaN (bar 21 has valid Close and NaN Volume!) and Clone.
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, _, _, tcC, tcV, _ := extractOHLCV(tc.ks)
		want := tav.StandardVPCI(tcC, tcV, 4, 10)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		var got []float64
		var cloned *BarEnv
		split := len(tc.ks) / 2
		RunFakeEnv(e, tc.ks, func(i int, _ Kline) {
			got = append(got, StandardVPCI(e.Close, e.Volume, 4, 10).Get(0))
			if i == split {
				cloned = e.Clone()
			}
		})
		assertExactOrTol(t, "StandardVPCI/"+tc.name, got, want, 1e-12)

		var gotClone []float64
		for i := split + 1; i < len(tc.ks); i++ {
			b := tc.ks[i]
			_ = cloned.OnBar(b.Time, b.Open, b.High, b.Low, b.Close, b.Volume, b.Quote, b.BuyVolume, b.TradeNum)
			gotClone = append(gotClone, StandardVPCI(cloned.Close, cloned.Volume, 4, 10).Get(0))
		}
		assertExactOrTol(t, "StandardVPCI/Clone/"+tc.name, gotClone, want[split+1:], 1e-12)
	}
}

func TestSupertrendDirCorrectnessAndParity(t *testing.T) {
	// Uptrend followed by sharp breakdown must flip dir from +1 to -1.
	ks := []Kline{
		{Time: 1, Open: 100, High: 102, Low: 99, Close: 101, Volume: 10},
		{Time: 2, Open: 101, High: 104, Low: 100, Close: 103, Volume: 10},
		{Time: 3, Open: 103, High: 106, Low: 102, Close: 105, Volume: 10},
		{Time: 4, Open: 105, High: 108, Low: 104, Close: 107, Volume: 10},
		{Time: 5, Open: 107, High: 107, Low: 90, Close: 91, Volume: 10},
		{Time: 6, Open: 91, High: 92, Low: 85, Close: 86, Volume: 10},
	}
	_, h, l, c, _, _ := extractOHLCV(ks)
	vLine, vDir := tav.SupertrendDir(h, l, c, 3, 1.5)
	vLegacy := tav.Supertrend(h, l, c, 3, 1.5)
	assertExactOrTol(t, "Supertrend==SupertrendDir.line", vLine, vLegacy, 0)
	if !math.IsNaN(vDir[0]) || !math.IsNaN(vDir[1]) || !math.IsNaN(vDir[2]) {
		t.Fatalf("expected warmup NaN dirs: %v", vDir[:3])
	}
	if vDir[3] != 1 || vDir[4] != -1 || vDir[5] != -1 {
		t.Fatalf("expected dir [+1, -1, -1] on breakdown, got %v", vDir[3:])
	}

	// State vs Vector parity across DataKline and NaNRich + Clone/Cut safety.
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, th, tl, tcC, _, _ := extractOHLCV(tc.ks)
		wantL, wantD := tav.SupertrendDir(th, tl, tcC, 7, 2.5)
		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		e.MaxCache = 18
		var gotL, gotD, gotSingle []float64
		RunFakeEnv(e, tc.ks, func(_ int, _ Kline) {
			line, dir := SupertrendDir(e.High, e.Low, e.Close, 7, 2.5)
			gotL = append(gotL, line.Get(0))
			gotD = append(gotD, dir.Get(0))
			gotSingle = append(gotSingle, Supertrend(e.High, e.Low, e.Close, 7, 2.5).Get(0))
		})
		assertExactOrTol(t, "SupertrendDir.line/"+tc.name, gotL, wantL, 1e-12)
		assertExactOrTol(t, "SupertrendDir.dir/"+tc.name, gotD, wantD, 0)
		assertExactOrTol(t, "Supertrend==SupertrendDir/"+tc.name, gotSingle, wantL, 0)
	}
}

func TestSeriesConvenienceHelpersParityAndNaNResilience(t *testing.T) {
	// Verify caller slice immutability on tav.CMF when volume has NaN/0.
	h0 := []float64{12, 13, 14, 15, 16, 17}
	l0 := []float64{9, 10, 11, 12, 13, 14}
	c0 := []float64{11, 12, 13, 14, 15, 16}
	v0 := []float64{10, 0, math.NaN(), 20, 30, 40}
	vCopy := append([]float64(nil), v0...)
	_ = tav.CMFHLCV(h0, l0, c0, v0, 3)
	assertExactOrTol(t, "tav.CMFHLCV input immutability", v0, vCopy, 0)

	// Verify BarEnv wrappers and custom-Series helpers match tav across DataKline & NaNRich.
	for _, tc := range []struct {
		name string
		ks   []Kline
	}{
		{"DataKline", DataKline},
		{"NaNRich", makeNaNRichKlines()},
	} {
		_, h, l, c, v, _ := extractOHLCV(tc.ks)
		// Custom scaled series (simulating secondary symbol / synthetic series without dedicated BarEnv).
		sh, sl, sc, sv := make([]float64, len(c)), make([]float64, len(c)), make([]float64, len(c)), make([]float64, len(c))
		for i := range c {
			sh[i], sl[i], sc[i], sv[i] = h[i]*1.2+5, l[i]*1.2+5, c[i]*1.2+5, v[i]*2.5
		}

		e, _ := NewBarEnv("test", "spot", "BTC/USDT", "1m")
		var willr, mfi, chop, cmf, adl, efi []float64
		var envWillr, envMfi, envChop, envCmf, envAdl, envEfi []float64
		RunFakeEnv(e, tc.ks, func(_ int, _ Kline) {
			envWillr = append(envWillr, WillR(e, 10).Get(0))
			envMfi = append(envMfi, MFI(e, 10).Get(0))
			envChop = append(envChop, CHOP(e, 10).Get(0))
			envCmf = append(envCmf, CMF(e, 10).Get(0))
			envAdl = append(envAdl, ADL(e).Get(0))
			envEfi = append(envEfi, EFI(e, 6).Get(0))

			ch := e.High.Mul(1.2).Add(5.0)
			cl := e.Low.Mul(1.2).Add(5.0)
			cc := e.Close.Mul(1.2).Add(5.0)
			cv := e.Volume.Mul(2.5)
			willr = append(willr, WillRHL(ch, cl, cc, 10).Get(0))
			mfi = append(mfi, MFIHLCV(ch, cl, cc, cv, 10).Get(0))
			chop = append(chop, CHOPHLC(ch, cl, cc, 10).Get(0))
			cmf = append(cmf, CMFHLCV(ch, cl, cc, cv, 10).Get(0))
			adl = append(adl, ADLHLCV(ch, cl, cc, cv).Get(0))
			efi = append(efi, EFICV(cc, cv, 6).Get(0))
		})

		assertExactOrTol(t, "WillR env/"+tc.name, envWillr, tav.WillRHL(h, l, c, 10), 1e-11)
		assertExactOrTol(t, "MFI env/"+tc.name, envMfi, tav.MFIHLCV(h, l, c, v, 10), 1e-11)
		assertExactOrTol(t, "CHOP env/"+tc.name, envChop, tav.CHOPHLC(h, l, c, 10), 1e-11)
		assertExactOrTol(t, "CMF env/"+tc.name, envCmf, tav.CMFHLCV(h, l, c, v, 10), 1e-11)
		assertExactOrTol(t, "ADL env/"+tc.name, envAdl, tav.ADLHLCV(h, l, c, v), 1e-9)
		assertExactOrTol(t, "EFI env/"+tc.name, envEfi, tav.EFICV(c, v, 6), 1e-9)

		assertExactOrTol(t, "WillRHL custom/"+tc.name, willr, tav.WillRHL(sh, sl, sc, 10), 1e-11)
		assertExactOrTol(t, "MFIHLCV custom/"+tc.name, mfi, tav.MFIHLCV(sh, sl, sc, sv, 10), 1e-11)
		assertExactOrTol(t, "CHOPHLC custom/"+tc.name, chop, tav.CHOPHLC(sh, sl, sc, 10), 1e-11)
		assertExactOrTol(t, "CMFHLCV custom/"+tc.name, cmf, tav.CMFHLCV(sh, sl, sc, sv, 10), 1e-11)
		assertExactOrTol(t, "ADLHLCV custom/"+tc.name, adl, tav.ADLHLCV(sh, sl, sc, sv), 1e-9)
		assertExactOrTol(t, "EFICV custom/"+tc.name, efi, tav.EFICV(sc, sv, 6), 1e-9)

		if tc.name == "NaNRich" && math.IsNaN(adl[len(adl)-1]) {
			t.Fatal("ADLHLCV remained poisoned by earlier interior NaN")
		}
	}
}
