package stats

import (
	"fmt"

	"github.com/HazelnutParadise/insyra"
	insystats "github.com/HazelnutParadise/insyra/stats"
)

// 本文件封装多组比较检验。算源归属：单因素 ANOVA / Kruskal-Wallis ← insyra
// （feature-stats.md：insyra 本期启用项，教科书已知数据双源核对通过）。

// OneWayANOVA 单因素方差分析（多组独立样本均值比较）。
// F/自由度/p/效应量(eta²) 由 insyra OneWayANOVA 计算。
// DoF 字段携带组间自由度（k-1），组内自由度写入 Note。
func OneWayANOVA(groups ...[]float64) (Result, error) {
	if len(groups) < 2 {
		return Result{}, ErrGroups
	}
	lists := make([]insyra.IDataList, len(groups))
	for i, g := range groups {
		if len(g) == 0 {
			return Result{}, fmt.Errorf("%w：第 %d 组为空", ErrEmpty, i+1)
		}
		lists[i] = toInsyraList(g)
	}
	r, err := insystats.OneWayANOVA(lists...)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Test:       "One-way ANOVA",
		Statistic:  r.Factor.F,
		DoF:        float64(r.Factor.DF),
		P:          r.Factor.P,
		EffectSize: r.Factor.EtaSquared,
		Note:       fmt.Sprintf("单因素方差分析；F(%d, %d)=%.4f，p/eta² 由 insyra OneWayANOVA 计算。", r.Factor.DF, r.Within.DF, r.Factor.F),
	}, nil
}

// KruskalWallis 多组独立样本 Kruskal-Wallis H 检验（非参数版单因素 ANOVA）。
// H（含结校正）/自由度/p/效应量(epsilon²) 由 insyra KruskalWallis 计算，
// 与 R kruskal.test 同构。
func KruskalWallis(groups ...[]float64) (Result, error) {
	if len(groups) < 2 {
		return Result{}, ErrGroups
	}
	lists := make([]insyra.IDataList, len(groups))
	for i, g := range groups {
		if len(g) == 0 {
			return Result{}, fmt.Errorf("%w：第 %d 组为空", ErrEmpty, i+1)
		}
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
	return Result{
		Test:       "Kruskal-Wallis H test",
		Statistic:  r.Statistic,
		DoF:        df,
		P:          r.PValue,
		EffectSize: es,
		Note:       "Kruskal-Wallis H 检验（含结校正）；H/p 由 insyra KruskalWallis 计算（与 R kruskal.test 一致），效应量 epsilon² 为算源透传。",
	}, nil
}
