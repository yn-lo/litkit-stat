package stats

import (
	"fmt"

	"github.com/HazelnutParadise/insyra"
	insystats "github.com/HazelnutParadise/insyra/stats"
)

// 本文件封装多组比较检验。算源归属：单因素 ANOVA / Kruskal-Wallis ← insyra
// （feature-stats.md：insyra 本期启用项，教科书已知数据双源核对通过）。

// OneWayANOVA 单因素方差分析（多组独立样本均值比较）。
// F/自由度/p/eta²/SS/MS/总样本量 由 insyra OneWayANOVA 透传（R 已验证）。
// DoF 字段携带组间自由度（k-1），组内自由度进 Stats["df_within"]。
func OneWayANOVA(groups ...[]float64) (Result, error) {
	if len(groups) < 2 {
		return Result{}, ErrGroups
	}
	if err := checkSamples(groups...); err != nil {
		return Result{}, err
	}
	lists := make([]insyra.IDataList, len(groups))
	n := 0
	for i, g := range groups {
		n += len(g)
		lists[i] = toInsyraList(g)
	}
	if n <= len(groups) {
		return Result{}, ErrTooSmall
	}
	r, err := insystats.OneWayANOVA(lists...)
	if err != nil {
		return Result{}, err
	}
	if r.Within.SumOfSquares == 0 {
		return Result{}, ErrZeroVariance
	}
	ssb, dfb := r.Factor.SumOfSquares, float64(r.Factor.DF)
	ssw, dfw := r.Within.SumOfSquares, float64(r.Within.DF)
	return checked(Result{
		Test:       "One-way ANOVA",
		Statistic:  r.Factor.F,
		DoF:        dfb,
		P:          r.Factor.P,
		EffectSize: r.Factor.EtaSquared,
		EffectSizes: []EffectSizeEntry{
			{Type: "eta_squared", Value: r.Factor.EtaSquared},
		},
		Stats: map[string]float64{
			"ss_between": ssb,
			"ss_within":  ssw,
			"ss_total":   r.TotalSS,
			"df_between": dfb,
			"df_within":  dfw,
			"ms_between": ssb / dfb,
			"ms_within":  ssw / dfw,
			keyNTotal:    float64(n),
		},
		Note: fmt.Sprintf("单因素方差分析；F(%d, %d)=%.4f，p/eta²/SS/MS 由 insyra OneWayANOVA 透传（R 已验证）。", int(dfb), int(dfw), r.Factor.F),
	})
}

// KruskalWallis 多组独立样本 Kruskal-Wallis H 检验（非参数版单因素 ANOVA）。
// H（含结校正）/自由度/p/epsilon²/总样本量/各组秩和 由 insyra KruskalWallis
// 透传，与 R kruskal.test 同构。
func KruskalWallis(groups ...[]float64) (Result, error) {
	if len(groups) < 2 {
		return Result{}, ErrGroups
	}
	if err := checkSamples(groups...); err != nil {
		return Result{}, err
	}
	lists := make([]insyra.IDataList, len(groups))
	for i, g := range groups {
		lists[i] = toInsyraList(g)
	}
	r, err := insystats.KruskalWallis(lists...)
	if err != nil {
		return Result{}, err
	}
	es := 0.0
	if len(r.EffectSizes) > 0 {
		es = r.EffectSizes[0].Value
	}
	var df float64
	if r.DF != nil {
		df = *r.DF
	}
	sm := map[string]float64{keyNTotal: float64(r.NTotal)}
	for i, rs := range r.GroupRankSum {
		sm[fmt.Sprintf("rank_sum_%d", i+1)] = rs
	}
	return checked(Result{
		Test:        "Kruskal-Wallis H test",
		Statistic:   r.Statistic,
		DoF:         df,
		P:           r.PValue,
		EffectSize:  es,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       sm,
		Note:        "Kruskal-Wallis H 检验（含结校正）；H/p/epsilon²/秩和 由 insyra KruskalWallis 透传（与 R kruskal.test 一致）。",
	})
}
