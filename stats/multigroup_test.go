package stats

import "testing"

// 多组检验教科书已知数据（R 内置 PlantGrowth 数据集 + 手算不均衡算例）。
// PlantGrowth 官方输出：aov → F=4.846, df(2,27), p=0.01591；
// kruskal.test → chi-squared=7.9882, df=2, p-value=0.01842。

var (
	plantCtl  = []float64{4.17, 5.58, 5.18, 6.11, 4.50, 4.61, 5.17, 4.53, 5.33, 5.14}
	plantTrt1 = []float64{4.81, 4.17, 4.41, 3.59, 5.87, 3.83, 6.03, 4.89, 4.32, 4.69}
	plantTrt2 = []float64{6.31, 5.12, 5.54, 5.50, 5.37, 5.29, 4.92, 6.15, 5.80, 5.26}
)

func TestOneWayANOVA(t *testing.T) {
	r, err := OneWayANOVA(plantCtl, plantTrt1, plantTrt2)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 4.846, 1e-3) {
		t.Errorf("Statistic = %v, want ≈4.846（F）", r.Statistic)
	}
	if !almostEq(r.DoF, 2, 1e-9) {
		t.Errorf("DoF = %v, want 2（组间 df）", r.DoF)
	}
	if !almostEq(r.P, 0.0159110, 1e-4) {
		t.Errorf("P = %v, want ≈0.01591", r.P)
	}
	if !almostEq(r.EffectSize, 0.2641, 1e-3) {
		t.Errorf("EffectSize = %v, want ≈0.264（eta²）", r.EffectSize)
	}
	if r.Note == "" {
		t.Error("Note（算源归属）缺失")
	}
}

func TestOneWayANOVAUnbalanced(t *testing.T) {
	// 不均衡 n（3/2/4）手算：SSB=52.5, SSW=7.5, F=21, df(2,6)
	r, err := OneWayANOVA([]float64{1, 2, 3}, []float64{4, 5}, []float64{6, 7, 8, 9})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 21, 1e-6) {
		t.Errorf("Statistic = %v, want 21", r.Statistic)
	}
	if !almostEq(r.P, 0.0019531, 1e-6) {
		t.Errorf("P = %v, want ≈0.0019531", r.P)
	}
	if !almostEq(r.EffectSize, 0.875, 1e-6) {
		t.Errorf("EffectSize = %v, want 0.875（eta²）", r.EffectSize)
	}
}

func TestOneWayANOVAError(t *testing.T) {
	if _, err := OneWayANOVA([]float64{1, 2, 3}); err == nil {
		t.Error("少于两组应报错")
	}
	if _, err := OneWayANOVA([]float64{1, 2}, []float64{}); err == nil {
		t.Error("空组应报错")
	}
}

func TestKruskalWallis(t *testing.T) {
	// PlantGrowth 含结（4.17 出现两次），R kruskal.test 输出
	r, err := KruskalWallis(plantCtl, plantTrt1, plantTrt2)
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 7.9882, 1e-3) {
		t.Errorf("Statistic = %v, want ≈7.9882（H）", r.Statistic)
	}
	if !almostEq(r.DoF, 2, 1e-9) {
		t.Errorf("DoF = %v, want 2", r.DoF)
	}
	if !almostEq(r.P, 0.0184240, 1e-4) {
		t.Errorf("P = %v, want ≈0.01842", r.P)
	}
}

func TestKruskalWallisUnbalanced(t *testing.T) {
	// 不均衡 n（3/2/4）手算：H=7 精确，df=2
	r, err := KruskalWallis([]float64{1, 2, 3}, []float64{4, 5}, []float64{6, 7, 8, 9})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.Statistic, 7, 1e-6) {
		t.Errorf("Statistic = %v, want 7", r.Statistic)
	}
	if !almostEq(r.P, 0.0301974, 1e-5) {
		t.Errorf("P = %v, want ≈0.030197", r.P)
	}
}
