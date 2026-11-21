package tav

import (
	"math"
	"testing"
)

func TestOrderflowVectorEdgeCases(t *testing.T) {
	// Empty and mismatched-length slices must not panic and must return NaNs of primary slice length.
	if len(VolumeDelta(nil, nil)) != 0 || len(CVD(nil, nil)) != 0 || len(RollingCVD(nil, nil, 3)) != 0 {
		t.Fatal("expected empty output for nil input")
	}
	v := []float64{100, 200, 300}
	short := []float64{50}
	for name, out := range map[string][]float64{
		"VolumeDelta":   VolumeDelta(v, short),
		"CVD":           CVD(v, short),
		"RollingCVD":    RollingCVD(v, short, 2),
		"SessionCVD":    SessionCVD([]int64{1}, v, v, 0),
		"TakerBuyRatio": TakerBuyRatio(v, short, 2),
		"AvgTradeQuote": AvgTradeQuote(v, short, 2),
		"AvgTradeSize":  AvgTradeSize(v, short, 2),
	} {
		if len(out) != len(v) {
			t.Fatalf("%s length = %d, want %d", name, len(out), len(v))
		}
		for i, x := range out {
			if !math.IsNaN(x) {
				t.Fatalf("%s[%d] = %v, want NaN on short secondary slice", name, i, x)
			}
		}
	}
}
