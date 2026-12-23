package stats

import (
	"fmt"

	inference "github.com/go-statistics/stats"
	"gonum.org/v1/gonum/stat"
)

// Lilliefors 保留旧入口；尚无通过验证的 Go 算源。
// 需要 Shapiro–Wilk 时请显式调用 ShapiroWilk。
func Lilliefors(_ []float64) (Result, error) {
	return Result{}, fmt.Errorf("%w：Lilliefors 暂停使用，可显式选择 Shapiro-Wilk", ErrUnavailable)
}

// ShapiroWilk 用 go-statistics/stats 检验正态性，限 3 至 5000 个观测。
func ShapiroWilk(x []float64) (Result, error) {
	if len(x) < 3 {
		return Result{}, fmt.Errorf("%w：Shapiro-Wilk 至少需要 3 个观测", ErrTooSmall)
	}
	if len(x) > 5000 {
		return Result{}, fmt.Errorf("%w：Shapiro-Wilk 最多支持 5000 个观测", ErrInvalidData)
	}
	if err := checkSamples(x); err != nil {
		return Result{}, err
	}
	if stat.Variance(x, nil) == 0 {
		return Result{}, ErrZeroVariance
	}
	r, err := inference.ShapiroWilk(x)
	if err != nil {
		return Result{}, err
	}
	return checked(Result{Test: "Shapiro-Wilk normality", Statistic: r.Statistic, P: r.PValue,
		Note: "Shapiro-Wilk 正态性检验，W 和 p 由 go-statistics/stats.ShapiroWilk 计算。"})
}

// TwoSampleKS 用 go-statistics/stats 计算两独立样本双侧 KS，算源内部复制排序。
func TwoSampleKS(x, y []float64) (Result, error) {
	if err := checkSamples(x, y); err != nil {
		return Result{}, err
	}
	r, err := inference.KSTest2Samp(x, y, nil)
	if err != nil {
		return Result{}, err
	}
	return checked(Result{Test: "Two-sample Kolmogorov-Smirnov", Statistic: r.Statistic, P: r.PValue,
		Stats: map[string]float64{"statistic_location": r.StatisticLocation, "statistic_sign": float64(r.StatisticSign)},
		Note:  "双侧 KS，D 和 p 由 go-statistics/stats.KSTest2Samp 自动选择精确或渐近法。按连续分布计算，有重复值时 p 值可能不准确。"})
}
