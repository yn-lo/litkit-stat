// Package stats 提供护理与临床科研统计检验的纯计算库。
//
// 分层：本包是唯一 import 算源（gonum / go-statistics /
// insyra / fisherexact）的层；纯计算，禁止网络/I/O/文件系统依赖。
// 设计见 .harness/specs/design/feature-stats.md；Result 契约见
// .harness/specs/reference/api.md（字段只增不改名、不删）。
package stats

import (
	"errors"
	"fmt"
	"math"
)

// Result 是全部统计检验的结构化结果契约（api.md 固定字段）。
// 字段只增不改名、不删，是所有消费者（litkit / CLI / AI）的唯一稳定边界。
// 算源透传原则（AGENTS.md）：上游返回的统计量/效应量/CI 尽量保留，不造冗余、不丢弃。
type Result struct {
	Test        string             // 最终选定的检验名（如 "Welch t-test"）
	Statistic   float64            // 检验统计量
	DoF         float64            // 自由度（不适用时为 0）
	P           float64            // p 值
	EffectSize  float64            // 主效应量（可得项；不适用时为 0）
	CI          *[2]float64        // 95% 置信区间 [lower, upper]（可得项；nil = 不适用）
	EffectSizes []EffectSizeEntry  // 命名效应量列表（算源透传：cohen_d/rank_biserial/eta_squared/epsilon_squared/cramers_v/odds_ratio…）
	Stats       map[string]float64 // 检验特有统计量（算源透传：u1/u2/z/mean/mean2/ss/df/ms/n_total…）
	Checks      []AssumptionCheck  // 每项假设校验的 PASS/FAIL + 白话补救
	Note        string             // 给 AI/人类的白话流程说明（含算源归属）
}

// EffectSizeEntry 单个命名效应量（Type 为 snake_case 符号名，Value 为数值）。
type EffectSizeEntry struct {
	Type  string
	Value float64
}

// AssumptionCheck 是单条假设校验结果。
type AssumptionCheck struct {
	Name   string  // 校验名（如 "正态性 normal distribution"）
	Pass   bool    // 是否通过（p >= 0.05 视为通过）
	PValue float64 // 校验 p 值
	Tell   string  // 人类可读的补救建议
}

// 公共错误（CLI 层据此映射退出码：样本/输入类错误 → 退出码 2）。
var (
	ErrInvalidData    = errors.New("样本含非法数值或检验不可计算")
	ErrUnavailable    = errors.New("缺少验证通过的算源")
	ErrEmpty          = errors.New("样本为空")
	ErrTooSmall       = errors.New("样本量不足（至少需要 2 个观测）")
	ErrLengthMismatch = errors.New("成对样本长度不一致")
	ErrGroups         = errors.New("至少需要两组数据")
	ErrTableShape     = errors.New("列联表形状不合法")
	ErrZeroVariance   = errors.New("样本方差为零，检验不可计算")
)

// Stats map 的常用键名（多处共用，抽常量避免魔法字符串重复）。
const keyNTotal = "n_total"

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func checkSamples(groups ...[]float64) error {
	for i, x := range groups {
		if len(x) == 0 {
			return ErrEmpty
		}
		for j, v := range x {
			if !finite(v) {
				return fmt.Errorf("%w：第 %d 组第 %d 个观测不是有限数", ErrInvalidData, i+1, j+1)
			}
		}
	}
	return nil
}

// 在算源边界阻止不可序列化的成功结果，所有输出格式共用。
func checked(r Result) (Result, error) {
	if !finite(r.Statistic) || !finite(r.P) || r.P < 0 || r.P > 1 || !finite(r.DoF) || !finite(r.EffectSize) {
		return Result{}, ErrInvalidData
	}
	if r.CI != nil && (!finite(r.CI[0]) || !finite(r.CI[1]) || r.CI[0] > r.CI[1]) {
		return Result{}, ErrInvalidData
	}
	for _, v := range r.Stats {
		if !finite(v) {
			return Result{}, ErrInvalidData
		}
	}
	for _, e := range r.EffectSizes {
		if !finite(e.Value) {
			return Result{}, ErrInvalidData
		}
	}
	return r, nil
}
