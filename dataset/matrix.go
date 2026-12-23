package dataset

import (
	"fmt"

	"github.com/yn-lo/gostats/stats"
)

// 完整病例分析的三种设计。
const (
	CorrelationMatrix = "correlation"
	Regression        = "regression"
	Scale             = "scale"
)

// Correlation 保留每一对变量的原始检验及可选的族内校正值。
type Correlation struct {
	X, Y      string
	Result    stats.Result
	AdjustedP *float64 `json:"adjusted_p,omitempty"`
}

// Matrix 表示所有变量必须共用一批完整病例。
func (p Plan) Matrix() bool {
	return p.Type == CorrelationMatrix || p.Type == Regression || p.Type == Scale
}

func (p Plan) listwise(rows []Row) ([]Row, error) {
	if p.TimeBy != "" || p.GroupBy != "" || len(p.GroupOrder) > 0 || len(p.Variables) < 2 {
		return nil, fmt.Errorf("矩阵分析至少两列，不接受分组或时间点")
	}
	if p.Adjust != "" && p.Type != CorrelationMatrix {
		return nil, fmt.Errorf("仅相关矩阵支持按变量对校正")
	}
	for _, v := range p.Variables {
		if v.Type != "continuous" || v.Test != "" || v.Display != "" || v.Decimals != nil {
			return nil, fmt.Errorf("%s 仅支持连续原始变量，不接受独立检验或单项格式", v.Field)
		}
	}
	out := make([]Row, len(rows))
	for i, r := range rows {
		missing := false
		for _, v := range p.Variables {
			s, err := field(r, v.Field, i)
			if err != nil {
				return nil, err
			}
			if s == "" {
				missing = true
				continue
			}
			if _, err = numeric(s, i); err != nil {
				return nil, fmt.Errorf("%s：%w", v.Field, err)
			}
		}
		out[i] = r
		if missing {
			if p.Missing != exclude {
				return nil, fmt.Errorf("第 %d 行缺失", i+1)
			}
			out[i] = Row{}
			for _, v := range p.Variables {
				out[i][v.Field] = ""
			}
		}
	}
	return out, nil
}

func (a Analysis) matrix() (Analysis, error) {
	var cols [][]float64
	for _, m := range a.Measures {
		cols = append(cols, m.Series[0].Values)
	}
	switch a.Plan.Type {
	case Regression:
		r, err := stats.LinearModel(cols[0], cols[1:]...)
		if err != nil {
			return Analysis{}, err
		}
		a.Regression = &r
	case Scale:
		s, err := stats.ScaleAnalysis(cols...)
		if err != nil {
			return Analysis{}, err
		}
		a.Scale = &s
	case CorrelationMatrix:
		var ps []float64
		for i, x := range cols {
			for j, y := range cols[:i] {
				r, err := stats.Pearson(x, y)
				if err != nil {
					return Analysis{}, err
				}
				a.Correlations = append(a.Correlations, Correlation{X: a.Measures[i].ID, Y: a.Measures[j].ID, Result: r})
				ps = append(ps, r.P)
			}
		}
		if a.Plan.Adjust != "" {
			if len(ps) < 2 {
				return Analysis{}, fmt.Errorf("相关校正至少需要三列")
			}
			adj, err := stats.AdjustPValues(ps, a.Plan.Adjust)
			if err != nil {
				return Analysis{}, err
			}
			for i := range adj {
				a.Correlations[i].AdjustedP = &adj[i]
			}
		}
	}
	return a, nil
}
