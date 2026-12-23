package stats

import (
	"errors"

	"testing"
)

// SciPy 1.13.0 shapiro 双源参考；极小 p 另用相对容差。
func TestOracleShapiroWilk(t *testing.T) {
	for _, c := range []struct {
		x    []float64
		w, p float64
	}{
		{[]float64{1, 2, 3}, 1, 1},
		{[]float64{1, 2, 3, 4, 5}, 0.986762155211559, 0.9671739349728582},
		{bigbend, 0.9924460725576391, 0.9994098690194112},
		{[]float64{2.72, 7.39, 20.09, 54.6, 148.4, 403.4, 1096.6, 2981, 8103, 22026}, 0.5874360835263345, 3.918792326665804e-05},
	} {
		r, err := ShapiroWilk(c.x)
		if err != nil || !almostEq(r.P, c.p, c.p*1e-6) || !almostEq(r.Statistic, c.w, 1e-7) {
			t.Errorf("n=%d: %+v %v", len(c.x), r, err)
		}
	}
}

func TestNormalityErrors(t *testing.T) {
	if _, err := Lilliefors(bigbend); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Lilliefors: %v", err)
	}
	if _, err := ShapiroWilk([]float64{1, 2}); !errors.Is(err, ErrTooSmall) {
		t.Error(err)
	}
	if _, err := ShapiroWilk([]float64{1, 1, 1}); !errors.Is(err, ErrZeroVariance) {
		t.Error(err)
	}
	if _, err := ShapiroWilk(make([]float64, 5001)); err == nil {
		t.Error("n>5000")
	}
}

func TestTwoSampleKSCompleteSeparation(t *testing.T) {
	// x 全部小于 y（D=1）：双侧精确 p = 2/C(10,5) = 2/252，与 R ks.test 一致。
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{6, 7, 8, 9, 10}
	r, err := TwoSampleKS(x, y)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 1, 1e-9) {
		t.Errorf("Statistic = %v, want 1", r.Statistic)
	}
	if !almostEq(r.P, 2.0/252, 1e-9) {
		t.Errorf("P = %v, want 2/252", r.P)
	}
}

func TestTwoSampleKSIdenticalSamples(t *testing.T) {
	// 同一分布（完全相同）：D=0，p=1（检验无区分能力）。
	x := []float64{3.1, 4.2, 5.0, 6.7, 8.8, 9.9}
	r, err := TwoSampleKS(x, x)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 0, 1e-9) {
		t.Errorf("Statistic = %v, want 0", r.Statistic)
	}
	if !almostEq(r.P, 1, 1e-9) {
		t.Errorf("P = %v, want 1", r.P)
	}
}
