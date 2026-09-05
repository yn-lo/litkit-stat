package stats

import (
	"fmt"

	"github.com/glycerine/fisherexact"
	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

// 本文件封装分类变量检验。算源归属：
//   - 卡方独立性 ← gonum stat.ChiSquare + distuv.ChiSquared（求 p）
//   - Fisher 精确 ← glycerine/fisherexact

// ChiSquareTest 卡方独立性检验（r×c 列联表，未做连续性校正）。
// 期望频数由边际合计按定义计算；χ² 统计量由 gonum stat.ChiSquare 计算，
// p 值由 gonum distuv.ChiSquared 生存函数计算。
func ChiSquareTest(table [][]int) (Result, error) {
	r := len(table)
	if r < 2 {
		return Result{}, fmt.Errorf("%w：列联表至少需要两行", ErrTableShape)
	}
	c := len(table[0])
	if c < 2 {
		return Result{}, fmt.Errorf("%w：列联表至少需要两列", ErrTableShape)
	}
	rowTot := make([]float64, r)
	colTot := make([]float64, c)
	obs := make([]float64, 0, r*c)
	var grand float64
	for i := 0; i < r; i++ {
		if len(table[i]) != c {
			return Result{}, fmt.Errorf("%w：列联表各行长度不一致", ErrTableShape)
		}
		for j := 0; j < c; j++ {
			v := float64(table[i][j])
			obs = append(obs, v)
			rowTot[i] += v
			colTot[j] += v
			grand += v
		}
	}
	if grand == 0 {
		return Result{}, fmt.Errorf("%w：列联表总计数为 0", ErrTableShape)
	}
	exp := make([]float64, len(obs))
	idx := 0
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			exp[idx] = rowTot[i] * colTot[j] / grand
			if exp[idx] <= 0 {
				return Result{}, fmt.Errorf("%w：期望频数为 0（某行/列合计为 0）", ErrTableShape)
			}
			idx++
		}
	}
	chi := stat.ChiSquare(obs, exp)
	df := float64((r - 1) * (c - 1))
	return Result{
		Test:      "Chi-square test of independence",
		Statistic: chi,
		DoF:       df,
		P:         distuv.ChiSquared{K: df}.Survival(chi),
		Note:      "卡方独立性检验（r×c 列联表，未做连续性校正）；χ²/p 由 gonum stat.ChiSquare + distuv.ChiSquared 计算。",
	}, nil
}

// FisherExact Fisher 精确检验（2×2 列联表，双侧）。
// p 由 glycerine/fisherexact FisherExactTest22 计算，与 R fisher.test 一致。
func FisherExact(table [][]int) (Result, error) {
	if len(table) != 2 || len(table[0]) != 2 || len(table[1]) != 2 {
		return Result{}, fmt.Errorf("%w：Fisher 精确检验仅支持 2×2 列联表", ErrTableShape)
	}
	_, _, p, _ := fisherexact.FisherExactTest22(table[0][0], table[0][1], table[1][0], table[1][1])
	return Result{
		Test: "Fisher's exact test",
		P:    p,
		Note: "Fisher 精确检验（2×2，双侧）；p 由 glycerine/fisherexact FisherExactTest22 计算（与 R fisher.test 一致）。",
	}, nil
}
