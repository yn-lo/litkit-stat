package stats

import (
	"math"
	"testing"
)

// almostEq 断言 |a-b| <= tol。
func almostEq(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// 教科书已知数据（统计系教材附录 / R 标准输出，见
// pages.stat.wisc.edu/~yandell/st571/R/append10.pdf 与 R 文档）。
// 期望值由独立公式重算并与发表值交叉核对（容差内一致）。

var (
	// 1) 独立 t（等方差）：R t.test(bigbend, boxcanyon, var.equal=TRUE)
	//    → t=-3.0933, df=38, p=0.003701
	bigbend   = []float64{6.2, 6.6, 7.1, 7.4, 7.6, 7.9, 8, 8.3, 8.4, 8.5, 8.6, 8.8, 8.8, 9.1, 9.2, 9.4, 9.4, 9.7, 9.9, 10.2, 10.4, 10.8, 11.3, 11.9}
	boxcanyon = []float64{8.1, 8.8, 9, 9.5, 9.5, 9.8, 9.9, 10.3, 10.4, 10.6, 10.7, 10.9, 10.9, 11.1, 11.4, 12}

	// 2) Welch：R t.test(compostA, compostB) → t=-4.6659, df=11.214, p=0.0006528
	compostA = []float64{24, 25, 26, 26, 27, 28, 28, 30, 33}
	compostB = []float64{22, 32, 37, 40, 44, 47, 49, 51, 52, 56, 67}

	// 3) 配对 t：R t.test(backcross, inbred, paired=TRUE) → t=2.951, df=6, p=0.02558
	backcross = []float64{209, 193, 223, 212, 238, 211, 228}
	inbred    = []float64{202, 182, 221, 197, 233, 214, 218}

	// 4) 单样本 t：R t.test(海龟体重, mu=310) → t=-1.5848, df=12, p=0.139
	turtles = []float64{300, 315, 320, 311, 314, 309, 300, 308, 305, 303, 305, 301, 303}

	// 5) Mann-Whitney：R wilcox.test(drugA, drugB) → W=14, p=0.07143
	drugA = []float64{14, 11, 37, 17, 21}
	drugB = []float64{8, 13, 9}

	// 6) 配对 Wilcoxon 符号秩：R wilcox.test(x, y, paired=TRUE) 文档例
	//    → V=40, p=0.03906
	wilcoxX = []float64{1.83, 0.50, 1.62, 2.48, 1.68, 1.88, 1.55, 3.06, 1.30}
	wilcoxY = []float64{0.878, 0.647, 0.598, 2.05, 1.06, 1.29, 1.06, 3.14, 1.29}
)

func TestIndependentTTest(t *testing.T) {
	r, err := IndependentTTest(bigbend, boxcanyon)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, -3.0932989351, 1e-6) {
		t.Errorf("Statistic = %v, want -3.093299", r.Statistic)
	}
	if !almostEq(r.DoF, 38, 1e-9) {
		t.Errorf("DoF = %v, want 38", r.DoF)
	}
	if !almostEq(r.P, 0.0037014357, 1e-6) {
		t.Errorf("P = %v, want 0.0037014", r.P)
	}
	if r.Test == "" {
		t.Error("Test 名缺失")
	}
	if r.Note == "" {
		t.Error("Note（算源归属）缺失")
	}
}

func TestIndependentTTestError(t *testing.T) {
	if _, err := IndependentTTest([]float64{1}, []float64{1, 2}); err == nil {
		t.Error("样本量不足应报错")
	}
	if _, err := IndependentTTest([]float64{1, 1, 1}, []float64{2, 2, 2}); err == nil {
		t.Error("方差为零应报错")
	}
}

func TestWelchTTest(t *testing.T) {
	r, err := WelchTTest(compostA, compostB)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, -4.6659053199, 1e-6) {
		t.Errorf("Statistic = %v, want -4.665905", r.Statistic)
	}
	if !almostEq(r.DoF, 11.213525, 1e-4) {
		t.Errorf("DoF = %v, want 11.2135", r.DoF)
	}
	if !almostEq(r.P, 0.0006528040, 1e-6) {
		t.Errorf("P = %v, want 0.0006528", r.P)
	}
}

func TestPairedTTest(t *testing.T) {
	r, err := PairedTTest(backcross, inbred)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 2.9509792579, 1e-6) {
		t.Errorf("Statistic = %v, want 2.950979", r.Statistic)
	}
	if !almostEq(r.DoF, 6, 1e-9) {
		t.Errorf("DoF = %v, want 6", r.DoF)
	}
	if !almostEq(r.P, 0.0255804395, 1e-6) {
		t.Errorf("P = %v, want 0.0255804", r.P)
	}
}

func TestPairedTTestError(t *testing.T) {
	if _, err := PairedTTest([]float64{1, 2, 3}, []float64{1, 2}); err == nil {
		t.Error("成对样本长度不一致应报错")
	}
}

func TestOneSampleTTest(t *testing.T) {
	r, err := OneSampleTTest(turtles, 310)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, -1.5848116314, 1e-6) {
		t.Errorf("Statistic = %v, want -1.584812", r.Statistic)
	}
	if !almostEq(r.DoF, 12, 1e-9) {
		t.Errorf("DoF = %v, want 12", r.DoF)
	}
	if !almostEq(r.P, 0.1389944275, 1e-6) {
		t.Errorf("P = %v, want 0.1389944", r.P)
	}
}

func TestMannWhitney(t *testing.T) {
	// 小样本精确（R wilcox.test 文档例同源）
	r, err := MannWhitneyUTest(drugA, drugB)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 14, 1e-9) {
		t.Errorf("Statistic = %v, want 14", r.Statistic)
	}
	if !almostEq(r.P, 0.0714286, 1e-4) {
		t.Errorf("P = %v, want ≈0.07143", r.P)
	}

	// 大样本正态近似（R 对拍算例，go-moremath 回归值）
	l1 := make([]float64, 500)
	for i := range l1 {
		l1[i] = float64(i * 2)
	}
	l2 := make([]float64, 600)
	for i := range l2 {
		l2[i] = float64(i*2 - 41)
	}
	r2, err := MannWhitneyUTest(l1, l2)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.Statistic, 135250, 1e-6) {
		t.Errorf("Statistic = %v, want 135250", r2.Statistic)
	}
	if !almostEq(r2.P, 0.0049335361, 1e-4) {
		t.Errorf("P = %v, want 0.0049335", r2.P)
	}

	// 两样本取值完全相等 → p=1 而非报错
	r3, err := MannWhitneyUTest([]float64{2, 2, 2}, []float64{2, 2, 2, 2})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r3.P, 1, 1e-9) {
		t.Errorf("完全相等样本 P = %v, want 1", r3.P)
	}
}

func TestWilcoxonSignedRank(t *testing.T) {
	// R wilcox.test(x, y, paired=TRUE) 文档例：V=40, p=0.03906（精确）
	r, err := WilcoxonSignedRank(wilcoxX, wilcoxY)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 40, 1e-9) {
		t.Errorf("Statistic = %v, want 40", r.Statistic)
	}
	if !almostEq(r.P, 0.0390625, 1e-5) {
		t.Errorf("P = %v, want 0.0390625", r.P)
	}
	if !almostEq(r.EffectSize, 0.7777777778, 1e-6) {
		t.Errorf("EffectSize = %v, want 0.7778（rank-biserial）", r.EffectSize)
	}
}
