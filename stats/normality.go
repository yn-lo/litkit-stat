package stats

import (
	"fmt"
	"math"
	"sort"

	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

// Lilliefors 检验样本是否来自正态分布（均值/方差未知，单样本 KS 校正）。
//
// D = sup|F_n(x) − Φ((x−x̄)/s)|，逐点取经验分布左右极限的最大偏差。
// p 值采用 Dallal & Wilkinson (1986) 近似，与 R 的 nortest::lillie.test 一致。
// 设计文档 feature-stats.md 将 Lilliefors 标为"需自写薄壳"：上游五库无现成
// 单样本正态性检验，故统计量按定义计算、p 用发表近似——这是本项目唯一
// 允许手写 p 近似的检验族（与双样本 KS 同为 KS 薄壳）。
func Lilliefors(x []float64) (Result, error) {
	n := len(x)
	if n < 4 {
		return Result{}, fmt.Errorf("%w：Lilliefors 正态性检验至少需要 4 个观测", ErrTooSmall)
	}
	mean := stat.Mean(x, nil)
	sd := stat.StdDev(x, nil)
	if sd == 0 {
		return Result{}, ErrZeroVariance
	}
	sorted := make([]float64, n)
	copy(sorted, x)
	sort.Float64s(sorted)

	normal := distuv.Normal{Mu: 0, Sigma: 1}
	D := 0.0
	for i, v := range sorted {
		p := normal.CDF((v - mean) / sd)
		// 经验分布在样本点的左极限 i/n 与右极限 (i+1)/n 都要比较
		d1 := math.Abs(float64(i)/float64(n) - p)
		d2 := math.Abs(float64(i+1)/float64(n) - p)
		D = math.Max(D, math.Max(d1, d2))
	}

	// Dallal & Wilkinson (1986)，nortest::lillie.test 同款。
	// 注：p 为发表近似（非上游库直出），归入设计文档允许的 KS 薄壳例外。
	ln := -7.01256*D*D*(float64(n)+2.78019) +
		2.99587*D*math.Sqrt(float64(n)+2.78019) -
		0.122119 + 0.974598/math.Sqrt(float64(n)) + 1.67997/float64(n)
	p := math.Min(math.Exp(ln), 1)

	return Result{
		Test:      "Lilliefors normality",
		Statistic: D,
		P:         p,
		Note:      "Lilliefors 正态性检验（单样本 KS 校正，均值/方差由样本估计）；统计量按定义计算，p 为 Dallal-Wilkinson 近似，与 R nortest 一致。",
	}, nil
}

// TwoSampleKS 双样本 Kolmogorov-Smirnov 检验。
// D 由 gonum KolmogorovSmirnov 计算；p 值在 n1+n2 <= ksExactLimit 时用
// 精确枚举（路径计数，与 R ks.test 小样本精确结果一致），否则用渐近级数。
func TwoSampleKS(x, y []float64) (Result, error) {
	n1, n2 := len(x), len(y)
	if n1 < 1 || n2 < 1 {
		return Result{}, ErrEmpty
	}
	D := stat.KolmogorovSmirnov(x, nil, y, nil)

	var p float64
	if n1+n2 <= ksExactLimit {
		p = ksExactP(D, n1, n2)
	} else {
		p = ksAsymptoticP(D, n1, n2)
	}

	return Result{
		Test:      "Two-sample Kolmogorov-Smirnov",
		Statistic: D,
		P:         p,
		Note:      "双样本 KS 检验；D 由 gonum KolmogorovSmirnov 计算。小样本 p 为精确枚举，大样本 p 为渐近级数。",
	}, nil
}

// ksExactLimit：n1+n2 超过该值时精确路径计数会溢出 float64（C(n1+n2,n1) 增长过快）。
const ksExactLimit = 170

// ksExactP 精确计算 P(D >= d)：总数 C(n+m,n) 减去"全程落在 |i/n - j/m| < d
// 条带内"的路径数，除以总数。等价于 R ks.test 的小样本精确 p。
func ksExactP(d float64, n, m int) float64 {
	ways := make([][]float64, n+1)
	for i := range ways {
		ways[i] = make([]float64, m+1)
	}
	ways[0][0] = 1
	for i := 0; i <= n; i++ {
		for j := 0; j <= m; j++ {
			if i == 0 && j == 0 {
				continue
			}
			// 条带条件：|i/n - j/m| < d（严格小于，对应 P(D < d)）
			if math.Abs(float64(i)/float64(n)-float64(j)/float64(m)) >= d {
				continue
			}
			if i > 0 {
				ways[i][j] += ways[i-1][j]
			}
			if j > 0 {
				ways[i][j] += ways[i][j-1]
			}
		}
	}
	good := ways[n][m]
	total := chooseFloat(n+m, n)
	p := 1 - good/total
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	return p
}

// chooseFloat 组合数 C(n, k)，用 log-gamma 避免中间溢出。
func chooseFloat(n, k int) float64 {
	ln, _ := math.Lgamma(float64(n) + 1)
	lk, _ := math.Lgamma(float64(k) + 1)
	lnk, _ := math.Lgamma(float64(n-k) + 1)
	return math.Exp(ln - lk - lnk)
}

// ksAsymptoticP 渐近 p：λ = (√N_eff + 0.12 + 0.11/√N_eff)·D，p = 2Σ(-1)^(k-1) e^(-2k²λ²)。
// 与 scipy.stats.ks_2samp 默认方法同款（Stephens 有效样本量修正）。
func ksAsymptoticP(d float64, n1, n2 int) float64 {
	ne := float64(n1*n2) / float64(n1+n2)
	lambda := (math.Sqrt(ne) + 0.12 + 0.11/math.Sqrt(ne)) * d
	sum := 0.0
	for k := 1; k <= 200; k++ {
		term := 2 * math.Pow(-1, float64(k-1)) * math.Exp(-2*float64(k)*float64(k)*lambda*lambda)
		sum += term
		if math.Abs(term) < 1e-12 {
			break
		}
	}
	if sum < 0 {
		sum = 0
	}
	if sum > 1 {
		sum = 1
	}
	return sum
}
