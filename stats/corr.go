package stats

import (
	mstats "github.com/montanaflynn/stats"
	"gonum.org/v1/gonum/stat"
)

// 本文件封装相关性检验。算源归属：
//   - Pearson ← gonum stat.Correlation
//   - Spearman ← montanaflynn stats.Spearman
//   - Kendall τ ← gonum stat.Kendall
//
// 本期仅输出相关系数（feature-stats.md 测试要求断言 r/ρ），
// 不做显著性检验：P/DoF 保持 0 表示不适用。

// Pearson 皮尔逊积差相关。
// 系数由 gonum stat.Correlation 计算；仅输出系数，未做显著性检验。
func Pearson(x, y []float64) (Result, error) {
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	return Result{
		Test:      "Pearson correlation",
		Statistic: stat.Correlation(x, y, nil),
		Note:      "Pearson 相关；系数由 gonum stat.Correlation 计算。仅输出系数，未做显著性检验（P=0 表示不适用）。",
	}, nil
}

// Spearman 斯皮尔曼秩相关。
// 系数由 montanaflynn stats.Spearman 计算（含结处理）；仅输出系数，未做显著性检验。
func Spearman(x, y []float64) (Result, error) {
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	rho, err := mstats.Spearman(mstats.Float64Data(x), mstats.Float64Data(y))
	if err != nil {
		return Result{}, err
	}
	return Result{
		Test:      "Spearman correlation",
		Statistic: rho,
		Note:      "Spearman 秩相关；系数由 montanaflynn stats.Spearman 计算（含结处理）。仅输出系数，未做显著性检验（P=0 表示不适用）。",
	}, nil
}

// Kendall Kendall τ-b 秩相关。
// 系数由 gonum stat.Kendall 计算；仅输出系数，未做显著性检验。
func Kendall(x, y []float64) (Result, error) {
	if len(x) != len(y) {
		return Result{}, ErrLengthMismatch
	}
	if len(x) < 2 {
		return Result{}, ErrTooSmall
	}
	return Result{
		Test:      "Kendall tau-b correlation",
		Statistic: stat.Kendall(x, y, nil),
		Note:      "Kendall τ-b 秩相关；系数由 gonum stat.Kendall 计算。仅输出系数，未做显著性检验（P=0 表示不适用）。",
	}, nil
}
