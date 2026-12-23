package stats

import (
	"fmt"
	"math"

	"github.com/glycerine/fisherexact"
	"github.com/go-ndarray/ndarray"
	inference "github.com/go-statistics/stats"
)

// 两种列联表检验共用校验，保证非负计数、非空边际和总数可精确表示。
func checkTable(table [][]int) (int, error) {
	if len(table) < 2 || len(table[0]) < 2 {
		return 0, ErrTableShape
	}
	columns := make([]bool, len(table[0]))
	total := 0
	for i, row := range table {
		if len(row) != len(columns) {
			return 0, fmt.Errorf("%w：行长度不一致", ErrTableShape)
		}
		before := total
		for j, n := range row {
			if n < 0 || n > math.MaxInt-total || int64(total+n) > 1<<53-1 {
				return 0, fmt.Errorf("%w：第 %d 行第 %d 列计数为负或总数超出精确范围", ErrTableShape, i+1, j+1)
			}
			total += n
			columns[j] = columns[j] || n > 0
		}
		if before == total {
			return 0, fmt.Errorf("%w：第 %d 行合计为零", ErrTableShape, i+1)
		}
	}
	for j, ok := range columns {
		if !ok {
			return 0, fmt.Errorf("%w：第 %d 列合计为零", ErrTableShape, j+1)
		}
	}
	return total, nil
}

// ChiSquareTest 用 go-statistics/stats 计算 Pearson 独立性检验，不做连续性校正。
func ChiSquareTest(table [][]int) (Result, error) {
	total, err := checkTable(table)
	if err != nil {
		return Result{}, err
	}
	rows, cols := len(table), len(table[0])
	obs := make([]float64, 0, rows*cols)
	for _, row := range table {
		for _, v := range row {
			obs = append(obs, float64(v))
		}
	}
	data, err := ndarray.FromData(obs, rows, cols)
	if err != nil {
		return Result{}, err
	}
	r, err := inference.Chi2Contingency(data, &inference.Chi2ContingencyOptions{NoCorrection: true})
	if err != nil {
		return Result{}, err
	}
	v := math.Sqrt(r.Statistic / (float64(total) * float64(min(rows, cols)-1)))
	sm := map[string]float64{keyNTotal: float64(total), "df": float64(r.DOF)}
	for i, row := range table {
		for j := range row {
			sm[fmt.Sprintf("expected_%d_%d", i+1, j+1)] = r.Expected.At(i, j)
		}
	}
	return checked(Result{
		Test: "Chi-square test of independence", Statistic: r.Statistic, DoF: float64(r.DOF), P: r.PValue,
		EffectSize: v, EffectSizes: []EffectSizeEntry{{Type: "cramers_v", Value: v}}, Stats: sm,
		Note: "Pearson 卡方独立性检验，未做连续性校正。χ²、自由度、期望频数及 p 来自 go-statistics/stats.Chi2Contingency，效应量为 Cramer's V。",
	})
}

// FisherExact 用 glycerine/fisherexact 计算 2×2 双侧检验，另报样本比值比。
func FisherExact(table [][]int) (Result, error) {
	if len(table) != 2 || len(table[0]) != 2 {
		return Result{}, fmt.Errorf("%w：Fisher 仅支持 2×2", ErrTableShape)
	}
	total, err := checkTable(table)
	if err != nil {
		return Result{}, err
	}
	a, b, c, d := table[0][0], table[0][1], table[1][0], table[1][1]
	less, greater, p, prob := fisherexact.FisherExactTest22(a, b, c, d)
	r := Result{Test: "Fisher's exact test", P: p, Stats: map[string]float64{
		keyNTotal: float64(total), "p_less": less, "p_greater": greater, "table_probability": prob,
	}, Note: "双侧 Fisher 精确检验，p 来自 glycerine/fisherexact.FisherExactTest22。"}
	if b != 0 && c != 0 {
		r.EffectSize = float64(a) * float64(d) / (float64(b) * float64(c))
		r.EffectSizes = []EffectSizeEntry{{Type: "odds_ratio", Value: r.EffectSize}}
		r.Note += " 样本 OR=ad/bc。"
	} else {
		r.Note += " OR 分母为零，不报告有限估计。"
	}
	return checked(r)
}
