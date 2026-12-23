package stats

import (
	"errors"
	"testing"
)

// 分类检验与相关教科书已知数据。
// 卡方：R chisq.test 文档例（1977-78 吸烟调查）；Fisher：R fisher.test
// 文档例 + 茶艺经典例；相关：gonum/montanaflynn 已验证算例 + 手算。

func TestChiSquare(t *testing.T) {
	// 手算 2×2：χ²=16/3≈5.3333, df=1
	r, err := ChiSquareTest([][]int{{30, 10}, {20, 20}})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 16.0/3.0, 1e-6) {
		t.Errorf("Statistic = %v, want %v", r.Statistic, 16.0/3.0)
	}
	if !almostEq(r.DoF, 1, 1e-9) {
		t.Errorf("DoF = %v, want 1", r.DoF)
	}
	if !almostEq(r.P, 0.0209213, 1e-5) {
		t.Errorf("P = %v, want ≈0.02092", r.P)
	}

	// R chisq.test 文档例（2×3）：X-squared=30.0701, df=2, p=2.954e-7
	r2, err := ChiSquareTest([][]int{{762, 327, 468}, {484, 239, 477}})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.Statistic, 30.0701, 1e-3) {
		t.Errorf("Statistic = %v, want ≈30.0701", r2.Statistic)
	}
	if !almostEq(r2.DoF, 2, 1e-9) {
		t.Errorf("DoF = %v, want 2", r2.DoF)
	}
	if !almostEq(r2.P, 2.954e-7, 1e-9) {
		t.Errorf("P = %v, want ≈2.954e-7", r2.P)
	}
	if r2.Note == "" {
		t.Error("Note（算源归属）缺失")
	}
}

func TestChiSquareError(t *testing.T) {
	if _, err := ChiSquareTest([][]int{{1, 2}}); err == nil {
		t.Error("单行表格应报错")
	}
	if _, err := ChiSquareTest([][]int{{0, 5}, {0, 5}}); err == nil {
		t.Error("期望频数为零（整行/列合计为 0）应报错")
	}
}

func TestFisherExact(t *testing.T) {
	// 茶艺经典例：Fisher 原实验，8 杯全中
	r, err := FisherExact([][]int{{4, 0}, {0, 4}})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.P, 0.0285714, 1e-5) {
		t.Errorf("P = %v, want ≈0.028571（2/70）", r.P)
	}

	// R fisher.test 文档例：[[1,9],[11,3]] → p=0.002759
	r2, err := FisherExact([][]int{{1, 9}, {11, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.P, 0.002759, 1e-5) {
		t.Errorf("P = %v, want ≈0.002759", r2.P)
	}
	if r2.Note == "" {
		t.Error("Note（算源归属）缺失")
	}
}

func TestFisherExactError(t *testing.T) {
	if _, err := FisherExact([][]int{{1, 2, 3}, {4, 5, 6}}); err == nil {
		t.Error("非 2×2 表格应报错")
	}
}

func TestPearson(t *testing.T) {
	// 手算：x=[1,2,3,4] y=[2,4,5,7] → r=8/√65≈0.992278
	r, err := Pearson([]float64{1, 2, 3, 4}, []float64{2, 4, 5, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 0.992278, 1e-5) {
		t.Errorf("Statistic = %v, want ≈0.992278", r.Statistic)
	}

	// 完全线性
	r2, err := Pearson([]float64{1, 2, 3, 4, 5}, []float64{2, 4, 6, 8, 10})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.Statistic, 1, 1e-9) {
		t.Errorf("Statistic = %v, want 1", r2.Statistic)
	}
}

func TestSpearman(t *testing.T) {
	// montanaflynn 已验证（SciPy spearmanr + R cor.test 对拍）：
	// x=[1,2,3,4,5] y=[5,6,7,8,7] → ρ=0.82078（y 含结）
	r, err := Spearman([]float64{1, 2, 3, 4, 5}, []float64{5, 6, 7, 8, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 0.8207826816681233, 1e-9) {
		t.Errorf("Statistic = %v, want 0.8207826817", r.Statistic)
	}

	// 完全负相关
	r2, err := Spearman([]float64{1, 2, 3, 4, 5}, []float64{5, 4, 3, 2, 1})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.Statistic, -1, 1e-9) {
		t.Errorf("Statistic = %v, want -1", r2.Statistic)
	}
}

func TestKendall(t *testing.T) {
	// 手算：x=[1,2,3,4,5] y=[1,3,2,5,4] → τ=(8-2)/10=0.6
	r, err := Kendall([]float64{1, 2, 3, 4, 5}, []float64{1, 3, 2, 5, 4})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 0.6, 1e-9) {
		t.Errorf("Statistic = %v, want 0.6", r.Statistic)
	}

	// 完全一致（gonum 回归值）
	r2, err := Kendall([]float64{0, 1, 2, 3}, []float64{0, 1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r2.Statistic, 1, 1e-9) {
		t.Errorf("Statistic = %v, want 1", r2.Statistic)
	}
}

func TestCorrelationZeroVariance(t *testing.T) {
	// 常数列：上游返回 NaN（JSON 无法序列化），必须转为明确的 ErrZeroVariance。
	cases := []struct {
		name string
		fn   func(x, y []float64) (Result, error)
	}{
		{"Pearson", Pearson},
		{"Spearman", Spearman},
		{"Kendall", Kendall},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.fn([]float64{1, 1, 1}, []float64{2, 2, 2}); !errors.Is(err, ErrZeroVariance) {
				t.Errorf("常数列应报 ErrZeroVariance，got %v", err)
			}
		})
	}
}

func TestContingencyDetails(t *testing.T) {
	r, err := ChiSquareTest([][]int{{30, 10}, {20, 20}})
	if err != nil || r.Stats["expected_1_1"] != 25 || r.Stats["expected_2_2"] != 15 {
		t.Fatalf("%+v %v", r, err)
	}
	f, err := FisherExact([][]int{{0, 1}, {5, 6}})
	if err != nil || !hasES(f, "odds_ratio") || f.EffectSize != 0 || f.Stats["table_probability"] <= 0 {
		t.Fatalf("%+v %v", f, err)
	}
}
