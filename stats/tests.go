package stats

import (
	"fmt"
	"math"
	"slices"

	"github.com/HazelnutParadise/insyra"
	insystats "github.com/HazelnutParadise/insyra/stats"
	"gonum.org/v1/gonum/stat"
)

// 本文件封装两组比较检验。算源归属（feature-stats.md 引用多库必须标注）：
//   - t 系 / Mann-Whitney U / Wilcoxon 符号秩 ← insyra（官方标注 R 已验证，
//     本仓库以教科书已知数据对拍复核）
//
// p 值/自由度一律由上游库计算（统计正确性红线，禁止手写近似）。
// 95%CI/效应量/组统计量随算源透传（AGENTS.md：算源输出不淹没）。

// firstES 取算源返回的首个命名效应量；无则 0。
func firstES(es []insystats.EffectSizeEntry) float64 {
	if len(es) > 0 {
		return es[0].Value
	}
	return 0
}

// dofOf 解引用 insyra 自由度指针（nil → 0）。
func dofOf(df *float64) float64 {
	if df == nil {
		return 0
	}
	return *df
}

// mapES 把 insyra 效应量列表映射为本包契约类型（Type/Value 同构）。
func mapES(es []insystats.EffectSizeEntry) []EffectSizeEntry {
	if len(es) == 0 {
		return nil
	}
	out := make([]EffectSizeEntry, len(es))
	for i, e := range es {
		out[i] = EffectSizeEntry{Type: e.Type, Value: e.Value}
	}
	return out
}

// toInsyraList 把 []float64 转换为 insyra IDataList（算源统一输入形态）。
func toInsyraList(x []float64) insyra.IDataList {
	vals := make([]any, len(x))
	for i, v := range x {
		vals[i] = v
	}
	return insyra.NewDataList(vals...)
}

// IndependentTTest 独立样本 Student t 检验（等方差假定）。
// t/自由度/p/95%CI/Cohen's d/两组均值由 insyra TwoSampleTTest 计算（R 已验证）。
func IndependentTTest(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	if len(x) < 2 || len(y) < 2 {
		return Result{}, ErrTooSmall
	}
	// 两组方差同时为零：t 未定义，明确报错（避免 NaN/Inf 流入 JSON）。
	if stat.Variance(x, nil) == 0 && stat.Variance(y, nil) == 0 {
		return Result{}, ErrZeroVariance
	}
	r, err := insystats.TwoSampleTTest(toInsyraList(x), toInsyraList(y), true)
	if err != nil {
		return Result{}, err
	}
	if math.IsNaN(r.Statistic) || math.IsInf(r.Statistic, 0) {
		return Result{}, ErrZeroVariance
	}
	return checked(Result{
		Test:        "Student's t-test",
		Statistic:   r.Statistic,
		DoF:         dofOf(r.DF),
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       ttestStats(r),
		Note:        "独立样本 t 检验（等方差假定）；t/自由度/p/95%CI/Cohen's d/均值由 insyra TwoSampleTTest 计算（R 已验证）。",
	})
}

// WelchTTest 独立样本 Welch t 检验（无需假定等方差）。
// t/自由度/p/95%CI/效应量由 insyra TwoSampleTTest(equalVariance=false) 计算。
func WelchTTest(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	if len(x) < 2 || len(y) < 2 {
		return Result{}, ErrTooSmall
	}
	if stat.Variance(x, nil) == 0 && stat.Variance(y, nil) == 0 {
		return Result{}, ErrZeroVariance
	}
	r, err := insystats.TwoSampleTTest(toInsyraList(x), toInsyraList(y), false)
	if err != nil {
		return Result{}, err
	}
	if math.IsNaN(r.Statistic) || math.IsInf(r.Statistic, 0) {
		return Result{}, ErrZeroVariance
	}
	return checked(Result{
		Test:        "Welch t-test",
		Statistic:   r.Statistic,
		DoF:         dofOf(r.DF),
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       ttestStats(r),
		Note:        "独立样本 Welch t 检验（不假定等方差）；t/自由度/p/95%CI/效应量由 insyra TwoSampleTTest 计算（R 已验证）。",
	})
}

// ttestStats 汇总 insyra TTestResult 的组统计量（nil 安全）。
func ttestStats(r *insystats.TTestResult) map[string]float64 {
	s := make(map[string]float64, 6)
	if r.Mean != nil {
		s["mean1"] = *r.Mean
	}
	if r.Mean2 != nil {
		s["mean2"] = *r.Mean2
	}
	if r.MeanDiff != nil {
		s["mean_diff"] = *r.MeanDiff
	}
	s["n1"] = float64(r.N)
	if r.N2 != nil {
		s["n2"] = float64(*r.N2)
	}
	return s
}

// PairedTTest 配对 t 检验（同一批受试者前后两次测量）。
// t/自由度/p/95%CI/效应量由 insyra PairedTTest 计算（R 已验证）。
func PairedTTest(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	// 差值方差为零（含完全恒定）：t 未定义，明确报错。
	diffs := make([]float64, len(x))
	for i := range x {
		diffs[i] = x[i] - y[i]
	}
	if stat.Variance(diffs, nil) == 0 {
		return Result{}, ErrZeroVariance
	}
	r, err := insystats.PairedTTest(toInsyraList(x), toInsyraList(y))
	if err != nil {
		return Result{}, err
	}
	if math.IsNaN(r.Statistic) || math.IsInf(r.Statistic, 0) {
		return Result{}, ErrZeroVariance
	}
	return checked(Result{
		Test:        "Paired t-test",
		Statistic:   r.Statistic,
		DoF:         dofOf(r.DF),
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       ttestStats(r),
		Note:        "配对 t 检验；t/自由度/p/95%CI(均差)/Cohen's d_z 由 insyra PairedTTest 计算（R 已验证）。",
	})
}

// OneSampleTTest 单样本 t 检验（H0：总体均值 = mu0）。
// t/自由度/p/95%CI/Cohen's d 由 insyra SingleSampleTTest 计算（R 已验证）。
func OneSampleTTest(x []float64, mu0 float64) (Result, error) {
	if err := checkSamples(x); err != nil {
		return Result{}, err
	}
	if !finite(mu0) {
		return Result{}, ErrInvalidData
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	if stat.Variance(x, nil) == 0 {
		return Result{}, ErrZeroVariance
	}
	r, err := insystats.SingleSampleTTest(toInsyraList(x), mu0)
	if err != nil {
		return Result{}, err
	}
	if math.IsNaN(r.Statistic) || math.IsInf(r.Statistic, 0) {
		return Result{}, ErrZeroVariance
	}
	return checked(Result{
		Test:        "One-sample t-test",
		Statistic:   r.Statistic,
		DoF:         dofOf(r.DF),
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       ttestStats(r),
		Note:        "单样本 t 检验（H0: 均值 = mu0）；t/自由度/p/95%CI/Cohen's d 由 insyra SingleSampleTTest 计算（R 已验证）。",
	})
}

// MannWhitneyUTest 两独立样本 Mann-Whitney U 检验（秩和检验）。
// Statistic 取 U1（与 R wilcox.test 的 W 一致）；p/95%CI(Hodges-Lehmann 位移)/
// 效应量(rank-biserial、CLES A12)/U1/U2/z 由 insyra MannWhitneyU 透传
// （含结校正；小样本精确/大样本正态近似，与 R 一致）。
func MannWhitneyUTest(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	if slices.Min(x) == slices.Max(x) && slices.Min(y) == slices.Max(y) && x[0] == y[0] {
		return Result{}, fmt.Errorf("%w：两组观测全结，秩方差为零", ErrZeroVariance)
	}
	r, err := insystats.MannWhitneyU(toInsyraList(x), toInsyraList(y), insystats.TwoSided)
	if err != nil {
		return Result{}, err
	}
	sm := map[string]float64{"u1": r.U1, "u2": r.U2}
	if !math.IsNaN(r.Z) {
		sm["z"] = r.Z
	}
	note := "Mann-Whitney U（" + r.Method + "），U1、p、位移区间与效应量来自 insyra.MannWhitneyU。"
	return checked(Result{
		Test:        "Mann-Whitney U test",
		Statistic:   r.U1,
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       sm,
		Note:        note,
	})
}

// WilcoxonSignedRank 配对 Wilcoxon 符号秩检验（非参数版配对 t）。
// W+(即 R 的 V)/p/95%CI(Hodges-Lehmann 伪中位数)/效应量(rank-biserial)
// 由 insyra PairedWilcoxon 计算，与 R wilcox.test(paired=TRUE) 一致。
func WilcoxonSignedRank(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if slices.Equal(x, y) {
		return Result{}, fmt.Errorf("%w：配对差值全为零", ErrZeroVariance)
	}
	r, err := insystats.PairedWilcoxon(toInsyraList(x), toInsyraList(y), insystats.TwoSided)
	if err != nil {
		return Result{}, err
	}
	sm := map[string]float64{"n_effective": float64(r.NEffective)}
	if !math.IsNaN(r.Z) {
		sm["z"] = r.Z
	}
	return checked(Result{
		Test:        "Wilcoxon signed-rank test",
		Statistic:   r.Statistic,
		P:           r.PValue,
		EffectSize:  firstES(r.EffectSizes),
		CI:          r.CI,
		EffectSizes: mapES(r.EffectSizes),
		Stats:       sm,
		Note:        "配对 Wilcoxon 符号秩检验；W+/p/95%CI(Hodges-Lehmann 伪中位数)/效应量由 insyra PairedWilcoxon 计算（与 R wilcox.test(paired=TRUE) 一致）。",
	})
}
