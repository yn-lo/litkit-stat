package stats

import (
	"fmt"
	"strings"
)

// Analyze 仅用于两独立组。两组均未拒绝正态性时选 Welch t，否则转 Mann-Whitney U。
func Analyze(x, y []float64) (Result, error) {
	if len(x) == 0 || len(y) == 0 {
		return Result{}, ErrEmpty
	}
	checks := make([]AssumptionCheck, 2)
	var rejected []string
	for i, sample := range [][]float64{x, y} {
		group := fmt.Sprintf("组%d", i+1)
		r, err := ShapiroWilk(sample)
		if err != nil {
			return Result{}, fmt.Errorf("%s：%w", group, err)
		}
		check := AssumptionCheck{Name: "正态性 Shapiro-Wilk（" + group + "）", Pass: r.P >= 0.05, PValue: r.P,
			Tell: group + " 未发现足够证据拒绝正态性假设（p ≥ 0.05）。"}
		if !check.Pass {
			rejected = append(rejected, group)
			check.Tell = group + " 拒绝正态性假设（p < 0.05），建议采用非参数检验。"
		}
		checks[i] = check
	}
	test := WelchTTest
	reason := "两组 Shapiro-Wilk 均未拒绝正态性假设，选用不要求等方差的 Welch t 检验。"
	if len(rejected) > 0 {
		test = MannWhitneyUTest
		reason = strings.Join(rejected, "、") + " Shapiro-Wilk p < 0.05，自动降级 Mann-Whitney U，比较秩分布，不检验均值差。"
	}
	result, err := test(x, y)
	if err != nil {
		return Result{}, err
	}
	result.Checks = checks
	result.Note = reason + result.Note
	return result, nil
}
