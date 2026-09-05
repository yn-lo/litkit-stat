package stats

import "testing"

// 新增字段契约（AGENTS.md 算源输出不淹没）：CI/EffectSizes/Stats 对各类检验
// 必须按预期填充，字段只增不改名、不删（api.md）。本文件只锁定"字段存在且
// 数值合理"，具体统计值仍由各检验专项测试断言。

func TestExtendedTwoSample(t *testing.T) {
	// 独立 t：CI/Cohen's d/两组均值透传。
	r, err := IndependentTTest(bigbend, boxcanyon)
	if err != nil {
		t.Fatal(err)
	}
	if r.CI == nil {
		t.Error("t 检验应返回 95%CI")
	}
	if r.CI[0] >= r.CI[1] {
		t.Errorf("CI 区间非法：%v", r.CI)
	}
	if !hasES(r, "cohen_d") {
		t.Error("t 检验应透传 cohen_d")
	}
	if r.Stats["mean1"] == 0 || r.Stats["mean2"] == 0 || r.Stats["n1"] != 24 || r.Stats["n2"] != 16 {
		t.Errorf("Stats 缺失组统计量：%v", r.Stats)
	}
}

func TestExtendedMannWhitney(t *testing.T) {
	r, err := MannWhitneyUTest(drugA, drugB)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stats["u1"] != 14 || r.Stats["u2"] != 1 {
		t.Errorf("Stats 缺 u1/u2：%v", r.Stats)
	}
	if r.CI == nil {
		t.Error("Mann-Whitney 应返回 Hodges-Lehmann 位移 CI")
	}
	if !hasES(r, "rank_biserial") {
		t.Error("应透传 rank_biserial 效应量")
	}
}

func TestExtendedANOVA(t *testing.T) {
	r, err := OneWayANOVA(plantCtl, plantTrt1, plantTrt2)
	if err != nil {
		t.Fatal(err)
	}
	if !hasES(r, "eta_squared") {
		t.Error("ANOVA 应透传 eta_squared")
	}
	for _, k := range []string{"ss_between", "ss_within", "ss_total", "df_between", "df_within", "ms_between", "ms_within", "n_total"} {
		if _, ok := r.Stats[k]; !ok {
			t.Errorf("ANOVA Stats 缺 %s：%v", k, r.Stats)
		}
	}
	if r.Stats["n_total"] != 30 || r.Stats["df_within"] != 27 {
		t.Errorf("n_total/df_within 异常：%v", r.Stats)
	}
}

func TestExtendedKruskal(t *testing.T) {
	r, err := KruskalWallis(plantCtl, plantTrt1, plantTrt2)
	if err != nil {
		t.Fatal(err)
	}
	if !hasES(r, "epsilon_squared") {
		t.Error("Kruskal 应透传 epsilon_squared")
	}
	if r.Stats["n_total"] != 30 {
		t.Errorf("n_total 异常：%v", r.Stats)
	}
	if _, ok := r.Stats["rank_sum_1"]; !ok {
		t.Error("应透传各组秩和 rank_sum_i")
	}
}

func TestExtendedChiSquare(t *testing.T) {
	r, err := ChiSquareTest([][]int{{30, 10}, {20, 20}})
	if err != nil {
		t.Fatal(err)
	}
	if !hasES(r, "cramers_v") || !almostEq(r.EffectSize, 0.2582, 1e-3) {
		t.Errorf("Cramer's V 异常：EffectSize=%v", r.EffectSize)
	}
	if r.Stats["n_total"] != 80 {
		t.Errorf("n_total 异常：%v", r.Stats)
	}
}

func TestExtendedFisher(t *testing.T) {
	// R fisher.test 文档例 [[1,9],[11,3]]：OR=3/99≈0.0303（四格均非零）
	r, err := FisherExact([][]int{{1, 9}, {11, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if !hasES(r, "odds_ratio") || !almostEq(r.EffectSize, 3.0/99.0, 1e-6) {
		t.Errorf("OR 异常：EffectSize=%v", r.EffectSize)
	}

	// 茶艺经典例含零单元格：OR 未定义，不进结果（不得出现 NaN/Inf）
	r2, err := FisherExact([][]int{{4, 0}, {0, 4}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r2.EffectSizes) != 0 || r2.EffectSize != 0 {
		t.Errorf("含零单元格不应给出 OR：%v", r2.EffectSizes)
	}
}

func TestExtendedCorrelation(t *testing.T) {
	// Pearson：n=4 → df=2，p 非零，CI 由 Fisher 变换给出。
	r, err := Pearson([]float64{1, 2, 3, 4}, []float64{2, 4, 5, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(r.DoF, 2, 1e-9) || r.P == 0 || r.CI == nil {
		t.Errorf("Pearson 缺 p/df/CI：DoF=%v P=%v CI=%v", r.DoF, r.P, r.CI)
	}
	if !almostEq(r.EffectSize, r.Statistic, 1e-12) {
		t.Error("相关检验系数应同时充当主效应量")
	}

	// Spearman：n=5 → df=3。
	rs, err := Spearman([]float64{1, 2, 3, 4, 5}, []float64{5, 6, 7, 8, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !almostEq(rs.DoF, 3, 1e-9) || rs.P == 0 || rs.CI == nil {
		t.Errorf("Spearman 缺 p/df/CI：DoF=%v P=%v CI=%v", rs.DoF, rs.P, rs.CI)
	}

	// Kendall：n=5 → p 非零；上游无 CI/df，按契约留空。
	rk, err := Kendall([]float64{1, 2, 3, 4, 5}, []float64{1, 3, 2, 5, 4})
	if err != nil {
		t.Fatal(err)
	}
	if rk.P == 0 {
		t.Error("Kendall 应给出 p 值")
	}
	if rk.CI != nil || rk.DoF != 0 {
		t.Error("Kendall 上游无 CI/df，应为空")
	}
}

// hasES 断言 EffectSizes 含指定 Type。
func hasES(r Result, typ string) bool {
	for _, e := range r.EffectSizes {
		if e.Type == typ {
			return true
		}
	}
	return false
}
