package stats

import (
	"errors"
	"strings"
	"testing"
)

// 正态性检验教科书已知数据。
// Lilliefors：正态样本 PASS / 对数正态 FAIL（降级路径已在 analyze_test 断言）。
// 双样本 KS：R ks.test 文档语义——完全分离小样本的精确双侧 p = 2/C(n+m, n)。

func TestLillieforsNormalSamplePasses(t *testing.T) {
	// bigbend（R t.test 文档算例）：真实数据，Lilliefors p >= 0.05 → PASS。
	r, err := Lilliefors(bigbend)
	if err != nil {
		t.Fatal(err)
	}
	if r.P < 0.05 {
		t.Errorf("正态样本应 PASS，P = %v", r.P)
	}
}

func TestLillieforsSkewedSampleFails(t *testing.T) {
	// 对数正态（e^1..e^10）：明显右偏，Lilliefors p < 0.05 → FAIL。
	x := []float64{2.72, 7.39, 20.09, 54.6, 148.4, 403.4, 1096.6, 2981, 8103, 22026}
	r, err := Lilliefors(x)
	if err != nil {
		t.Fatal(err)
	}
	if r.P >= 0.05 {
		t.Errorf("偏态样本应 FAIL，P = %v", r.P)
	}
	if r.Statistic < 0.2 {
		t.Errorf("D = %v，偏态样本的 D 应较大", r.Statistic)
	}
}

func TestLillieforsErrors(t *testing.T) {
	// n<4：ErrTooSmall，且提示应说明 Lilliefors 的具体要求（4 个观测）。
	_, err := Lilliefors([]float64{1, 2})
	if !errors.Is(err, ErrTooSmall) {
		t.Errorf("n=2 应报 ErrTooSmall，got %v", err)
	}
	if !strings.Contains(err.Error(), "4 个观测") {
		t.Errorf("错误信息应提示 Lilliefors 需 4 个观测，got %q", err)
	}
	if _, err := Lilliefors([]float64{1, 1, 1, 1}); !errors.Is(err, ErrZeroVariance) {
		t.Errorf("零方差应报 ErrZeroVariance，got %v", err)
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
