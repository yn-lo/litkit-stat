package stats

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

// 固定参考值由 SciPy 1.13.0 ks_2samp(method="exact")、ttest_ind(equal_var=False) 独立取得。
func TestOracleKS(t *testing.T) {
	cases := []struct {
		x, y []float64
		d, p float64
	}{
		{[]float64{0, 2, 4, 6, 8, 10, 12, 14, 16}, []float64{9, 11, 13, 15, 17, 19, 21, 23, 25}, 5.0 / 9, 0.12587412587412586},
		{[]float64{3, 1, 2}, []float64{6, 4, 5, 7}, 1, 0.05714285714285715},
	}
	for _, n := range []int{85, 86, 100} {
		x := make([]float64, n)
		for i := range x {
			x[i] = float64(i)
		}
		r, err := TwoSampleKS(x, x)
		if err != nil || r.Statistic != 0 || r.P != 1 {
			t.Errorf("n=%d: %+v %v", n, r, err)
		}
	}
	for _, c := range cases {
		x, y := slices.Clone(c.x), slices.Clone(c.y)
		r, err := TwoSampleKS(x, y)
		if err != nil || !almostEq(r.P, c.p, 1e-12) || !almostEq(r.Statistic, c.d, 1e-12) || !slices.Equal(x, c.x) || !slices.Equal(y, c.y) {
			t.Errorf("KS: %+v %v", r, err)
		}
	}
}

func TestOracleAnalyzeWelch(t *testing.T) {
	y := make([]float64, 21)
	for i := range y {
		y[i] = float64(i-10) / 10
	}
	r, err := Analyze([]float64{-5, 0, 5, 10, 15}, y)
	if err != nil || r.Test != "Welch t-test" || !almostEq(r.P, 0.230283456012263, 1e-10) || len(r.Checks) != 2 || !strings.Contains(r.Checks[0].Name, "Shapiro") {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRejectInvalidCounts(t *testing.T) {
	for _, table := range [][][]int{{{-1, 6}, {6, 4}}, {{0, 0}, {0, 0}}, {{1, 0}, {2, 0}}} {
		for _, fn := range []func([][]int) (Result, error){ChiSquareTest, FisherExact} {
			if _, err := fn(table); !errors.Is(err, ErrTableShape) {
				t.Errorf("%v: %v", table, err)
			}
		}
	}
}

func TestDegenerateResults(t *testing.T) {
	for name, fn := range map[string]func() (Result, error){
		"pearson":  func() (Result, error) { return Pearson([]float64{1, 2}, []float64{2, 3}) },
		"wilcoxon": func() (Result, error) { return WilcoxonSignedRank(bigbend, bigbend) },
		"anova":    func() (Result, error) { return OneWayANOVA([]float64{1, 1}, []float64{2, 2}) },
		"zero":     func() (Result, error) { return OneWayANOVA([]float64{1, 1}, []float64{1, 1}) },
		"nan":      func() (Result, error) { return MannWhitneyUTest([]float64{math.NaN(), 1}, drugB) },
		"inf":      func() (Result, error) { return TwoSampleKS([]float64{1, math.Inf(1)}, drugB) },
	} {
		t.Run(name, func(t *testing.T) {
			if r, err := fn(); err == nil {
				t.Errorf("expected input error, got %+v", r)
			}
		})
	}
	for _, fn := range []func([]float64, []float64) (Result, error){Pearson, Spearman} {
		r, err := fn([]float64{1, 2, 3}, []float64{1, 3, 2})
		if err != nil || r.CI != nil || r.P <= 0 {
			t.Errorf("n=3: %+v %v", r, err)
		}
		if _, err = json.Marshal(r); err != nil {
			t.Error(err)
		}
	}
}
