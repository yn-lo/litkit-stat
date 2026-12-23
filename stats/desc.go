package stats

import (
	"sort"

	"gonum.org/v1/gonum/stat"
)

// Descriptives 描述统计基线（供论文表格）。非检验，不走 Result 契约。
type Descriptives struct {
	N      int     // 样本量
	Mean   float64 // 均值
	SD     float64 // 标准差（样本标准差，n-1 分母）
	Median float64 // 中位数
	Q1     float64 // 第一四分位数
	Q3     float64 // 第三四分位数
	IQR    float64 // 四分位距 Q3-Q1
	Min    float64 // 最小值
	Max    float64 // 最大值
}

// Describe 计算描述统计（gonum/stat 算源）。
// 分位数采用经验分布（stat.Empirical），与 R quantile(type=1) 同为"样本内取值"语义。
func Describe(x []float64) (Descriptives, error) {
	n := len(x)
	if err := checkSamples(x); err != nil {
		return Descriptives{}, err
	}
	if n < 2 {
		return Descriptives{}, ErrTooSmall
	}
	sorted := make([]float64, n)
	copy(sorted, x)
	sort.Float64s(sorted)
	d := Descriptives{
		N:    n,
		Mean: stat.Mean(x, nil),
		SD:   stat.StdDev(x, nil),
		Min:  sorted[0],
		Max:  sorted[n-1],
	}

	d.Q1 = stat.Quantile(0.25, stat.Empirical, sorted, nil)
	d.Median = stat.Quantile(0.5, stat.Empirical, sorted, nil)
	d.Q3 = stat.Quantile(0.75, stat.Empirical, sorted, nil)
	d.IQR = d.Q3 - d.Q1
	if !finite(d.Mean) || !finite(d.SD) || !finite(d.IQR) {
		return Descriptives{}, ErrInvalidData
	}
	return d, nil
}
