package table

import (
	"fmt"

	"github.com/yn-lo/gostats/dataset"
)

func modelTable(a dataset.Analysis, o Options) (Table, error) {
	s := o.Style
	if len(o.Columns) > 0 {
		return Table{}, fmt.Errorf("矩阵、量表和模型使用固定列")
	}
	t := Table{Title: o.Title, Compact: s.Preset == compact}
	if t.Title == "" {
		t.Title = s.Text("统计结果", "Statistical summary")
	}
	n := a.Measures[0].Series[0].Raw
	t.Notes = []string{fmt.Sprintf(s.Text("完整病例 %.0f/%.0f，排除 %.0f", "Complete cases %.0f/%.0f, excluded %.0f"), n["valid"], n["n"], n["missing"])}
	labels := make([]string, len(a.Measures))
	for i, m := range a.Measures {
		labels[i] = m.Label
		if m.Unit != "" {
			labels[i] += " (" + m.Unit + ")"
		}
	}
	d := 3
	if s.Decimals != nil {
		d = *s.Decimals
	}
	num := func(x float64) string { return fmt.Sprintf("%.*f", d, x) }
	ci := func(x [2]float64) string { return "[" + num(x[0]) + ", " + num(x[1]) + "]" }
	switch {
	case a.Regression != nil:
		r := a.Regression
		t.Headers = []string{s.Text("预测变量", "Predictor"), "B", "SE", "t", "P", "95% CI"}
		t.Notes = append(t.Notes, "OLS · "+s.Text("因变量", "Outcome")+" "+labels[0]+" · R² = "+num(r.RSquared)+" · "+s.Text("调整 R²", "Adjusted R²")+" = "+num(r.AdjustedRSquared))
		labels[0] = s.Text("截距", "Intercept")
		for i, b := range r.Terms {
			t.Rows = append(t.Rows, Row{Source: fmt.Sprintf("regression.Terms[%d]", i), Label: labels[i], Cells: []string{num(b.Estimate), num(b.SE), num(b.T), s.PValue(b.P), ci(b.CI)}})
		}
	case a.Scale != nil:
		r := a.Scale
		t.Headers = []string{s.Text("条目", "Item"), s.Text("均值", "Mean"), "SD", s.Text("校正题总相关", "Item-rest r"), s.Text("删题后 α", "α if deleted")}
		for i, b := range r.Items {
			t.Rows = append(t.Rows, Row{Source: a.Measures[i].ID, Label: labels[i], Cells: []string{num(b.Mean), num(b.SD), num(b.ItemRestCorrelation), num(b.AlphaIfDeleted)}})
		}
		t.Notes = append(t.Notes, "Cronbach α = "+num(r.Alpha)+" · 95% CI "+ci(r.CI)+" · "+s.Text("标准化 α", "Standardized α")+" = "+num(r.StandardizedAlpha),
			fmt.Sprintf("Bartlett χ²(%g) = %s · P %s", r.Bartlett.DoF, num(r.Bartlett.Statistic), s.PValue(r.Bartlett.P)),
			s.Text("球形检验仅供评估因子分析适用性。", "Sphericity alone cannot establish validity."))
	case len(a.Correlations) > 0:
		t.Headers = append([]string{"Pearson"}, labels...)
		k := 0
		for i, m := range a.Measures {
			row := Row{Label: labels[i], Source: m.ID, Cells: make([]string, len(labels))}
			row.Cells[i] = "1"
			for j := 0; j < i; j++ {
				pair := a.Correlations[k]
				k++
				p := pair.Result.P
				if pair.AdjustedP != nil {
					p = *pair.AdjustedP
				}
				row.Cells[j] = num(pair.Result.Statistic) + " (" + s.PValue(p) + ")"
			}
			t.Rows = append(t.Rows, row)
		}
		t.Notes = append(t.Notes, s.Text("下三角为 Pearson r（双侧 P）", "Lower triangle shows Pearson r (two-sided P)"))
		if a.Plan.Adjust != "" {
			t.Notes = append(t.Notes, s.Text("对所有唯一变量对校正", "Adjusted across all unique pairs")+" · "+a.Plan.Adjust)
		}
	default:
		return Table{}, fmt.Errorf("缺少模型结果")
	}
	return t, t.validateText()
}
