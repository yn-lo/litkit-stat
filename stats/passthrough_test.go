package stats

import (
	"math"
	"testing"
)

// passthrough 契约门禁（AGENTS.md「算源输出不淹没」+ api.md「字段只增不改名、不删」）：
//
// 每个暴露的统计方法，凡上游算源提供了统计量/效应量/95%CI，Result 就必须透传；
// 凡上游未提供（如 Kendall 无 CI/df、Lilliefors 与双样本 KS 为 KS 薄壳自算），
// 就不得凭空伪造字段。本表逐方法锁定「应有哪些透传字段 / 不应伪造哪些字段」，
// 由 gate 的 [9/9] passthrough-check 步骤强制执行，防止未来改动静默吞掉上游输出。
//
// 数值本身的正确性由各检验专项测试（tests_test.go / multigroup_test.go /
// chi2corr_test.go / normality_test.go / extended_test.go）断言，本表只锁契约。

// passCase 一条透传契约用例。
//   - run：执行检验并返回 Result；
//   - wantStats/wantES/wantCI：上游提供了该字段，必须非空；
//   - forbidStats/forbidCI：上游未提供，不得伪造。
type passCase struct {
	name        string
	run         func(t *testing.T) (Result, error)
	wantStats   bool
	wantES      bool
	wantCI      bool
	forbidStats bool
	forbidCI    bool
}

func TestPassthroughContract(t *testing.T) {
	cases := []passCase{
		{
			name:      "独立样本 t（Student）",
			run:       func(*testing.T) (Result, error) { return IndependentTTest(bigbend, boxcanyon) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "独立样本 t（Welch）",
			run:       func(*testing.T) (Result, error) { return WelchTTest(compostA, compostB) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "配对 t",
			run:       func(*testing.T) (Result, error) { return PairedTTest(backcross, inbred) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "单样本 t",
			run:       func(*testing.T) (Result, error) { return OneSampleTTest(turtles, 310) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "Mann-Whitney U",
			run:       func(*testing.T) (Result, error) { return MannWhitneyUTest(drugA, drugB) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "配对 Wilcoxon 符号秩",
			run:       func(*testing.T) (Result, error) { return WilcoxonSignedRank(wilcoxX, wilcoxY) },
			wantStats: true, wantES: true, wantCI: true,
		},
		{
			name:      "单因素 ANOVA",
			run:       func(*testing.T) (Result, error) { return OneWayANOVA(plantCtl, plantTrt1, plantTrt2) },
			wantStats: true, wantES: true,
		},
		{
			name:      "Kruskal-Wallis",
			run:       func(*testing.T) (Result, error) { return KruskalWallis(plantCtl, plantTrt1, plantTrt2) },
			wantStats: true, wantES: true,
		},
		{
			name:      "卡方独立性",
			run:       func(*testing.T) (Result, error) { return ChiSquareTest([][]int{{30, 10}, {20, 20}}) },
			wantStats: true, wantES: true,
		},
		{
			name:      "Fisher 精确",
			run:       func(*testing.T) (Result, error) { return FisherExact([][]int{{1, 9}, {11, 3}}) },
			wantStats: true, wantES: true,
		},
		{
			name:   "Pearson 相关",
			run:    func(*testing.T) (Result, error) { return Pearson([]float64{1, 2, 3, 4}, []float64{2, 4, 5, 7}) },
			wantES: true, wantCI: true,
		},
		{
			name:   "Spearman 相关",
			run:    func(*testing.T) (Result, error) { return Spearman([]float64{1, 2, 3, 4, 5}, []float64{5, 6, 7, 8, 7}) },
			wantES: true, wantCI: true,
		},
		{
			name:     "Kendall τ-b（上游无 CI/df，不得伪造）",
			run:      func(*testing.T) (Result, error) { return Kendall([]float64{1, 2, 3, 4, 5}, []float64{1, 3, 2, 5, 4}) },
			wantES:   true,
			forbidCI: true,
		},
		{
			name:        "Lilliefors 正态性（KS 薄壳自算，无透传字段）",
			run:         func(*testing.T) (Result, error) { return Lilliefors(bigbend) },
			forbidStats: true,
		},
		{
			name:        "双样本 KS（KS 薄壳自算，无透传字段）",
			run:         func(*testing.T) (Result, error) { return TwoSampleKS(bigbend, boxcanyon) },
			forbidStats: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := tc.run(t)
			if err != nil {
				t.Fatalf("run 失败：%v", err)
			}
			if r.Test == "" || r.Note == "" {
				t.Errorf("Test/Note（算源归属）缺失：Test=%q", r.Test)
			}
			if tc.wantStats && len(r.Stats) == 0 {
				t.Errorf("上游已提供统计量，但 Stats 为空：%v", r.Stats)
			}
			if tc.wantES && len(r.EffectSizes) == 0 {
				t.Errorf("上游已提供效应量，但 EffectSizes 为空")
			}
			if tc.wantCI && r.CI == nil {
				t.Error("上游已提供 95%CI，但 CI 为 nil")
			}
			if tc.wantCI && r.CI != nil && r.CI[0] >= r.CI[1] {
				t.Errorf("CI 区间非法：[%v, %v]", r.CI[0], r.CI[1])
			}
			if tc.forbidStats && len(r.Stats) != 0 {
				t.Errorf("上游未提供统计量，不得伪造 Stats：%v", r.Stats)
			}
			if tc.forbidCI && r.CI != nil {
				t.Errorf("上游未提供 CI，不得伪造 CI：%v", r.CI)
			}
			// CI 出现即要求区间有序；NaN/Inf 一律视为契约违约（不进 JSON）。
			if r.CI != nil && (r.CI[0] > r.CI[1] || isBad(r.CI[0]) || isBad(r.CI[1])) {
				t.Errorf("CI 含 NaN/Inf 或乱序：%v", r.CI)
			}
		})
	}
}

// isBad 报告数值是否为 NaN/Inf（此类值禁止流入结构化 JSON）。
func isBad(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) }
