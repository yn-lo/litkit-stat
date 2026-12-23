// Package table 将同一份分析结果组织为可编辑的论文统计表。
package table

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/yn-lo/gostats/dataset"
	"github.com/yn-lo/gostats/stats"
)

// Options 只控制显示，不触发统计推断。
type Options struct {
	Title   string   `json:"title,omitempty"`
	Columns []string `json:"columns,omitempty"`
	Style   Style    `json:"style,omitempty"`
}

// Style 定义三线表语言及数字格式。
type Style struct {
	Preset   string `json:"preset,omitempty"`
	Decimals *int   `json:"decimals,omitempty"`
	dataset.DisplayStyle
}

// Table 的 Headers 包含首列标题，Rows 的首列保存在 Label。
type Table struct {
	Compact   bool     `json:"compact,omitempty"`
	Title     string   `json:"title"`
	Headers   []string `json:"headers"`
	Rows      []Row    `json:"rows"`
	Notes     []string `json:"notes"`
	BandStart int      `json:"band_start"`
	BandSize  int      `json:"band_size"`
	BandTitle string   `json:"band_title"`
}

// Row 通过 Source 引用全精度 Measure，分类的整体检验只写在父行。
type Row struct {
	Source string   `json:"source"`
	Label  string   `json:"label"`
	Detail bool     `json:"detail,omitempty"`
	Cells  []string `json:"cells"`
}

const (
	compact     = "journal_compact"
	colGroups   = "groups"
	colOverall  = "overall"
	colAdjusted = "adjusted_p"
	colEstimate = "estimate"
	colP        = "p_value"
	empty       = "—"
)

func (s Style) validate() error {
	if s.Preset != "" && s.Preset != "three_line" && s.Preset != compact {
		return fmt.Errorf("未知表格预设 %q", s.Preset)
	}
	if n := s.Decimals; n != nil && (*n < 0 || *n > 10) {
		return fmt.Errorf("表格精度须在 0 到 10 之间")
	}
	return s.Validate()
}

func (s Style) digits(v dataset.Variable) int {
	if v.Decimals != nil {
		return *v.Decimals
	}
	if s.Decimals != nil {
		return *s.Decimals
	}
	return 2
}

// Build 保留列顺序、组序和来源，检查表格与当前研究设计是否兼容。
func Build(a dataset.Analysis, o Options) (Table, error) {
	if len(a.Measures) == 0 || len(a.Measures[0].Series) == 0 {
		return Table{}, stats.ErrEmpty
	}
	s := o.Style
	if err := s.validate(); err != nil {
		return Table{}, err
	}
	if a.Plan.Matrix() {
		return modelTable(a, o)
	}
	if len(o.Columns) == 0 {
		o.Columns = []string{colGroups}
		if slices.ContainsFunc(a.Measures, func(m dataset.Measure) bool { return m.Result != nil }) {
			o.Columns = append(o.Columns, "statistic", colP)
		}
	}
	t := Table{Compact: s.Preset == compact, Title: o.Title, Headers: []string{s.Text("项目", "Variable")}, BandTitle: s.Text("分组", "Groups")}
	if t.Title == "" {
		t.Title = s.Text("统计结果", "Statistical summary")
	}
	if a.Plan.Adjust != "" {
		if !slices.Contains(o.Columns, colAdjusted) {
			o.Columns = append(slices.Clone(o.Columns), colAdjusted)
		}
		t.Notes = append(t.Notes, s.Text("校正范围为本表全部检验，区间未校正", "Adjustment across all tests in this table, unadjusted intervals")+" ("+a.Plan.Adjust+")")
	} else if slices.Contains(o.Columns, colAdjusted) {
		return Table{}, fmt.Errorf("adjusted_p 需要 adjust")
	}
	if a.Plan.Type == dataset.Change {
		t.Notes = append(t.Notes, s.Text("Δ 为后减前，组间均值差方向", "Δ = second minus first. Group contrast")+" "+a.Groups[0]+" − "+a.Groups[1])
	}
	paired := a.Plan.TimeBy != "" && a.Plan.Type != dataset.Change
	if paired {
		t.BandTitle = s.Text("配对测量", "Paired measurements")
		t.Notes = append(t.Notes, s.Text("Δ 为后减前，检验仅比较组内配对变化。", "Δ = second minus first. Tests compare within-group pairs."))
	}
	if err := t.headers(a.Measures, o, paired); err != nil {
		return Table{}, err
	}
	for _, m := range a.Measures {
		if len(m.Series) != len(a.Measures[0].Series) {
			return Table{}, fmt.Errorf("组数不一致")
		}
		if err := t.add(m, o, paired); err != nil {
			return Table{}, fmt.Errorf("%s：%w", m.ID, err)
		}
	}
	if err := t.validateText(); err != nil {
		return Table{}, err
	}
	return t, nil
}

func (t Table) validateText() error {
	check := func(v string) bool {
		return strings.ContainsFunc(v, func(r rune) bool { return r < 32 || r == 0xfffe || r == 0xffff })
	}
	invalid := check(t.Title) || slices.ContainsFunc(t.Headers, check) || slices.ContainsFunc(t.Notes, check)
	for _, r := range t.Rows {
		invalid = invalid || check(r.Label) || slices.ContainsFunc(r.Cells, check)
	}
	if invalid {
		return fmt.Errorf("表格文字含非法控制字符")
	}
	return nil
}

func (t *Table) headers(measures []dataset.Measure, o Options, paired bool) error {
	m := measures[0]
	s := o.Style
	names := map[string]string{colAdjusted: s.Text("校正 P", "Adjusted P"), colOverall: s.Text("总体", "Overall"), "statistic": s.Text("统计量", "Statistic"), colP: "P", "effect_size": s.Text("效应量", "Effect size"), "ci": "95% CI", "test": s.Text("检验", "Test"), "df": "df"}
	if slices.ContainsFunc(measures, func(m dataset.Measure) bool { return m.Estimate != nil }) {
		names[colEstimate] = s.Text("均值差", "Mean difference")
	}
	for i, col := range o.Columns {
		if slices.Contains(o.Columns[:i], col) {
			return fmt.Errorf("列重复 %q", col)
		}
		if col == colGroups {
			t.BandStart = len(t.Headers)
			t.BandSize = len(m.Series)
			for _, series := range m.Series {
				name := series.Name
				if name == "" {
					name = names[colOverall]
				}
				if !paired {
					name += fmt.Sprintf(" (n=%.0f)", series.Raw["n"])
				}
				t.Headers = append(t.Headers, name)
			}
			continue
		}
		name, ok := names[col]
		if !ok && slices.ContainsFunc(measures, func(m dataset.Measure) bool { _, found := namedResult(col, m.Result); return found }) {
			_, name, ok = strings.Cut(col, ":")
		}
		if !ok || col == colOverall && m.Overall == nil {
			return fmt.Errorf("未知或不适用的列 %q", col)
		}
		if col == colOverall {
			name += fmt.Sprintf(" (n=%.0f)", m.Overall.Raw["n"])
		}
		t.Headers = append(t.Headers, name)
	}
	if t.BandSize == 0 {
		return fmt.Errorf("请在 columns 中包含 groups")
	}
	return nil
}

func (t *Table) add(m dataset.Measure, o Options, paired bool) error {
	s := o.Style
	label := m.Label
	if m.Unit != "" {
		label += " (" + m.Unit + ")"
	}
	if m.Arm != "" {
		label += " · " + m.Arm
	}
	for level := -1; level < len(m.Levels); level++ {
		row := Row{Source: m.ID, Label: label, Detail: level >= 0}
		if row.Detail {
			row.Label = m.Levels[level]
		}
		for _, col := range o.Columns {
			switch col {
			case colOverall, colGroups:
				series := m.Series
				if col == colOverall {
					if m.Overall == nil {
						return fmt.Errorf("无总体列")
					}
					series = []dataset.Series{*m.Overall}
				}
				for _, g := range series {
					text, err := summary(m, g, level, s.digits(m.Variable))
					if err != nil {
						return err
					}
					row.Cells = append(row.Cells, text)
				}
			default:
				text := ""
				if !row.Detail {
					text = s.result(col, m)
				}
				row.Cells = append(row.Cells, text)
			}
		}
		t.Rows = append(t.Rows, row)
	}
	t.footnote(m, s, label, paired, slices.Contains(o.Columns, "ci"))
	return nil
}

func (t *Table) footnote(m dataset.Measure, s Style, label string, paired, ci bool) {
	var notes []string
	switch m.Display {
	case "{mean} ± {sd}":
		notes = append(notes, s.Text("均值 ± 标准差", "Mean ± SD"))
	case "{median} ({q1}, {q3})":
		notes = append(notes, s.Text("中位数（Q1，Q3），经验分位数", "Median (Q1, Q3), empirical quantiles"))
	}
	if m.Result != nil {
		notes = append(notes, m.Result.Test)
		if ci && m.Result.CI != nil {
			name := s.Text("均值差", "mean difference")
			switch m.Result.Test {
			case "Mann-Whitney U test":
				name = s.Text("位置差", "location shift")
			case "Wilcoxon signed-rank test":
				name = s.Text("配对差值的伪中位数", "pseudomedian of differences")
			}
			order := "Δ"
			if !paired && len(m.Series) == 2 {
				order = m.Series[0].Name + " − " + m.Series[1].Name
			}
			notes = append(notes, "95% CI ("+name+", "+order+")")
		}
	}
	if m.Type == dataset.Categorical && strings.Contains(m.Display, "{percent}") {
		denominator := s.Text("百分比分母为组内有效人数", "% of valid observations")
		if m.Denominator == "group_total" {
			denominator = s.Text("百分比分母为组内总人数", "% of all observations")
		}
		notes = append(notes, denominator)
	}
	for _, g := range m.Series {
		if g.Raw["missing"] > 0 || paired {
			name := g.Name
			if paired {
				name = s.Text("完整配对", "Pairs")
			} else if name == "" {
				name = s.Text("总体", "Overall")
			}
			notes = append(notes, fmt.Sprintf(s.Text("%s 有效 %.0f/%.0f，缺失 %.0f", "%s valid %.0f/%.0f, missing %.0f"), name, g.Raw["valid"], g.Raw["n"], g.Raw["missing"]))
			if paired {
				break
			}
		}
	}
	if len(notes) > 0 {
		t.Notes = append(t.Notes, label+" · "+strings.Join(notes, ", "))
	}
}

func summary(m dataset.Measure, g dataset.Series, level, digits int) (string, error) {
	if level < 0 && m.Type == dataset.Categorical {
		return "", nil
	}
	raw := g.Raw
	if level >= 0 {
		if level >= len(g.Levels) {
			return "", fmt.Errorf("分类层级不完整")
		}
		raw = g.Levels[level].Raw
	}
	return dataset.Format(m.Display, raw, digits)
}

func (s Style) result(col string, m dataset.Measure) string {
	r := m.Result
	if r == nil {
		return empty
	}
	if v, ok := namedResult(col, r); ok {
		return fmt.Sprintf("%.3f", v)
	}
	switch col {
	case colAdjusted:
		if m.AdjustedP != nil {
			return s.PValue(*m.AdjustedP)
		}
	case colEstimate:
		if m.Estimate != nil {
			return fmt.Sprintf("%.3f", *m.Estimate)
		}
	case colP:
		return s.PValue(r.P)
	case "statistic":
		if r.Test != "Fisher's exact test" {
			return fmt.Sprintf("%.3f", r.Statistic)
		}
	case "test":
		return r.Test
	case "df":
		if df, ok := r.Stats["df_within"]; ok {
			return fmt.Sprintf("%g, %g", r.DoF, df)
		}
		if r.DoF != 0 {
			return strconv.FormatFloat(r.DoF, 'f', 2, 64)
		}
	case "effect_size":
		if len(r.EffectSizes) > 0 {
			return fmt.Sprintf("%s %.3f", r.EffectSizes[0].Type, r.EffectSizes[0].Value)
		}
	case "ci":
		if r.CI != nil {
			return fmt.Sprintf("[%.3f, %.3f]", r.CI[0], r.CI[1])
		}
	}
	return empty
}

// 只允许选择算源已返回的具名统计量与效应量。
func namedResult(col string, r *stats.Result) (float64, bool) {
	if r == nil {
		return 0, false
	}
	kind, key, _ := strings.Cut(col, ":")
	switch kind {
	case "stat":
		v, ok := r.Stats[key]
		return v, ok
	case "effect":
		for _, e := range r.EffectSizes {
			if e.Type == key {
				return e.Value, true
			}
		}
	}
	return 0, false
}
