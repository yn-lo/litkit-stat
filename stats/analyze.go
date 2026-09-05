package stats

import "fmt"

// Analyze 两组比较的统一决策链入口（设计文档 feature-stats.md）。
//
// 决策规则：
//  1. 对两组分别做 Lilliefors 正态性校验（均值/方差未知，Dallal-Wilkinson 近似）；
//  2. 两组均 PASS（p >= 0.05）→ 独立样本 Student t 检验；
//  3. 任一组 FAIL（p < 0.05）→ 自动降级 Mann-Whitney U，降级原因写入 Note。
//
// Checks 固定输出两条正态性校验（PASS/FAIL + 白话补救），供 AI 转述给人类。
func Analyze(x, y []float64) (Result, error) {
	if len(x) == 0 || len(y) == 0 {
		return Result{}, ErrEmpty
	}
	if len(x) < 2 || len(y) < 2 {
		return Result{}, ErrTooSmall
	}

	lx, err := Lilliefors(x)
	if err != nil {
		return Result{}, err
	}
	ly, err := Lilliefors(y)
	if err != nil {
		return Result{}, err
	}

	checks := []AssumptionCheck{
		{
			Name:   "正态性 normal distribution（组1）",
			Pass:   lx.P >= 0.05,
			PValue: lx.P,
			Tell:   "组1 正态性成立（p ≥ 0.05），无需补救，可继续参数检验。",
		},
		{
			Name:   "正态性 normal distribution（组2）",
			Pass:   ly.P >= 0.05,
			PValue: ly.P,
			Tell:   "组2 正态性成立（p ≥ 0.05），无需补救，可继续参数检验。",
		},
	}
	if !checks[0].Pass {
		checks[0].Tell = "组1 不满足正态性（p < 0.05），建议改用非参数检验（如 Mann-Whitney U）。"
	}
	if !checks[1].Pass {
		checks[1].Tell = "组2 不满足正态性（p < 0.05），建议改用非参数检验（如 Mann-Whitney U）。"
	}

	if checks[0].Pass && checks[1].Pass {
		r, err := IndependentTTest(x, y)
		if err != nil {
			return Result{}, err
		}
		r.Checks = checks
		r.Note = "两组均通过 Lilliefors 正态性（p ≥ 0.05）→ 选用独立样本 t 检验（等方差假定）；" + r.Note
		return r, nil
	}

	r, err := MannWhitneyUTest(x, y)
	if err != nil {
		return Result{}, err
	}
	r.Checks = checks
	bad := "组1、组2"
	if checks[0].Pass {
		bad = "组2"
	}
	if checks[1].Pass {
		bad = "组1"
	}
	r.Note = fmt.Sprintf("正态性不成立（%s Lilliefors p < 0.05）→ 自动降级 Mann-Whitney U；%s", bad, r.Note)
	return r, nil
}
