package stats

import (
	"math"
	"testing"
)

// 独立基线见 .harness/constraints/oracle/extended.R 和 extended.py。
func TestOracleExtended(t *testing.T) {
	closeTo := func(x, y float64) {
		t.Helper()
		if math.Abs(x-y) > 1e-9 || !finite(x) {
			t.Errorf("got %.15g want %.15g", x, y)
		}
	}
	x := []float64{1, 2, 2, 3, 3, 4, 4, 5, 5, 6}
	y := []float64{2, 1, 3, 2, 4, 4, 3, 5, 4, 6}
	z := []float64{1, 2, 3, 2, 4, 3, 5, 4, 6, 5}
	for meth, want := range map[string][]float64{"holm": {.08, .04, .04, .5}, "bonferroni": {.16, .04, .04, 1}, "BH": {.05333333333333333, .02, .02, .5}} {
		got, err := AdjustPValues([]float64{.04, .01, .01, .5}, meth)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range want {
			closeTo(got[i], v)
		}
	}
	m, err := LinearModel(y, x, z)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(m.RSquared, .7061513629842181)
	closeTo(m.Terms[1].Estimate, .77743902439024426)
	closeTo(m.Terms[2].P, .93843657123747359)
	closeTo(m.Terms[1].CI[0], -.03307284364420682)
	closeTo(m.Terms[0].SE, .7728923206403567)
	s, err := ScaleAnalysis(x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(s.Alpha, .9174584323040379)
	closeTo(s.Bartlett.P, .0007569797347514179)
	closeTo(s.Bartlett.DoF, 3)
	closeTo(s.Bartlett.Statistic, 16.85495850343597)
	closeTo(math.Round(s.CI[0]*1000), 758)
	closeTo(math.Round(s.CI[1]*1000), 978)
	for _, bad := range [][]float64{x, {2, 3}, make([]float64, 10), {math.NaN()}} {
		if _, err = LinearModel(y, x, bad); err == nil {
			t.Error("需要拒绝共线或非法预测变量")
		}
		if _, err = ScaleAnalysis(x, y, bad); err == nil {
			t.Error("需要拒绝退化量表")
		}
	}
	for _, p := range [][]float64{{-1}, {1.1}, {math.NaN()}, nil} {
		if _, err = AdjustPValues(p, "holm"); err == nil {
			t.Error("非法 p")
		}
	}
}
