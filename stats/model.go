package stats

import (
	"fmt"
	"slices"

	"github.com/HazelnutParadise/insyra"
	up "github.com/HazelnutParadise/insyra/stats"
	"gonum.org/v1/gonum/mat"
)

// AdjustPValues 调用 insyra.AdjustPValues，按输入次序返回整族校正结果。
func AdjustPValues(p []float64, method string) ([]float64, error) {
	methods := map[string]up.PAdjustMethod{"holm": up.PAdjustHolm, "bonferroni": up.PAdjustBonferroni, "BH": up.PAdjustBH}
	kind, ok := methods[method]
	if !ok {
		return nil, fmt.Errorf("adjust 需为 holm、bonferroni 或 BH")
	}
	if !probabilities(p) {
		return nil, ErrInvalidData
	}
	r, err := up.AdjustPValues(toInsyraList(p), kind)
	if err != nil {
		return nil, err
	}
	out := r.ToF64Slice()
	if len(out) != len(p) || !probabilities(out) {
		return nil, ErrInvalidData
	}
	return out, nil
}

func probabilities(p []float64) bool {
	return len(p) > 0 && !slices.ContainsFunc(p, func(v float64) bool { return !(v >= 0 && v <= 1) })
}

// Coefficient 是未标准化回归系数及双侧推断。
type Coefficient struct {
	Estimate, SE, T, P float64
	CI                 [2]float64
}

// Regression 保留截距、按输入顺序排列的系数、拟合优度和进程内残差。
type Regression struct {
	Terms                      []Coefficient
	RSquared, AdjustedRSquared float64
	Residuals                  []float64 `json:"-"`
}

func validateMatrix(cols [][]float64) error {
	if len(cols) < 2 || len(cols[0]) <= len(cols) {
		return ErrTooSmall
	}
	if err := checkSamples(cols...); err != nil {
		return err
	}
	// 拒绝重复条目、完全共线、完全拟合及数值奇异的输入，避免微小舍入误差伪造推断。
	matrix := mat.NewDense(len(cols[0]), len(cols)+1, nil)
	for i := range cols[0] {
		matrix.Set(i, 0, 1)
	}
	for j, c := range cols {
		if len(c) != len(cols[0]) {
			return ErrLengthMismatch
		}
		if slices.Min(c) == slices.Max(c) {
			return ErrZeroVariance
		}
		matrix.SetCol(j+1, c)
	}
	if cond := mat.Cond(matrix, 2); !finite(cond) || cond > 1e12 {
		return fmt.Errorf("%w：矩阵奇异或病态，请检查共线、完全拟合及单位", ErrInvalidData)
	}
	return nil
}

// LinearModel 使用 insyra.LinearRegression 的含截距普通最小二乘模型。
func LinearModel(y []float64, x ...[]float64) (Regression, error) {
	if err := validateMatrix(append([][]float64{y}, x...)); err != nil {
		return Regression{}, err
	}
	xs := make([]insyra.IDataList, len(x))
	for i, c := range x {
		xs[i] = toInsyraList(c)
	}
	m, err := up.LinearRegression(toInsyraList(y), xs...)
	if err != nil {
		return Regression{}, err
	}
	n := len(x) + 1
	if len(m.Coefficients) != n || len(m.StandardErrors) != n || len(m.TValues) != n || len(m.PValues) != n || len(m.ConfidenceIntervals) != n || !probabilities(m.PValues) {
		return Regression{}, ErrInvalidData
	}
	if err = checkSamples(m.Coefficients, m.StandardErrors, m.TValues, m.Residuals, []float64{m.RSquared, m.AdjustedRSquared}); err != nil {
		return Regression{}, err
	}
	r := Regression{RSquared: m.RSquared, AdjustedRSquared: m.AdjustedRSquared, Residuals: m.Residuals}
	for i, b := range m.Coefficients {
		ci := m.ConfidenceIntervals[i]
		if m.StandardErrors[i] <= 0 || !finite(ci[0]) || !finite(ci[1]) || ci[0] > ci[1] {
			return Regression{}, ErrInvalidData
		}
		r.Terms = append(r.Terms, Coefficient{b, m.StandardErrors[i], m.TValues[i], m.PValues[i], ci})
	}
	return r, nil
}

// Scale 保存原始和标准化信度、Feldt 区间、各题摘要与球形检验。
type Scale struct {
	Alpha, StandardizedAlpha, GuttmanLambda6, MeanInterItemCorrelation float64
	CI                                                                 [2]float64
	Bartlett                                                           Result
	Items                                                              []Item
}

// Item 为输入顺序的一道量表题目。
type Item struct {
	Mean, SD, ItemRestCorrelation, AlphaIfDeleted float64
}

// ScaleAnalysis 调用 insyra.CronbachAlpha 与 BartlettSphericity。输入须已统一计分方向。
func ScaleAnalysis(cols ...[]float64) (Scale, error) {
	if len(cols) < 3 {
		return Scale{}, fmt.Errorf("至少需要三个量表条目")
	}
	if err := validateMatrix(cols); err != nil {
		return Scale{}, err
	}
	dt := insyra.NewDataTable()
	keys := make([]any, len(cols))
	for i, c := range cols {
		keys[i] = i
		dt.AppendCols(insyra.NewDataList(c))
	}
	chi, p, df, err := up.BartlettSphericity(dt)
	if err != nil {
		return Scale{}, err
	}
	test, err := checked(Result{Test: "Bartlett sphericity", Statistic: chi, P: p, DoF: float64(df), Note: "insyra.BartlettSphericity，检验相关矩阵是否为单位矩阵。"})
	if err != nil {
		return Scale{}, err
	}
	m, err := up.CronbachAlpha(dt, keys)
	if err != nil {
		return Scale{}, err
	}
	if m.N != len(cols[0]) || len(m.Items) != len(cols) || m.CI[0] > m.CI[1] {
		return Scale{}, ErrInvalidData
	}
	if err = checkSamples(m.CI[:], []float64{m.Alpha, m.StandardizedAlpha, m.GuttmanLambda6, m.MeanInterItemCorrelation}); err != nil {
		return Scale{}, err
	}
	r := Scale{Alpha: m.Alpha, StandardizedAlpha: m.StandardizedAlpha, GuttmanLambda6: m.GuttmanLambda6, MeanInterItemCorrelation: m.MeanInterItemCorrelation, CI: m.CI, Bartlett: test}
	for _, v := range m.Items {
		if err = checkSamples([]float64{v.Mean, v.SD, v.ItemRestCorrelation, v.AlphaIfDeleted}); err != nil {
			return Scale{}, err
		}
		r.Items = append(r.Items, Item{v.Mean, v.SD, v.ItemRestCorrelation, v.AlphaIfDeleted})
	}
	return r, nil
}
