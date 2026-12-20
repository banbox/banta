package banta

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

// This file checks cache-key isolation of every stateful indicator.
//
// Each case (indicator + one concrete parameter/input combination) is first
// run alone in a fresh BarEnv to get a baseline. Then ALL cases are run
// together in one shared BarEnv (forward order, reverse order, and calling
// every case twice per bar). If any two cases map to the same cache slot, or
// a parameter / input series is missing from a key, the shared run diverges
// from the baseline.

type isoCase struct {
	name string
	fn   func(e *BarEnv) []*Series
}

func outs(ss ...*Series) []*Series { return ss }

type ohlcSel struct {
	name       string
	o, h, l, c func(e *BarEnv) *Series
}

func isoSources() []struct {
	name string
	f    func(e *BarEnv) *Series
} {
	return []struct {
		name string
		f    func(e *BarEnv) *Series
	}{
		{"close", func(e *BarEnv) *Series { return e.Close }},
		{"open", func(e *BarEnv) *Series { return e.Open }},
		{"c+o", func(e *BarEnv) *Series { return e.Close.Add(e.Open) }},
		{"c+3", func(e *BarEnv) *Series { return e.Close.Add(3.0) }},
	}
}

func isoOHLC() []ohlcSel {
	id := func(f func(e *BarEnv) *Series) func(e *BarEnv) *Series { return f }
	return []ohlcSel{
		{"base",
			id(func(e *BarEnv) *Series { return e.Open }), id(func(e *BarEnv) *Series { return e.High }),
			id(func(e *BarEnv) *Series { return e.Low }), id(func(e *BarEnv) *Series { return e.Close })},
		{"closeIsOpen",
			id(func(e *BarEnv) *Series { return e.Open }), id(func(e *BarEnv) *Series { return e.High }),
			id(func(e *BarEnv) *Series { return e.Low }), id(func(e *BarEnv) *Series { return e.Open })},
		{"highUp",
			id(func(e *BarEnv) *Series { return e.Open }), id(func(e *BarEnv) *Series { return e.High.Add(1.5) }),
			id(func(e *BarEnv) *Series { return e.Low }), id(func(e *BarEnv) *Series { return e.Close })},
		{"lowDown",
			id(func(e *BarEnv) *Series { return e.Open }), id(func(e *BarEnv) *Series { return e.High }),
			id(func(e *BarEnv) *Series { return e.Low.Sub(1.5) }), id(func(e *BarEnv) *Series { return e.Close })},
		{"openShift",
			id(func(e *BarEnv) *Series { return e.Open.Add(0.7) }), id(func(e *BarEnv) *Series { return e.High }),
			id(func(e *BarEnv) *Series { return e.Low }), id(func(e *BarEnv) *Series { return e.Close })},
	}
}

func isoVolumes() []struct {
	name string
	f    func(e *BarEnv) *Series
} {
	return []struct {
		name string
		f    func(e *BarEnv) *Series
	}{
		{"vol", func(e *BarEnv) *Series { return e.Volume }},
		{"vol+100", func(e *BarEnv) *Series { return e.Volume.Add(100.0) }},
		{"buyvol", func(e *BarEnv) *Series { return e.BuyVolume }},
	}
}

func buildIsoCases() []isoCase {
	var cs []isoCase
	add := func(name string, fn func(e *BarEnv) []*Series) { cs = append(cs, isoCase{name, fn}) }

	// periods chosen to stress integer packing (>=10, >=100, >=1000 digits) and nearby values
	periods := []int{2, 3, 5, 9, 10, 11, 14, 20, 21, 100, 101}
	smallPeriods := []int{3, 5, 10, 11}
	floats := []float64{0.1, 0.1000001, 0.2, 0.5, 1.0, 2.0, 2.5, 3.0}

	// ---- single source, single int period ----
	type srcPer struct {
		name string
		f    func(s *Series, p int) []*Series
		ps   []int
	}
	srcPers := []srcPer{
		{"SMA", func(s *Series, p int) []*Series { return outs(SMA(s, p)) }, periods},
		{"EMA", func(s *Series, p int) []*Series { return outs(EMA(s, p)) }, periods},
		{"RMA", func(s *Series, p int) []*Series { return outs(RMA(s, p)) }, periods},
		{"WMA", func(s *Series, p int) []*Series { return outs(WMA(s, p)) }, periods},
		{"DEMA", func(s *Series, p int) []*Series { return outs(DEMA(s, p)) }, smallPeriods},
		{"TEMA", func(s *Series, p int) []*Series { return outs(TEMA(s, p)) }, smallPeriods},
		{"T3", func(s *Series, p int) []*Series { return outs(T3(s, p)) }, smallPeriods},
		{"HMA", func(s *Series, p int) []*Series { return outs(HMA(s, p)) }, smallPeriods},
		{"KAMA", func(s *Series, p int) []*Series { return outs(KAMA(s, p)) }, periods},
		{"VIDYA", func(s *Series, p int) []*Series { return outs(VIDYA(s, p)) }, smallPeriods},
		{"ZLMA", func(s *Series, p int) []*Series { return outs(ZLMA(s, p)) }, smallPeriods},
		{"TRIMA", func(s *Series, p int) []*Series { return outs(TRIMA(s, p)) }, smallPeriods},
		{"SSF", func(s *Series, p int) []*Series { return outs(SSF(s, p)) }, smallPeriods},
		{"Sum", func(s *Series, p int) []*Series { return outs(Sum(s, p)) }, periods},
		{"ER", func(s *Series, p int) []*Series { return outs(ER(s, p)) }, smallPeriods},
		{"RSI", func(s *Series, p int) []*Series { return outs(RSI(s, p)) }, periods},
		{"RSI50", func(s *Series, p int) []*Series { return outs(RSI50(s, p)) }, smallPeriods},
		{"CMO", func(s *Series, p int) []*Series { return outs(CMO(s, p)) }, periods},
		{"ROC", func(s *Series, p int) []*Series { return outs(ROC(s, p)) }, periods},
		{"ROCR", func(s *Series, p int) []*Series { return outs(ROCR(s, p)) }, periods},
		{"MOM", func(s *Series, p int) []*Series { return outs(MOM(s, p)) }, periods},
		{"DPO", func(s *Series, p int) []*Series { return outs(DPO(s, p)) }, smallPeriods},
		{"TRIX", func(s *Series, p int) []*Series { return outs(TRIX(s, p)) }, smallPeriods},
		{"CCI", func(s *Series, p int) []*Series { return outs(CCI(s, p)) }, periods},
		{"PercentRank", func(s *Series, p int) []*Series { return outs(PercentRank(s, p)) }, smallPeriods},
		{"CTI", func(s *Series, p int) []*Series { return outs(CTI(s, p)) }, smallPeriods},
		{"LinReg", func(s *Series, p int) []*Series { return outs(LinReg(s, p)) }, periods},
		{"Slope", func(s *Series, p int) []*Series { return outs(Slope(s, p)) }, smallPeriods},
		{"LinRegAngle", func(s *Series, p int) []*Series { return outs(LinearRegAngle(s, p)) }, smallPeriods},
		{"Highest", func(s *Series, p int) []*Series { return outs(Highest(s, p)) }, periods},
		{"Lowest", func(s *Series, p int) []*Series { return outs(Lowest(s, p)) }, periods},
		{"HighestBar", func(s *Series, p int) []*Series { return outs(HighestBar(s, p)) }, smallPeriods},
		{"LowestBar", func(s *Series, p int) []*Series { return outs(LowestBar(s, p)) }, smallPeriods},
		{"StdDev", func(s *Series, p int) []*Series { return outs(StdDev(s, p)) }, periods},
		{"AvgDev", func(s *Series, p int) []*Series { return outs(AvgDev(s, p)) }, periods},
		{"Rising", func(s *Series, p int) []*Series { return outs(Rising(s, p)) }, smallPeriods},
		{"Falling", func(s *Series, p int) []*Series { return outs(Falling(s, p)) }, smallPeriods},
		{"McGinley", func(s *Series, p int) []*Series { return outs(McGinleyDynamic(s, p)) }, smallPeriods},
		{"Butterworth2", func(s *Series, p int) []*Series { return outs(Butterworth2(s, p)) }, smallPeriods},
		{"ZScore", func(s *Series, p int) []*Series { return outs(ZScore(s, p)) }, smallPeriods},
		{"Skew", func(s *Series, p int) []*Series { return outs(Skew(s, p)) }, smallPeriods},
		{"Kurt", func(s *Series, p int) []*Series { return outs(Kurt(s, p)) }, smallPeriods},
		{"RSquare", func(s *Series, p int) []*Series { return outs(RSquare(s, p)) }, smallPeriods},
		{"Hurst", func(s *Series, p int) []*Series { return outs(Hurst(s, p)) }, []int{20, 21, 30}},
		{"FDI", func(s *Series, p int) []*Series { return outs(FDI(s, p)) }, smallPeriods},
		{"Back", func(s *Series, p int) []*Series { return outs(s.Back(p)) }, smallPeriods},
	}
	for _, sp := range srcPers {
		for _, src := range isoSources() {
			for _, p := range sp.ps {
				sp, src, p := sp, src, p
				add(fmt.Sprintf("%s/%s/%d", sp.name, src.name, p), func(e *BarEnv) []*Series { return sp.f(src.f(e), p) })
			}
		}
	}

	// ---- single source, no params ----
	for _, src := range isoSources() {
		src := src
		add("SWMA/"+src.name, func(e *BarEnv) []*Series { return outs(SWMA(src.f(e))) })
		add("TD/"+src.name, func(e *BarEnv) []*Series { return outs(TD(src.f(e))) })
		add("Cum/"+src.name, func(e *BarEnv) []*Series { return outs(Cum(src.f(e))) })
		add("Abs/"+src.name, func(e *BarEnv) []*Series { return outs(src.f(e).Sub(100.0).Abs()) })
		add("Change/"+src.name, func(e *BarEnv) []*Series { return outs(Change(src.f(e))) })
	}

	// ---- two-int params ----
	for _, src := range isoSources() {
		src := src
		for _, kv := range [][2]int{{12, 26}, {12, 25}, {13, 26}, {5, 100}, {5, 200}, {6, 100}, {3, 10}, {10, 3}} {
			kv := kv
			add(fmt.Sprintf("TSI/%s/%v", src.name, kv), func(e *BarEnv) []*Series { return outs(TSI(src.f(e), kv[0], kv[1])) })
		}
		for _, lr := range [][2]int{{2, 3}, {3, 2}, {2, 12}, {12, 2}, {1, 1000 - 1}, {3, 4}} {
			lr := lr
			add(fmt.Sprintf("PivotHigh/%s/%v", src.name, lr), func(e *BarEnv) []*Series { return outs(PivotHigh(src.f(e), lr[0], lr[1])) })
			add(fmt.Sprintf("PivotLow/%s/%v", src.name, lr), func(e *BarEnv) []*Series { return outs(PivotLow(src.f(e), lr[0], lr[1])) })
		}
		for _, pm := range [][2]int{{5, 3}, {5, 4}, {6, 3}, {14, 14}, {14, 10}, {14, 100}, {100, 14}} {
			pm := pm
			add(fmt.Sprintf("RMI/%s/%v", src.name, pm), func(e *BarEnv) []*Series { return outs(RMI(src.f(e), pm[0], pm[1])) })
		}
		for _, pq := range [][2]int{{5, 0}, {5, 1}, {6, 0}, {50, 0}, {50, 1}} {
			pq := pq
			add(fmt.Sprintf("CMOBy/%s/%v", src.name, pq), func(e *BarEnv) []*Series { return outs(CMOBy(src.f(e), pq[0], pq[1])) })
		}
		for _, pn := range [][2]int{{10, 4}, {10, 5}, {10, 3}, {20, 4}} {
			pn := pn
			add(fmt.Sprintf("EMABy/%s/%v", src.name, pn), func(e *BarEnv) []*Series { return outs(EMABy(src.f(e), pn[0], pn[1])) })
		}
		for _, pn := range [][2]int{{3, 2}, {3, 3}, {8, 2}, {8, 8}} {
			pn := pn
			add(fmt.Sprintf("ShannonEntropy/%s/%v", src.name, pn), func(e *BarEnv) []*Series { return outs(ShannonEntropy(src.f(e), pn[0]*5, pn[1])) })
			add(fmt.Sprintf("GaussianFilter/%s/%v", src.name, pn), func(e *BarEnv) []*Series { return outs(GaussianFilter(src.f(e), pn[0]+5, pn[1])) })
		}
		for _, tr := range [][3]int{{10, 2, 30}, {10, 2, 200}, {12, 2, 0 + 31}, {12, 3, 30}, {10, 3, 30}, {10, 4, 30}, {10, 2, 130}, {11, 2, 30}} {
			tr := tr
			add(fmt.Sprintf("KAMABy/%s/%v", src.name, tr), func(e *BarEnv) []*Series { return outs(KAMABy(src.f(e), tr[0], tr[1], tr[2])) })
		}
		for _, pm := range [][3]int{{3, 2, 1}, {3, 2, 100}, {3, 3, 1}, {4, 2, 1}, {100, 2, 1}, {99, 2, 1}} {
			pm := pm
			add(fmt.Sprintf("CRSI/%s/%v", src.name, pm), func(e *BarEnv) []*Series { return outs(CRSI(src.f(e), pm[0], pm[1], pm[2])) })
		}
		for _, v := range [][4]int{{3, 2, 5, 0}, {3, 2, 5, 1}, {3, 2, 100, 0}, {3, 3, 5, 0}, {100, 2, 5, 0}, {3, 2, 5, 2}, {3, 102, 5, 0}} {
			v := v
			add(fmt.Sprintf("CRSIBy/%s/%v", src.name, v), func(e *BarEnv) []*Series { return outs(CRSIBy(src.f(e), v[0], v[1], v[2], v[3])) })
		}
		for _, vt := range []int{0, 1, 2} {
			vt := vt
			add(fmt.Sprintf("UpDown/%s/%d", src.name, vt), func(e *BarEnv) []*Series { return outs(UpDown(src.f(e), vt)) })
		}
		// MACD / PPO
		for _, m := range [][3]int{{12, 26, 9}, {12, 25, 19}, {12, 26, 10}, {13, 26, 9}, {12, 125, 9}, {13, 25, 9}, {12, 26, 109}, {5, 100, 3}, {6, 0 + 100, 3}} {
			m := m
			add(fmt.Sprintf("MACD/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(MACD(src.f(e), m[0], m[1], m[2])) })
			add(fmt.Sprintf("PPO/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(PPO(src.f(e), m[0], m[1], m[2])) })
			for it := 0; it < 3; it++ {
				it := it
				add(fmt.Sprintf("MACDBy/%s/%v/%d", src.name, m, it), func(e *BarEnv) []*Series { return outs(MACDBy(src.f(e), m[0], m[1], m[2], it)) })
			}
		}
		// StochRSI
		for _, m := range [][4]int{{14, 14, 3, 3}, {14, 14, 3, 10}, {14, 14, 4, 0 + 3}, {14, 14, 3, 13}, {14, 15, 3, 3}, {15, 14, 3, 3}, {14, 14, 13, 3}, {14, 114, 3, 3}} {
			m := m
			add(fmt.Sprintf("StochRSI/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(StochRSI(src.f(e), m[0], m[1], m[2], m[3])) })
		}
		// KST
		for _, m := range [][8]int{{10, 15, 20, 30, 10, 10, 10, 15}, {10, 15, 20, 30, 10, 10, 10, 16}, {10, 15, 20, 30, 10, 10, 11, 15}, {11, 15, 20, 30, 10, 10, 10, 15}, {10, 15, 20, 31, 10, 10, 10, 15}} {
			m := m
			add(fmt.Sprintf("KST/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(KST(src.f(e), m[0], m[1], m[2], m[3], m[4], m[5], m[6], m[7])) })
		}
		// Stiffness
		for _, m := range [][3]int{{5, 3, 2}, {5, 3, 4}, {5, 4, 2}, {6, 3, 2}, {5, 13, 2}, {5, 3, 12}} {
			m := m
			add(fmt.Sprintf("Stiffness/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(Stiffness(src.f(e), m[0], m[1], m[2])) })
		}
		// STC
		for _, m := range []struct {
			p, f, s int
			a       float64
		}{{10, 12, 26, 0.5}, {10, 12, 26, 0.6}, {10, 12, 27, 0.5}, {11, 12, 26, 0.5}, {10, 13, 26, 0.5}, {10, 12, 26, 0.5000001}} {
			m := m
			add(fmt.Sprintf("STC/%s/%v", src.name, m), func(e *BarEnv) []*Series { return outs(STC(src.f(e), m.p, m.f, m.s, m.a)) })
		}
		// ALMA
		for _, a := range [][2]float64{{6, 0.85}, {6, 0.86}, {5, 0.85}, {0.85, 6}, {0.5, 1}, {1, 0.5}, {0.25, 0.5}, {0.5, 0.25}, {2, 0.5}, {2, 4}} {
			a := a
			for _, p := range []int{5, 6} {
				p := p
				add(fmt.Sprintf("ALMA/%s/%d/%v", src.name, p, a), func(e *BarEnv) []*Series { return outs(ALMA(src.f(e), p, a[0], a[1])) })
			}
		}
		// RMABy
		for _, a := range []struct {
			p, t int
			v    float64
		}{{5, 0, 0}, {5, 0, 1}, {5, 0, 50}, {5, 1, 0}, {5, 1, 50}, {6, 0, 0}, {5, 2, 0}} {
			a := a
			add(fmt.Sprintf("RMABy/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(RMABy(src.f(e), a.p, a.t, a.v)) })
		}
		// BBANDS
		for _, a := range [][3]float64{{5, 2, 2}, {5, 2, 1}, {5, 1, 2}, {5, 2.1, 2}, {6, 2, 2}, {5, 0.5, 4}, {5, 4, 0.5}, {5, 1, 0.5}, {5, 0.5, 1}, {5, 3, 3}} {
			a := a
			add(fmt.Sprintf("BBANDS/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(BBANDS(src.f(e), int(a[0]), a[1], a[2])) })
		}
		for _, a := range [][2]int{{5, 0}, {5, 1}, {6, 0}, {5, 2}} {
			a := a
			add(fmt.Sprintf("StdDevBy/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(StdDevBy(src.f(e), a[0], a[1])) })
		}
		// MAMA family and filters keyed by floats only
		for _, a := range [][2]float64{{0.5, 0.05}, {0.5, 0.06}, {0.6, 0.05}, {0.05, 0.5}, {0.25, 0.5}, {0.5, 0.25}, {1, 0.5}, {0.5, 1}, {2, 0.5}, {0.5, 2}, {0.1, 0.2}, {0.2, 0.1}} {
			a := a
			add(fmt.Sprintf("MAMA/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(MAMA(src.f(e), a[0], a[1])) })
			add(fmt.Sprintf("EhlersMAMA/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(EhlersMAMA(src.f(e), a[0], a[1])) })
			add(fmt.Sprintf("Kalman1D/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(Kalman1D(src.f(e), a[0], a[1])) })
			add(fmt.Sprintf("KalmanTrend/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(KalmanTrend(src.f(e), a[0], a[1])) })
			add(fmt.Sprintf("SAR/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(SAR(src.f(e).Add(2.0), src.f(e).Sub(2.0), a[0]/10, a[1]/2)) })
		}
		for _, g := range []float64{0.2, 0.5, 0.8, 0.8000001} {
			g := g
			add(fmt.Sprintf("LaguerreFilter/%s/%v", src.name, g), func(e *BarEnv) []*Series { return outs(LaguerreFilter(src.f(e), g)) })
			add(fmt.Sprintf("LaguerreRSI/%s/%v", src.name, g), func(e *BarEnv) []*Series { return outs(LaguerreRSI(src.f(e), g)) })
		}
		for _, p := range []int{10, 11} {
			for _, q := range []float64{0.25, 0.5, 0.75, 0.5000001} {
				p, q := p, q
				add(fmt.Sprintf("RollingQuantile/%s/%d/%v", src.name, p, q), func(e *BarEnv) []*Series { return outs(RollingQuantile(src.f(e), p, q)) })
			}
		}
		for _, p := range []int{10, 12} {
			for _, it := range []int{2, 3, 5} {
				p, it := p, it
				add(fmt.Sprintf("RollingKMeans3/%s/%d/%d", src.name, p, it), func(e *BarEnv) []*Series { return outs(RollingKMeans3(src.f(e), p, it)) })
			}
		}
		for _, a := range []struct {
			f, s, bb int
			bm, m    float64
		}{
			{12, 26, 20, 2, 3.7}, {12, 26, 20, 2, 3.8}, {12, 26, 20, 2.1, 3.7}, {12, 27, 20, 2, 3.7}, {12, 26, 21, 2, 3.7}, {13, 26, 20, 2, 3.7}} {
			a := a
			add(fmt.Sprintf("WaddahAttar/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(WaddahAttar(src.f(e), a.f, a.s, a.bb, a.bm, a.m)) })
		}
		for _, a := range []struct {
			r, s int
			w    float64
		}{{14, 5, 4.236}, {14, 5, 4.2}, {14, 6, 4.236}, {15, 5, 4.236}, {14, 5, 3}, {14, 15, 4.236}} {
			a := a
			add(fmt.Sprintf("QQE/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(QQE(src.f(e), a.r, a.s, a.w)) })
		}
		for _, a := range [][6]int{{13, 8, 5, 8, 5, 3}, {13, 8, 5, 8, 5, 4}, {13, 8, 5, 8, 6, 3}, {13, 8, 5, 9, 5, 3}, {13, 8, 6, 8, 5, 3}, {13, 9, 5, 8, 5, 3}, {14, 8, 5, 8, 5, 3}, {13, 8, 5, 8, 5, 103}} {
			a := a
			add(fmt.Sprintf("Alligator/%s/%v", src.name, a), func(e *BarEnv) []*Series { return outs(Alligator(src.f(e), a[0], a[1], a[2], a[3], a[4], a[5])) })
		}
		_ = floats
	}

	// ---- two sources + period ----
	for i, a := range isoSources() {
		for j, b := range isoSources() {
			if i == j {
				continue
			}
			a, b := a, b
			for _, p := range smallPeriods {
				p := p
				add(fmt.Sprintf("Correlation/%s/%s/%d", a.name, b.name, p), func(e *BarEnv) []*Series { return outs(Correlation(a.f(e), b.f(e), p)) })
				add(fmt.Sprintf("RollingBeta/%s/%s/%d", a.name, b.name, p+5), func(e *BarEnv) []*Series { return outs(RollingBeta(a.f(e), b.f(e), p+5)) })
			}
			add(fmt.Sprintf("HL2/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(HL2(a.f(e), b.f(e))) })
			add(fmt.Sprintf("Sub/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(Sub(a.f(e), b.f(e))) })
			add(fmt.Sprintf("AddSer/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(a.f(e).Add(b.f(e))) })
			add(fmt.Sprintf("MulSer/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(a.f(e).Mul(b.f(e))) })
			add(fmt.Sprintf("DivSer/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(a.f(e).Div(b.f(e))) })
			add(fmt.Sprintf("MinSer/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(a.f(e).Min(b.f(e))) })
			add(fmt.Sprintf("MaxSer/%s/%s", a.name, b.name), func(e *BarEnv) []*Series { return outs(a.f(e).Max(b.f(e))) })
		}
	}
	// ValueWhen / BarsSince with different conds and sources
	for ci, cs0 := range isoSources() {
		for si, ss0 := range isoSources() {
			ci, si, cs0, ss0 := ci, si, cs0, ss0
			_ = ci
			_ = si
			for _, occ := range []int{0, 1, 2} {
				occ := occ
				add(fmt.Sprintf("ValueWhen/%s/%s/%d", cs0.name, ss0.name, occ), func(e *BarEnv) []*Series {
					cond := cs0.f(e).Sub(cs0.f(e).Back(1)) // change series, positive when rising
					return outs(ValueWhen(cond, ss0.f(e), occ))
				})
			}
		}
		cs0 := cs0
		add("BarsSince/"+cs0.name, func(e *BarEnv) []*Series { return outs(BarsSince(cs0.f(e).Sub(cs0.f(e).Back(1)))) })
	}

	// scalar-const arithmetic
	for _, src := range isoSources() {
		src := src
		for _, c := range []float64{0.11, 0.14, 1, 2, 10, 25, 1e-9, 1.0000000001} {
			c := c
			add(fmt.Sprintf("AddC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Add(c)) })
			add(fmt.Sprintf("SubC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Sub(c)) })
			add(fmt.Sprintf("MulC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Mul(c)) })
			add(fmt.Sprintf("DivC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Div(c)) })
			add(fmt.Sprintf("MinC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Min(c + 100)) })
			add(fmt.Sprintf("MaxC/%s/%v", src.name, c), func(e *BarEnv) []*Series { return outs(src.f(e).Max(c + 100)) })
		}
		// int vs float constant with same numeric value must agree, int path included
		add("AddInt/"+src.name, func(e *BarEnv) []*Series { return outs(src.f(e).Add(2)) })
		add("AddF32/"+src.name, func(e *BarEnv) []*Series { return outs(src.f(e).Add(float32(2.5))) })
	}

	// ---- HLC family ----
	for _, o := range isoOHLC() {
		o := o
		for _, p := range periods {
			p := p
			add(fmt.Sprintf("ATR/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(ATR(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("NATR/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(NATR(o.h(e), o.l(e), o.c(e), p)) })
		}
		for _, p := range smallPeriods {
			p := p
			add(fmt.Sprintf("Stoch/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Stoch(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("STOCH/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(STOCH(o.c(e), o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("WillRHL/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(WillRHL(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("WilliamsPercent/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(WilliamsPercent(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("Donchian/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Donchian(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("DonchianPBand/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(DonchianPBand(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("Aroon/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Aroon(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("AroonOsc/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(AroonOsc(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("Fisher/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Fisher(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("FisherTransform/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(FisherTransform(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("DX/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(DX(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("WilderDX/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(WilderDX(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("PluMinDI/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(PluMinDI(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("PluMinDM/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(PluMinDM(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("Vortex/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Vortex(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("SSL/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(SSLChannel(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("ElderRay/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(ElderRay(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("CHOPHLC/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(CHOPHLC(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("Squeeze/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Squeeze(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("ParkinsonVol/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(ParkinsonVol(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("GarmanKlass/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(GarmanKlassVol(o.o(e), o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("YangZhang/%s/%d", o.name, p+1), func(e *BarEnv) []*Series { return outs(YangZhangVol(o.o(e), o.h(e), o.l(e), o.c(e), p+1)) })
			add(fmt.Sprintf("DV2/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(DV2(o.h(e), o.l(e), o.c(e), p, 3)) })
			add(fmt.Sprintf("DV2b/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(DV2(o.h(e), o.l(e), o.c(e), 5, p)) })
			add(fmt.Sprintf("ADX/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(ADX(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("DMI/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(DMI(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("Fractals/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(Fractals(o.h(e), o.l(e), p)) })
			add(fmt.Sprintf("StochF/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(StochF(o.h(e), o.l(e), o.c(e), p)) })
			add(fmt.Sprintf("STOCHFd/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(STOCHF(o.c(e), o.h(e), o.l(e), 5, p)) })
			add(fmt.Sprintf("AO/%s/%d", o.name, p), func(e *BarEnv) []*Series { return outs(AO(o.h(e), o.l(e), p, p+5)) })
		}
		for _, sm := range [][2]int{{14, 3}, {14, 4}, {14, 2}, {15, 3}, {14, 13}, {114, 3}} {
			sm := sm
			add(fmt.Sprintf("ADXsm/%s/%v", o.name, sm), func(e *BarEnv) []*Series { return outs(ADX(o.h(e), o.l(e), o.c(e), sm[0], sm[1])) })
			add(fmt.Sprintf("DMIsm/%s/%v", o.name, sm), func(e *BarEnv) []*Series { return outs(DMI(o.h(e), o.l(e), o.c(e), sm[0], sm[1])) })
			add(fmt.Sprintf("StochFsm/%s/%v", o.name, sm), func(e *BarEnv) []*Series { return outs(StochF(o.h(e), o.l(e), o.c(e), sm[0], sm[1])) })
			for m := 0; m < 3; m++ {
				m := m
				add(fmt.Sprintf("ADXBy/%s/%v/%d", o.name, sm, m), func(e *BarEnv) []*Series { return outs(ADXBy(o.h(e), o.l(e), o.c(e), sm[0], sm[1], m)) })
			}
		}
		add("TR/"+o.name, func(e *BarEnv) []*Series { return outs(TR(o.h(e), o.l(e), o.c(e))) })
		add("HLC3/"+o.name, func(e *BarEnv) []*Series { return outs(HLC3(o.h(e), o.l(e), o.c(e))) })
		add("HLCC4/"+o.name, func(e *BarEnv) []*Series { return outs(HLCC4(o.h(e), o.l(e), o.c(e))) })
		add("OHLC4/"+o.name, func(e *BarEnv) []*Series { return outs(OHLC4(o.o(e), o.h(e), o.l(e), o.c(e))) })
		add("CCIhlc/"+o.name, func(e *BarEnv) []*Series { return outs(CCI(o.h(e), o.l(e), o.c(e), 10)) })
		add("CCIhlc14/"+o.name, func(e *BarEnv) []*Series { return outs(CCI(o.h(e), o.l(e), o.c(e), 14)) })
		for _, s := range [][3]int{{7, 14, 28}, {7, 14, 29}, {7, 15, 28}, {8, 14, 28}, {7, 14, 128}, {7, 114, 28}, {1007, 14, 28}} {
			s := s
			add(fmt.Sprintf("ULTOSC/%s/%v", o.name, s), func(e *BarEnv) []*Series { return outs(ULTOSC(o.h(e), o.l(e), o.c(e), s[0], s[1], s[2])) })
		}
		for _, a := range [][3]int{{5, 3, 3}, {5, 3, 4}, {5, 4, 3}, {6, 3, 3}, {5, 3, 103}, {5, 103, 3}} {
			a := a
			add(fmt.Sprintf("KDJ/%s/%v", o.name, a), func(e *BarEnv) []*Series { return outs(KDJ(o.h(e), o.l(e), o.c(e), a[0], a[1], a[2])) })
			for _, by := range []string{"rma", "sma"} {
				by := by
				add(fmt.Sprintf("KDJBy/%s/%v/%s", o.name, a, by), func(e *BarEnv) []*Series { return outs(KDJBy(o.h(e), o.l(e), o.c(e), a[0], a[1], a[2], by)) })
			}
		}
		for _, a := range [][2]int{{6, 3}, {6, 4}, {7, 3}, {13, 8}, {13, 9}} {
			a := a
			add(fmt.Sprintf("AOpair/%s/%v", o.name, a), func(e *BarEnv) []*Series { return outs(AO(o.h(e), o.l(e), a[0], a[1])) })
		}
		// float-multiplier families
		type hlcMul struct {
			n string
			f func(o ohlcSel, e *BarEnv, p int, m float64) []*Series
		}
		for _, hm := range []hlcMul{
			{"Keltner", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(KeltnerChannel(o.h(e), o.l(e), o.c(e), p, m))
			}},
			{"KeltnerW", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(KeltnerWBand(o.h(e), o.l(e), o.c(e), p, m))
			}},
			{"PMAX", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(PMAX(o.h(e), o.l(e), o.c(e), p, m))
			}},
			{"Chandelier", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(ChandelierExit(o.h(e), o.l(e), o.c(e), p, m))
			}},
			{"Supertrend", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(Supertrend(o.h(e), o.l(e), o.c(e), p, m))
			}},
			{"SupertrendDir", func(o ohlcSel, e *BarEnv, p int, m float64) []*Series {
				return outs(SupertrendDir(o.h(e), o.l(e), o.c(e), p, m))
			}},
		} {
			hm := hm
			for _, p := range []int{5, 6, 10, 100} {
				for _, m := range []float64{1.0, 1.0000001, 1.5, 2, 3, 0.5} {
					p, m := p, m
					add(fmt.Sprintf("%s/%s/%d/%v", hm.n, o.name, p, m), func(e *BarEnv) []*Series { return hm.f(o, e, p, m) })
				}
			}
		}
		for _, a := range [][2]float64{{0.02, 0.2}, {0.02, 0.21}, {0.021, 0.2}, {0.2, 0.02}, {0.01, 0.1}, {0.1, 0.01}} {
			a := a
			add(fmt.Sprintf("SARhl/%s/%v", o.name, a), func(e *BarEnv) []*Series { return outs(SAR(o.h(e), o.l(e), a[0], a[1])) })
		}
		for _, r := range []float64{1, 2, 3, 1.0000001} {
			r := r
			add(fmt.Sprintf("UTBot/%s/%v", o.name, r), func(e *BarEnv) []*Series { return outs(UTBot(o.c(e), ATR(o.h(e), o.l(e), o.c(e), 5), r)) })
			add(fmt.Sprintf("UTBot10/%s/%v", o.name, r), func(e *BarEnv) []*Series { return outs(UTBot(o.c(e), ATR(o.h(e), o.l(e), o.c(e), 10), r)) })
		}
		for _, a := range [][3]int{{9, 26, 52}, {9, 26, 53}, {9, 27, 52}, {10, 26, 52}, {9, 26, 152}, {9, 126, 52}} {
			a := a
			add(fmt.Sprintf("Ichimoku/%s/%v", o.name, a), func(e *BarEnv) []*Series { return outs(Ichimoku(o.h(e), o.l(e), o.c(e), a[0], a[1], a[2])) })
		}
		for _, a := range []struct {
			bl int
			bm float64
			kl int
			km float64
		}{{20, 2, 20, 1.5}, {20, 2, 20, 1.6}, {20, 2.1, 20, 1.5}, {20, 2, 21, 1.5}, {21, 2, 20, 1.5}} {
			a := a
			add(fmt.Sprintf("SqzMom/%s/%v", o.name, a), func(e *BarEnv) []*Series {
				return outs(SqueezeMomentum(o.h(e), o.l(e), o.c(e), a.bl, a.bm, a.kl, a.km))
			})
		}
		for _, a := range [][3]int{{9, 3, 3}, {9, 3, 4}, {9, 4, 3}, {10, 3, 3}, {12, 3, 3}} {
			a := a
			add(fmt.Sprintf("WaveTrend/%s/%v", o.name, a), func(e *BarEnv) []*Series { return outs(WaveTrend(o.h(e), o.l(e), o.c(e), a[0], a[1], a[2])) })
		}
		// candle patterns
		for pn, f := range map[string]func(o, h, l, c *Series) *Series{
			"3INSIDE": CDL3INSIDE, "3LINESTRIKE": CDL3LINESTRIKE, "3OUTSIDE": CDL3OUTSIDE, "DRAGONFLY": CDLDRAGONFLYDOJI,
			"ENGULFING": CDLENGULFING, "GRAVESTONE": CDLGRAVESTONEDOJI, "HAMMER": CDLHAMMER, "HANGING": CDLHANGINGMAN,
			"MORNING": CDLMORNINGSTAR, "SHOOTING": CDLSHOOTINGSTAR, "DOJI": CDLDOJI, "MARUBOZU": CDLMARUBOZU,
			"HARAMI": CDLHARAMI, "EVENING": CDLEVENINGSTAR, "3WHITE": CDL3WHITESOLDIERS, "3BLACK": CDL3BLACKCROWS,
			"PIERCING": CDLPIERCING, "DARKCLOUD": CDLDARKCLOUDCOVER,
		} {
			pn, f := pn, f
			add(fmt.Sprintf("CDL%s/%s", pn, o.name), func(e *BarEnv) []*Series { return outs(f(o.o(e), o.h(e), o.l(e), o.c(e))) })
		}
		// volume-needing HLCV
		for _, v := range isoVolumes() {
			v := v
			for _, p := range smallPeriods {
				p := p
				add(fmt.Sprintf("CMFHLCV/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series { return outs(CMFHLCV(o.h(e), o.l(e), o.c(e), v.f(e), p)) })
				add(fmt.Sprintf("MFIHLCV/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series { return outs(MFIHLCV(o.h(e), o.l(e), o.c(e), v.f(e), p)) })
				add(fmt.Sprintf("VWMA/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series { return outs(VWMA(o.c(e), v.f(e), p)) })
				add(fmt.Sprintf("EFICV/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series { return outs(EFICV(o.c(e), v.f(e), p)) })
				add(fmt.Sprintf("VPCI/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series { return outs(VPCI(o.c(e), v.f(e), p)) })
				add(fmt.Sprintf("RVP/%s/%s/%d", o.name, v.name, p), func(e *BarEnv) []*Series {
					return outs(RollingVolumeProfile(o.h(e), o.l(e), o.c(e), v.f(e), p+5, 6, 0.7))
				})
			}
			add("ADLHLCV/"+o.name+"/"+v.name, func(e *BarEnv) []*Series { return outs(ADLHLCV(o.h(e), o.l(e), o.c(e), v.f(e))) })
			add("OBV/"+o.name+"/"+v.name, func(e *BarEnv) []*Series { return outs(OBV(o.c(e), v.f(e))) })
			add("VWAP2/"+o.name+"/"+v.name, func(e *BarEnv) []*Series { return outs(VWAP(o.c(e), v.f(e))) })
			add("VWAP4/"+o.name+"/"+v.name, func(e *BarEnv) []*Series { return outs(VWAP(o.h(e), o.l(e), o.c(e), v.f(e))) })
			for _, sl := range [][2]int{{3, 10}, {3, 11}, {4, 10}, {13, 10}, {3, 110}} {
				sl := sl
				add(fmt.Sprintf("StdVPCI/%s/%s/%v", o.name, v.name, sl), func(e *BarEnv) []*Series { return outs(StandardVPCI(o.c(e), v.f(e), sl[0], sl[1])) })
			}
		}
		for pi, p := range []int{5, 6} {
			for _, nb := range []int{4, 5, 6} {
				for _, va := range []float64{0.5, 0.7, 0.70001} {
					p, nb, va, pi := p, nb, va, pi
					_ = pi
					add(fmt.Sprintf("RVPparam/%s/%d/%d/%v", o.name, p, nb, va), func(e *BarEnv) []*Series {
						return outs(RollingVolumeProfile(o.h(e), o.l(e), o.c(e), e.Volume, p, nb, va))
					})
				}
			}
		}
		for _, lk := range [][4]int{{20, 3, 4, 1}, {20, 3, 4, 2}, {20, 3, 5, 1}, {20, 4, 4, 1}, {21, 3, 4, 1}} {
			lk := lk
			add(fmt.Sprintf("LorentzianKNN/%s/%v", o.name, lk), func(e *BarEnv) []*Series {
				return outs(LorentzianKNN(o.c(e), RSI(o.c(e), 5), CCI(o.c(e), 5), ATR(o.h(e), o.l(e), o.c(e), 5), ROC(o.c(e), 3), lk[0], lk[1], lk[2], lk[3]))
			})
		}
	}

	// ---- BarEnv-wide indicators (parameters only) ----
	for _, p := range periods {
		p := p
		add(fmt.Sprintf("WillR/%d", p), func(e *BarEnv) []*Series { return outs(WillR(e, p)) })
		add(fmt.Sprintf("CHOP/%d", p), func(e *BarEnv) []*Series { return outs(CHOP(e, p)) })
		add(fmt.Sprintf("CMF/%d", p), func(e *BarEnv) []*Series { return outs(CMF(e, p)) })
		add(fmt.Sprintf("EFI/%d", p), func(e *BarEnv) []*Series { return outs(EFI(e, p)) })
		add(fmt.Sprintf("MFI/%d", p), func(e *BarEnv) []*Series { return outs(MFI(e, p)) })
		add(fmt.Sprintf("EnvRollingCVD/%d", p), func(e *BarEnv) []*Series { return outs(EnvRollingCVD(e, p)) })
		add(fmt.Sprintf("EnvTakerBuyRatio/%d", p), func(e *BarEnv) []*Series { return outs(EnvTakerBuyRatio(e, p)) })
		add(fmt.Sprintf("EnvAvgTradeQuote/%d", p), func(e *BarEnv) []*Series { return outs(EnvAvgTradeQuote(e, p)) })
		add(fmt.Sprintf("EnvAvgTradeSize/%d", p), func(e *BarEnv) []*Series { return outs(EnvAvgTradeSize(e, p)) })
		add(fmt.Sprintf("RollingCVD/%d", p), func(e *BarEnv) []*Series { return outs(RollingCVD(e.Volume, e.BuyVolume, p)) })
		add(fmt.Sprintf("TakerBuyRatio/%d", p), func(e *BarEnv) []*Series { return outs(TakerBuyRatio(e.Volume, e.BuyVolume, p)) })
		add(fmt.Sprintf("AvgTradeQuote/%d", p), func(e *BarEnv) []*Series { return outs(AvgTradeQuote(e.Quote, e.TradeNum, p)) })
		add(fmt.Sprintf("AvgTradeSize/%d", p), func(e *BarEnv) []*Series { return outs(AvgTradeSize(e.Volume, e.TradeNum, p)) })
	}
	for _, fs := range [][2]int{{3, 10}, {3, 11}, {4, 10}, {13, 10}, {3, 110}, {103, 110}, {4, 9}} {
		fs := fs
		add(fmt.Sprintf("ADOSC/%v", fs), func(e *BarEnv) []*Series { return outs(ADOSC(e, fs[0], fs[1])) })
		add(fmt.Sprintf("ChaikinOsc/%v", fs), func(e *BarEnv) []*Series { return outs(ChaikinOsc(e, fs[0], fs[1])) })
	}
	add("ADL", func(e *BarEnv) []*Series { return outs(ADL(e)) })
	add("AvgPrice", func(e *BarEnv) []*Series { return outs(AvgPrice(e)) })
	add("HeikinAshi", func(e *BarEnv) []*Series { return outs(HeikinAshi(e)) })
	add("VolumeDelta", func(e *BarEnv) []*Series { return outs(EnvVolumeDelta(e)) })
	add("CVD", func(e *BarEnv) []*Series { return outs(EnvCVD(e)) })
	add("WeeklyVWAP", func(e *BarEnv) []*Series { return outs(WeeklyVWAP(e)) })
	add("VolumeDelta2", func(e *BarEnv) []*Series { return outs(VolumeDelta(e.Volume, e.BuyVolume)) })
	add("VolumeDelta3", func(e *BarEnv) []*Series { return outs(VolumeDelta(e.Volume, e.Volume.Sub(e.BuyVolume))) })
	add("CVD2", func(e *BarEnv) []*Series { return outs(CVD(e.Volume, e.Volume.Sub(e.BuyVolume))) })
	for _, a := range []int{0, 60, 61, 120, 480, 1200} {
		a := a
		add(fmt.Sprintf("SessionCVD/%d", a), func(e *BarEnv) []*Series { return outs(SessionCVD(e, a)) })
		add(fmt.Sprintf("SessionVWAP/%d", a), func(e *BarEnv) []*Series { return outs(SessionVWAP(e, a)) })
		for _, m := range []string{"classic", "fibonacci", "camarilla", "woodie"} {
			m := m
			add(fmt.Sprintf("DailyPivot/%d/%s", a, m), func(e *BarEnv) []*Series { return outs(DailyPivotPoints(e, m, a)) })
		}
		for _, m := range []float64{1, 1.5, 2, 2.0000001} {
			m := m
			add(fmt.Sprintf("SessionVWAPBands/%d/%v", a, m), func(e *BarEnv) []*Series { return outs(SessionVWAPBands(e, a, m)) })
		}
	}
	for _, p := range []int{2, 3, 10} {
		p := p
		add(fmt.Sprintf("WillR/small/%d", p), func(e *BarEnv) []*Series { return outs(WillR(e, p)) })
	}
	return cs
}

func isoBars(n int, seed int64) [][9]float64 {
	r := rand.New(rand.NewSource(seed))
	bars := make([][9]float64, n)
	px := 100.0
	// 1h bars so that session / daily anchored indicators roll over
	for i := 0; i < n; i++ {
		o := px
		c := o + r.NormFloat64()*1.2
		h := math.Max(o, c) + r.Float64()*1.5
		l := math.Min(o, c) - r.Float64()*1.5
		vol := 50 + r.Float64()*100
		buy := vol * r.Float64()
		bars[i] = [9]float64{float64(int64(i+1) * 3600000), o, h, l, c, vol, vol * c, buy, float64(5 + r.Intn(50))}
		px = c
	}
	return bars
}

func isoFeed(e *BarEnv, b [9]float64) {
	_ = e.OnBar(int64(b[0]), b[1], b[2], b[3], b[4], b[5], b[6], b[7], int64(b[8]))
}

func isoVals(ss []*Series) []float64 {
	var out []float64
	for _, s := range ss {
		if s == nil {
			out = append(out, math.NaN())
			continue
		}
		out = append(out, s.Get(0))
	}
	return out
}

func isoSame(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return a == b
	}
	return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(a))
}

func TestStatefulCacheIsolationSharedVsAlone(t *testing.T) {
	cases := buildIsoCases()
	bars := isoBars(260, 7)
	t.Logf("%d isolation cases", len(cases))

	// baseline: each case alone in a fresh env.
	base := make([][][]float64, len(cases)) // case -> bar -> outputs
	for ci, c := range cases {
		e, err := NewBarEnv("test", "spot", "BTC/USDT", "1h")
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range bars {
			isoFeed(e, b)
			base[ci] = append(base[ci], isoVals(c.fn(e)))
		}
	}

	bad := map[string]bool{}
	report := func(mode string, ci, bi int, got, want []float64) {
		if bad[cases[ci].name] {
			return
		}
		bad[cases[ci].name] = true
		t.Errorf("[%s] %s diverged from isolated baseline at bar %d: shared=%v alone=%v", mode, cases[ci].name, bi, got, want)
	}
	check := func(mode string, order []int, twice bool) {
		e, err := NewBarEnv("test", "spot", "BTC/USDT", "1h")
		if err != nil {
			t.Fatal(err)
		}
		for bi, b := range bars {
			isoFeed(e, b)
			for _, ci := range order {
				got := isoVals(cases[ci].fn(e))
				if twice {
					got2 := isoVals(cases[ci].fn(e))
					for k := range got {
						if !isoSame(got[k], got2[k]) {
							report(mode+"/repeat", ci, bi, got2, got)
						}
					}
				}
				want := base[ci][bi]
				for k := range want {
					if !isoSame(got[k], want[k]) {
						report(mode, ci, bi, got, want)
						break
					}
				}
			}
		}
	}
	fwd := make([]int, len(cases))
	rev := make([]int, len(cases))
	for i := range cases {
		fwd[i] = i
		rev[i] = len(cases) - 1 - i
	}
	shuf := rand.New(rand.NewSource(3)).Perm(len(cases))
	check("forward", fwd, true)
	check("reverse", rev, false)
	check("shuffled", shuf, false)
}

// pkey must not collide for structured inputs (large series IDs, float grids,
// small ints) -- the XOR/rotate folding it used before did.
func TestPkeyNoStructuredCollisions(t *testing.T) {
	seen := map[int][]uint64{}
	put := func(vals ...uint64) {
		t.Helper()
		k := pkey(vals...)
		if prev, ok := seen[k]; ok {
			t.Fatalf("pkey collision: %v vs %v -> %d", prev, vals, k)
		}
		seen[k] = append([]uint64(nil), vals...)
	}
	// 2 floats (MAMA-style), 3 values (ALMA-style), 4 IDs beyond 16 bits.
	fl := []float64{0, 0.05, 0.1, 0.2, 0.25, 0.5, 0.85, 1, 1.5, 2, 3, 4, 6, 10, -1, -0.5}
	for _, a := range fl {
		for _, b := range fl {
			put(fkey(a), fkey(b))
			for _, p := range []int{3, 5, 9, 20, 100} {
				put(ikey(p), fkey(a), fkey(b))
			}
		}
	}
	seen = map[int][]uint64{}
	for a := 70000; a < 70012; a++ {
		for b := 70000; b < 70012; b++ {
			for c := 70000; c < 70012; c++ {
				for _, p := range []int{3, 14, 200} {
					put(ikey(a), ikey(b), ikey(c), ikey(p))
				}
			}
		}
	}
	seen = map[int][]uint64{}
	for a := 0; a < 40; a++ {
		for b := 0; b < 40; b++ {
			for c := 0; c < 40; c++ {
				put(ikey(a), ikey(b), ikey(c))
			}
		}
	}
	// arity matters (call sites never mix arities for one cache name, except VWAP's 2/4)
	if pkey(1, 2) == pkey(1, 2, 0) || pkey(5, 0) == pkey(1, 2, 3, 1) {
		t.Fatal("pkey arity collision")
	}
}
