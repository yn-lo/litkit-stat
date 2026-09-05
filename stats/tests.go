package stats

import (
	"github.com/HazelnutParadise/insyra"
	insystats "github.com/HazelnutParadise/insyra/stats"
	moremath "github.com/aclements/go-moremath/stats"
)

// 本文件封装两组比较检验。算源归属（feature-stats.md 引用多库必须标注）：
//   - t 系 / Mann-Whitney U ← go-moremath
//   - Wilcoxon 符号秩 ← insyra
//
// p 值/自由度一律由上游库计算（统计正确性红线，禁止手写近似）。

// IndependentTTest 独立样本 Student t 检验（等方差假定）。
// 统计量/自由度/p 由 go-moremath TwoSampleTTest 计算。
func IndependentTTest(x, y []float64) (Result, error) {
	if len(x) < 2 || len(y) < 2 {
		return Result{}, ErrTooSmall
	}
	r, err := moremath.TwoSampleTTest(moremath.Sample{Xs: x}, moremath.Sample{Xs: y}, moremath.LocationDiffers)
	if err != nil {
		return Result{}, mapMoremathErr(err)
	}
	return Result{
		Test:      "Student's t-test",
		Statistic: r.T,
		DoF:       r.DoF,
		P:         r.P,
		Note:      "独立样本 t 检验（等方差假定）；统计量/自由度/p 由 go-moremath TwoSampleTTest 计算。",
	}, nil
}

// WelchTTest 独立样本 Welch t 检验（方差不齐时使用）。
// 统计量/自由度/p 由 go-moremath TwoSampleWelchTTest 计算。
func WelchTTest(x, y []float64) (Result, error) {
	if len(x) < 2 || len(y) < 2 {
		return Result{}, ErrTooSmall
	}
	r, err := moremath.TwoSampleWelchTTest(moremath.Sample{Xs: x}, moremath.Sample{Xs: y}, moremath.LocationDiffers)
	if err != nil {
		return Result{}, mapMoremathErr(err)
	}
	return Result{
		Test:      "Welch t-test",
		Statistic: r.T,
		DoF:       r.DoF,
		P:         r.P,
		Note:      "独立样本 Welch t 检验（方差不齐）；统计量/自由度/p 由 go-moremath TwoSampleWelchTTest 计算。",
	}, nil
}

// PairedTTest 配对 t 检验（同一批受试者前后两次测量）。
// 统计量/自由度/p 由 go-moremath PairedTTest 计算。
func PairedTTest(x, y []float64) (Result, error) {
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	r, err := moremath.PairedTTest(x, y, 0, moremath.LocationDiffers)
	if err != nil {
		return Result{}, mapMoremathErr(err)
	}
	return Result{
		Test:      "Paired t-test",
		Statistic: r.T,
		DoF:       r.DoF,
		P:         r.P,
		Note:      "配对 t 检验；统计量/自由度/p 由 go-moremath PairedTTest 计算。",
	}, nil
}

// OneSampleTTest 单样本 t 检验（H0：总体均值 = mu0）。
// 统计量/自由度/p 由 go-moremath OneSampleTTest 计算。
func OneSampleTTest(x []float64, mu0 float64) (Result, error) {
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	r, err := moremath.OneSampleTTest(moremath.Sample{Xs: x}, mu0, moremath.LocationDiffers)
	if err != nil {
		return Result{}, mapMoremathErr(err)
	}
	return Result{
		Test:      "One-sample t-test",
		Statistic: r.T,
		DoF:       r.DoF,
		P:         r.P,
		Note:      "单样本 t 检验（H0: 均值 = mu0）；统计量/自由度/p 由 go-moremath OneSampleTTest 计算。",
	}, nil
}

// MannWhitneyUTest 两独立样本 Mann-Whitney U 检验（秩和检验）。
// 统计量/p 由 go-moremath MannWhitneyUTest 计算（含结校正；
// 小样本精确分布，大样本正态近似）。
func MannWhitneyUTest(x, y []float64) (Result, error) {
	if len(x) == 0 || len(y) == 0 {
		return Result{}, ErrEmpty
	}
	r, err := moremath.MannWhitneyUTest(x, y, moremath.LocationDiffers)
	if err != nil {
		if err == moremath.ErrSamplesEqual {
			// 两样本取值完全相等：检验无区分能力，p=1（U = n1·n2/2）。
			return Result{
				Test:      "Mann-Whitney U test",
				Statistic: float64(len(x)*len(y)) / 2,
				P:         1,
				Note:      "Mann-Whitney U 检验；两样本取值完全相等，检验无区分能力（p=1）。",
			}, nil
		}
		return Result{}, mapMoremathErr(err)
	}
	return Result{
		Test:      "Mann-Whitney U test",
		Statistic: r.U,
		P:         r.P,
		Note:      "Mann-Whitney U 检验；统计量/p 由 go-moremath MannWhitneyUTest 计算（含结校正，小样本精确/大样本正态近似）。",
	}, nil
}

// WilcoxonSignedRank 配对 Wilcoxon 符号秩检验（非参数版配对 t）。
// 统计量（W+，即 R 的 V）/p 由 insyra PairedWilcoxon 计算，与
// R wilcox.test(paired=TRUE) 一致；效应量为 rank-biserial（算源透传）。
func WilcoxonSignedRank(x, y []float64) (Result, error) {
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) == 0 {
		return Result{}, ErrEmpty
	}
	r, err := insystats.PairedWilcoxon(toInsyraList(x), toInsyraList(y), insystats.TwoSided)
	if err != nil {
		return Result{}, err
	}
	es := 0.0
	if len(r.EffectSizes) > 0 {
		es = r.EffectSizes[0].Value
	}
	return Result{
		Test:       "Wilcoxon signed-rank test",
		Statistic:  r.Statistic,
		P:          r.PValue,
		EffectSize: es,
		Note:       "配对 Wilcoxon 符号秩检验；统计量/p 由 insyra PairedWilcoxon 计算（与 R wilcox.test(paired=TRUE) 一致），效应量 rank-biserial 为算源透传。",
	}, nil
}

// mapMoremathErr 将 go-moremath 错误映射为本包公共错误（CLI 层按错误类型映射退出码）。
func mapMoremathErr(err error) error {
	switch err {
	case moremath.ErrSampleSize:
		return ErrTooSmall
	case moremath.ErrZeroVariance:
		return ErrZeroVariance
	case moremath.ErrMismatchedSamples:
		return ErrLengthMismatch
	default:
		return err
	}
}

// toInsyraList 将 []float64 转成 insyra IDataList（insyra 唯一输入形态）。
func toInsyraList(x []float64) insyra.IDataList {
	vals := make([]any, len(x))
	for i, v := range x {
		vals[i] = v
	}
	return insyra.NewDataList(vals...)
}
