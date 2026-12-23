package stats

import (
	"fmt"

	insystats "github.com/HazelnutParadise/insyra/stats"
	"gonum.org/v1/gonum/stat"
)

// 本文件封装相关性检验。算源归属：
//   - Pearson / Spearman / Kendall ← insyra Correlation
//   - r/ρ/τ、p 值、自由度、95%CI 由 insyra 推断（Pearson/Spearman 走 t 分布 +
//     Fisher z 变换；Kendall 小样本精确/大样本 z 近似），与 R cor.test 一致。
//   - 方差预检用 gonum stat.StdDev（描述统计算源），保证错误消息/退出码语义。

// checkCorrelation 校验相关可计算：任一变量方差为零时相关未定义，
// 统一转明确错误（insyra 内部同样校验，这里提前拦截保证错误消息一致）。
func checkCorrelation(x, y []float64) error {
	if err := checkSamples(x, y); err != nil {
		return err
	}
	if len(x) != len(y) {
		return ErrLengthMismatch
	}
	if len(x) < 2 {
		return ErrTooSmall
	}
	if stat.StdDev(x, nil) == 0 || stat.StdDev(y, nil) == 0 {
		return fmt.Errorf("%w：相关变量方差为零，相关系数不可计算", ErrZeroVariance)
	}
	return nil
}

// correlationResult 统一组装 insyra CorrelationResult → Result。
// Statistic 即系数本身（r/ρ/τ，同时充当主效应量）；P/DoF/CI 由 insyra 透传。
// EffectSizes 以命名项透传系数（type 为 pearson_r/spearman_rho/kendall_tau_b），
// 使"算源输出不淹没"契约与其它检验一致（相关系数即效应量，R cor.test 同义）。
func correlationResult(test, typ, note string, r *insystats.CorrelationResult) Result {
	res := Result{
		Test:        test,
		Statistic:   r.Statistic,
		EffectSize:  r.Statistic,
		P:           r.PValue,
		CI:          r.CI,
		EffectSizes: []EffectSizeEntry{{Type: typ, Value: r.Statistic}},
		Note:        note,
	}
	if r.DF != nil {
		res.DoF = *r.DF
	}
	return res
}

// Pearson 皮尔逊积差相关。r/p/自由度/95%CI 由 insyra Correlation 计算。
func Pearson(x, y []float64) (Result, error) {
	if err := checkCorrelation(x, y); err != nil {
		return Result{}, err
	}
	if len(x) < 3 {
		return Result{}, fmt.Errorf("%w：Pearson 推断至少需要 3 对观测", ErrTooSmall)
	}
	r, err := insystats.Correlation(toInsyraList(x), toInsyraList(y), insystats.PearsonCorrelation)
	if err != nil {
		return Result{}, err
	}
	note := "Pearson 相关系数与 p 由 insyra.Correlation 计算。"
	if len(x) < 4 {
		r.CI = nil
		note += " 少于 4 对观测，不提供 Fisher z 区间。"
	} else {
		note += " 95%CI 采用 Fisher z 变换。"
	}
	return checked(correlationResult("Pearson correlation", "pearson_r", note, r))
}

// Spearman 斯皮尔曼秩相关（含结处理）。ρ/p/自由度/95%CI 由 insyra Correlation 计算。
func Spearman(x, y []float64) (Result, error) {
	if err := checkCorrelation(x, y); err != nil {
		return Result{}, err
	}
	if len(x) < 3 {
		return Result{}, fmt.Errorf("%w：Spearman 推断至少需要 3 对观测", ErrTooSmall)
	}
	r, err := insystats.Correlation(toInsyraList(x), toInsyraList(y), insystats.SpearmanCorrelation)
	if err != nil {
		return Result{}, err
	}
	note := "Spearman 相关系数与 p 由 insyra.Correlation 计算。"
	if len(x) < 4 {
		r.CI = nil
		note += " 少于 4 对观测，不提供 Fisher z 区间。"
	} else {
		note += " 95%CI 采用 Fisher z 变换。"
	}
	return checked(correlationResult("Spearman correlation", "spearman_rho", note, r))
}

// Kendall Kendall τ-b 秩相关。τ/p 由 insyra Correlation 计算
// （小样本 n≤7 精确置换；大样本 z 近似，与 R cor.test 一致）。
// 上游未提供 CI，DoF 保持 0 表示不适用。
func Kendall(x, y []float64) (Result, error) {
	if err := checkCorrelation(x, y); err != nil {
		return Result{}, err
	}
	r, err := insystats.Correlation(toInsyraList(x), toInsyraList(y), insystats.KendallCorrelation)
	if err != nil {
		return Result{}, err
	}
	res := correlationResult("Kendall tau-b correlation", "kendall_tau_b", "Kendall τ-b 秩相关；τ/p 由 insyra Correlation 计算（小样本 n≤7 精确置换、大样本 z 近似，与 R cor.test 一致）；上游未提供 CI。", r)
	res.CI = nil
	res.DoF = 0
	return checked(res)
}
