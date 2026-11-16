package banta

import (
	"fmt"
	"math"
	"testing"

	"github.com/banbox/banta/tav"
)

// This deliberately retains the original full-prefix wrapper as the oracle.
func ichimokuPrefixOracle(high, low, close *Series, conversion, base, span int) (*Series, *Series, *Series, *Series, *Series) {
	r := close.To("_ichimoku_prefix_oracle", conversion*1000000+base*1000+span)
	if !r.Cached() {
		a, b, c, d, e := tav.Ichimoku(hist(high), hist(low), hist(close), conversion, base, span)
		r.Append([]float64{last(a), last(b), last(c), last(d), last(e)})
	}
	return r, r.Cols[0], r.Cols[1], r.Cols[2], r.Cols[3]
}

func ichimokuStrictEqual(t *testing.T, got, want float64, context string) {
	t.Helper()
	if math.IsNaN(got) || math.IsNaN(want) {
		if math.IsNaN(got) && math.IsNaN(want) {
			return
		}
		t.Fatalf("%s: NaN mismatch got=%v want=%v", context, got, want)
	}
	if math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("%s: got=%v (%016x) want=%v (%016x)", context, got, math.Float64bits(got), want, math.Float64bits(want))
	}
}

func ichimokuCheck(t *testing.T, h, l, c *Series, p [3]int, label string) {
	t.Helper()
	a, b, d, e, f := ichimokuPrefixOracle(h, l, c, p[0], p[1], p[2])
	want := [5]*Series{a, b, d, e, f}
	a, b, d, e, f = Ichimoku(h, l, c, p[0], p[1], p[2])
	got := [5]*Series{a, b, d, e, f}
	lengths := [5]int{}
	for i := range got {
		ichimokuStrictEqual(t, got[i].Get(0), want[i].Get(0), fmt.Sprintf("%s periods=%v col=%d", label, p, i))
		lengths[i] = len(got[i].Data)
	}
	a, b, d, e, f = Ichimoku(h, l, c, p[0], p[1], p[2])
	again := [5]*Series{a, b, d, e, f}
	for i := range got {
		if got[i] != again[i] || len(again[i].Data) != lengths[i] {
			t.Fatalf("%s: double call changed column %d", label, i)
		}
		ichimokuStrictEqual(t, again[i].Get(0), want[i].Get(0), label)
	}
}

func TestIchimokuStreamPrefixParity(t *testing.T) {
	periods := [][3]int{{9, 26, 52}, {1, 1, 1}, {2, 3, 4}, {7, 2, 5}, {15, 16, 17}, {16, 17, 24}, {31, 32, 33}, {300, 400, 500}, {2, 2, 2}}
	for _, cache := range []int{16, 512} {
		for _, fixture := range []string{"finite", "nan", "all_nan", "inf", "zero", "extreme"} {
			t.Run(fmt.Sprintf("cache%d/%s", cache, fixture), func(t *testing.T) {
				env, _ := NewBarEnv("test", "spot", "ICH", "1m")
				env.MaxCache = cache
				for i := 0; i < 160; i++ {
					price := 100 + math.Sin(float64(i)*.41)*20 + float64(i%7)/13
					h, l, c := price+2, price-3, price
					switch fixture {
					case "nan":
						if i < 3 || i%17 == 8 {
							h = math.NaN()
						}
						if i < 3 || i%19 == 10 {
							l = math.NaN()
						}
						if i < 3 || i%23 == 7 {
							c = math.NaN()
						}
					case "all_nan":
						h, l, c = math.NaN(), math.NaN(), math.NaN()
					case "inf":
						if i%11 == 0 {
							h = math.Inf(1)
						}
						if i%13 == 0 {
							l = math.Inf(-1)
						}
						if i%17 == 0 {
							c = math.Inf(-1)
						}
						if i%29 == 0 {
							h, l = math.Inf(-1), math.Inf(1)
						}
					case "zero":
						h, l, c = 0, 0, 0
						if i%2 == 0 {
							h, l, c = math.Copysign(0, -1), math.Copysign(0, -1), math.Copysign(0, -1)
						}
					case "extreme":
						h, l, c = math.MaxFloat64, math.MaxFloat64, math.SmallestNonzeroFloat64
					}
					env.OnBar2(int64(i+1)*60000, int64(i+2)*60000, c, h, l, c, 1, 0, 0, 0)
					for _, p := range periods {
						ichimokuCheck(t, env.High, env.Low, env.Close, p, fmt.Sprintf("bar%d", i))
					}
					// Independent close inputs isolate caches; all configurations coexist.
					ichimokuCheck(t, env.High.Mul(2), env.Low.Mul(3), env.Close.Add(7), [3]int{2, 3, 5}, fmt.Sprintf("derived bar%d", i))
				}
			})
		}
	}
}

func ichimokuPanicked(run func()) (panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	run()
	return
}

func TestIchimokuStreamParameterAndLengthEdges(t *testing.T) {
	cases := [][3]int{{0, 2, 3}, {2, 0, 3}, {2, 3, 0}, {-1, 2, 3}, {2, -1, 3}, {2, 3, -1}, {0, 0, 0}, {int(^uint(0) >> 1), 2, 3}, {1, 1, 1}, {2, 3, 4}}
	for _, p := range cases {
		for _, n := range []int{0, 1, 2, 3, 4, 8} {
			for _, delta := range []int{-1, 0, 1} {
				t.Run(fmt.Sprintf("p%v/n%d/d%d", p, n, delta), func(t *testing.T) {
					env, _ := NewBarEnv("test", "spot", "edges", "1m")
					env.TimeStop = 60000
					vals := make([]float64, n)
					for i := range vals {
						vals[i] = float64(i) + 1
					}
					hlen := max(0, n+delta)
					h := env.NewSeries(make([]float64, hlen))
					l := env.NewSeries(append([]float64(nil), vals...))
					c := env.NewSeries(vals)
					wp := ichimokuPanicked(func() { ichimokuPrefixOracle(h, l, c, p[0], p[1], p[2]) })
					gp := ichimokuPanicked(func() { Ichimoku(h, l, c, p[0], p[1], p[2]) })
					if gp != wp {
						t.Fatalf("panic mismatch got=%v want=%v", gp, wp)
					}
					if !gp {
						ichimokuCheck(t, h, l, c, p, "edges")
					}
				})
			}
		}
	}
}

func TestIchimokuStreamRetainsCacheScope(t *testing.T) {
	env, _ := NewBarEnv("test", "spot", "cache", "1m")
	for i := 0; i < 12; i++ {
		env.OnBar2(int64(i+1)*60000, int64(i+2)*60000, 10, 12, 8, 10, 1, 0, 0, 0)
		ichimokuCheck(t, env.High, env.Low, env.Close, [3]int{2, 3, 5}, "first inputs")
		// Existing API keys on close and periods only: first same-bar call wins.
		ichimokuCheck(t, env.High.Add(100), env.Low.Sub(100), env.Close, [3]int{2, 3, 5}, "same close")
	}
}

var ichimokuBenchSink float64

func BenchmarkIchimokuPrefixVsStream(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		for _, prefix := range []bool{true, false} {
			name := "stream"
			if prefix {
				name = "prefix"
			}
			b.Run(fmt.Sprintf("%s/%d", name, n), func(b *testing.B) {
				b.ReportAllocs()
				for iter := 0; iter < b.N; iter++ {
					env, _ := NewBarEnv("bench", "spot", "ICH", "1m")
					env.MaxCache = n * 2
					for i := 0; i < n; i++ {
						price := 100 + float64(i%97)/13
						env.OnBar2(int64(i+1)*60000, int64(i+2)*60000, price, price+2, price-2, price, 1, 0, 0, 0)
						var r *Series
						if prefix {
							r, _, _, _, _ = ichimokuPrefixOracle(env.High, env.Low, env.Close, 9, 26, 52)
						} else {
							r, _, _, _, _ = Ichimoku(env.High, env.Low, env.Close, 9, 26, 52)
						}
						ichimokuBenchSink = r.Get(0)
					}
				}
			})
		}
	}
}
