// Package dataset 按研究方案整理样本，提供可用于论文图表的全精度指标。
package dataset

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/yn-lo/gostats/stats"
)

const exclude = "exclude"

// Categorical 标识名义分类变量。
const Categorical = "categorical"

// Row 是一条观察记录。空字符串表示显式缺失，字段不存在则为结构错误。
type Row map[string]string

// Plan 定义样本范围、分组和可选的两个配对时间点。
type Plan struct {
	Type       string     `json:"type,omitempty"`
	Adjust     string     `json:"adjust,omitempty"`
	SubjectID  string     `json:"subject_id,omitempty"`
	GroupBy    string     `json:"group_by,omitempty"`
	GroupOrder []string   `json:"group_order,omitempty"`
	TimeBy     string     `json:"time_by,omitempty"`
	TimeOrder  []string   `json:"time_order,omitempty"`
	Missing    string     `json:"missing,omitempty"`
	Variables  []Variable `json:"variables"`
}

// Variable 定义一项统计变量。空 Test 表示只做描述统计。
type Variable struct {
	Field       string   `json:"field"`
	Label       string   `json:"label,omitempty"`
	Unit        string   `json:"unit,omitempty"`
	Type        string   `json:"type"`
	Display     string   `json:"display,omitempty"`
	Decimals    *int     `json:"decimals,omitempty"`
	Levels      []string `json:"levels,omitempty"`
	Denominator string   `json:"denominator,omitempty"`
	Test        string   `json:"test,omitempty"`
}

// Analysis 保存可复用的分析结果，默认 JSON 不暴露原始观测或受试者 ID。
type Analysis struct {
	Correlations []Correlation     `json:"correlations,omitempty"`
	Regression   *stats.Regression `json:"regression,omitempty"`
	Scale        *stats.Scale      `json:"scale,omitempty"`
	Plan         Plan              `json:"plan"`
	Groups       []string          `json:"groups"`
	Measures     []Measure         `json:"measures"`
}

// Measure 表示一个变量的组间比较，或某一组内的配对比较。
type Measure struct {
	pairedDesign bool
	AdjustedP    *float64 `json:"adjusted_p,omitempty"`
	Estimate     *float64 `json:"estimate,omitempty"`
	Variable
	ID      string        `json:"id"`
	Arm     string        `json:"arm,omitempty"`
	Overall *Series       `json:"overall,omitempty"`
	Series  []Series      `json:"series"`
	Result  *stats.Result `json:"result,omitempty"`
}

// Series 为一组或一个时间点的指标。Values 与 Rows 仅供进程内绘图使用。
type Series struct {
	Name   string             `json:"name"`
	Raw    map[string]float64 `json:"raw"`
	Levels []Level            `json:"levels,omitempty"`
	Values []float64          `json:"-"`
	Rows   []int              `json:"-"`
}

// Level 包含频数、分母和百分比。
type Level struct {
	Name string             `json:"name"`
	Raw  map[string]float64 `json:"raw"`
}

type subject struct {
	arm    string
	visits [2]int
}

func field(row Row, key string, i int) (string, error) {
	v, ok := row[key]
	if !ok {
		return "", fmt.Errorf("第 %d 行缺字段 %q", i+1, key)
	}
	return strings.TrimSpace(v), nil
}

func keyValue(row Row, key string, i int) (string, error) {
	if key == "" {
		return "", nil
	}
	s, err := field(row, key, i)
	if err == nil && s == "" {
		err = fmt.Errorf("第 %d 行 %s 不能为空", i+1, key)
	}
	return s, err
}

func (p Plan) index(rows []Row) ([]subject, []string, error) {
	var people []subject
	var groups []string
	seen := map[string]int{}
	for i, row := range rows {
		arm, err := keyValue(row, p.GroupBy, i)
		if err != nil {
			return nil, nil, err
		}
		if !slices.Contains(groups, arm) {
			groups = append(groups, arm)
		}
		id, err := keyValue(row, p.SubjectID, i)
		if err != nil {
			return nil, nil, err
		}
		if p.SubjectID == "" {
			id = strconv.Itoa(i)
		}
		slot := 0
		if p.TimeBy != "" {
			v, e := keyValue(row, p.TimeBy, i)
			if e != nil {
				return nil, nil, e
			}
			slot = slices.Index(p.TimeOrder, v)
			if slot < 0 {
				return nil, nil, fmt.Errorf("第 %d 行时间点 %q 未在 time_order 声明", i+1, v)
			}
		}
		j, ok := seen[id]
		if !ok {
			j = len(people)
			seen[id] = j
			people = append(people, subject{arm, [2]int{-1, -1}})
		}
		if people[j].arm != arm || people[j].visits[slot] != -1 {
			return nil, nil, fmt.Errorf("第 %d 行受试者跨组或同一时间重复", i+1)
		}
		people[j].visits[slot] = i
	}
	if len(p.GroupOrder) > 0 {
		if !sameMembers(groups, p.GroupOrder) {
			return nil, nil, fmt.Errorf("group_order 必须恰好覆盖所有组且不重复")
		}
		groups = slices.Clone(p.GroupOrder)
	}
	return people, groups, nil
}

func sameMembers(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func (p Plan) validate() error {
	if len(p.Variables) == 0 {
		return fmt.Errorf("variables 不能为空")
	}
	if p.Missing != "" && p.Missing != "reject" && p.Missing != exclude {
		return fmt.Errorf("missing 仅支持 reject 或 exclude")
	}
	if p.TimeBy == "" && len(p.TimeOrder) > 0 {
		return fmt.Errorf("time_order 缺少 time_by")
	}
	if p.TimeBy != "" && (p.SubjectID == "" || len(p.TimeOrder) != 2 || p.TimeOrder[0] == p.TimeOrder[1] || p.TimeOrder[0] == "" || p.TimeOrder[1] == "") {
		return fmt.Errorf("配对需 subject_id 和两个不同的 time_order 值")
	}
	keys := map[string]bool{}
	for _, key := range []string{p.SubjectID, p.GroupBy, p.TimeBy} {
		if key == "" {
			continue
		}
		if keys[key] {
			return fmt.Errorf("研究设计字段 %q 重复", key)
		}
		keys[key] = true
	}
	for _, v := range p.Variables {
		if strings.TrimSpace(v.Field) == "" || keys[v.Field] {
			return fmt.Errorf("字段 %q 为空、重复或单位冲突", v.Field)
		}
		keys[v.Field] = true
	}
	return nil
}

// Analyze 以声明的组序（默认首次出现顺序）组织样本。配对差值固定为后减前。
func Analyze(p Plan, rows []Row) (Analysis, error) {
	if len(rows) == 0 {
		return Analysis{}, stats.ErrEmpty
	}
	if err := p.validate(); err != nil {
		return Analysis{}, err
	}

	people, groups, err := p.index(rows)
	if err != nil {
		return Analysis{}, err
	}
	if err = p.design(len(groups)); err != nil {
		return Analysis{}, err
	}
	a := Analysis{Plan: p, Groups: groups}
	if p.Matrix() {
		rows, err = p.listwise(rows)
		if err != nil {
			return Analysis{}, err
		}
	}
	for _, v := range p.Variables {
		ms, err := p.measure(v, people, groups, rows)
		if err != nil {
			return Analysis{}, fmt.Errorf("%s：%w", v.Field, err)
		}
		a.Measures = append(a.Measures, ms...)
	}
	if p.Matrix() {
		return a.matrix()
	}
	if p.Adjust != "" {
		if err := a.adjust(); err != nil {
			return Analysis{}, err
		}
	}
	return a, nil
}

func (p Plan) measure(v Variable, people []subject, groups []string, rows []Row) ([]Measure, error) {
	if v.Label == "" {
		v.Label = v.Field
	}
	if v.Decimals != nil && (*v.Decimals < 0 || *v.Decimals > 10) {
		return nil, fmt.Errorf("decimals 应在 0 到 10 之间")
	}
	switch v.Type {
	case "continuous":
		if v.Denominator != "" || len(v.Levels) > 0 {
			return nil, fmt.Errorf("连续值不支持 levels、denominator")
		}
		if v.Display == "" {
			v.Display = "{mean} ± {sd}"
		}
	case Categorical:
		if p.TimeBy != "" || v.Unit != "" {
			return nil, fmt.Errorf("分类变量暂不支持配对或单位")
		}
		if v.Display == "" {
			v.Display = "{count} ({percent}%)"
		}
		if v.Denominator == "" {
			v.Denominator = "group_valid"
		}
		if v.Denominator != "group_valid" && v.Denominator != "group_total" {
			return nil, fmt.Errorf("未知百分比分母 %q", v.Denominator)
		}
		if strings.Contains(v.Display, "{percent}") && !strings.Contains(v.Display, "{count}") {
			return nil, fmt.Errorf("百分比须同时提供 {count}")
		}
	default:
		return nil, fmt.Errorf("type 需要 continuous 或 categorical")
	}
	if p.TimeBy != "" {
		return p.visits(v, people, groups, rows)
	}
	m, err := p.independent(v, people, groups, rows)
	if err != nil {
		return nil, err
	}
	return []Measure{m}, nil
}

func numeric(s string, i int) (float64, error) {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(x, 0) || math.IsNaN(x) {
		return 0, fmt.Errorf("第 %d 行需要有限数值", i+1)
	}
	return x, nil
}

func (p Plan) independent(v Variable, people []subject, groups []string, rows []Row) (Measure, error) {
	m := Measure{Variable: v, ID: v.Field, Series: make([]Series, len(groups))}
	counts := make([]map[string]int, len(groups)+1)
	totals := make([]int, len(counts))
	for i := range counts {
		counts[i] = map[string]int{}
	}
	for i, g := range groups {
		m.Series[i].Name = g
	}
	var overall Series
	all := len(groups)
	for _, person := range people {
		i := person.visits[0]
		value, err := field(rows[i], v.Field, i)
		if err != nil {
			return m, err
		}
		j := slices.Index(groups, person.arm)
		totals[j]++
		totals[all]++
		if value == "" {
			if p.Missing != exclude {
				return m, fmt.Errorf("第 %d 行观测缺失", i+1)
			}
			continue
		}
		if v.Type == Categorical {
			counts[j][value]++
			counts[all][value]++
			continue
		}
		x, err := numeric(value, i)
		if err != nil {
			return m, err
		}
		s := &m.Series[j]
		s.Values = append(s.Values, x)
		s.Rows = append(s.Rows, i)
		overall.Values = append(overall.Values, x)
	}
	if v.Type == Categorical {
		var labels []string
		for name := range counts[all] {
			labels = append(labels, name)
		}
		slices.Sort(labels)
		if len(v.Levels) == 0 {
			m.Levels = labels
		} else if !sameMembers(labels, v.Levels) {
			return m, fmt.Errorf("levels 必须恰好覆盖观察到的分类且不重复")
		}
	}
	for j := range m.Series {
		if err := m.summarize(&m.Series[j], totals[j], counts[j]); err != nil {
			return m, fmt.Errorf("组 %q：%w", groups[j], err)
		}
	}
	if p.GroupBy != "" {
		if err := m.summarize(&overall, totals[all], counts[all]); err != nil {
			return m, err
		}
		m.Overall = &overall
	}
	err := m.compare()
	return m, err
}

func (p Plan) paired(v Variable, people []subject, groups []string, rows []Row) ([]Measure, error) {
	var out []Measure
	for _, arm := range groups {
		m := Measure{Variable: v, ID: v.Field, Arm: arm, pairedDesign: true, Series: []Series{{Name: p.TimeOrder[0]}, {Name: p.TimeOrder[1]}, {Name: "Δ"}}}
		if arm != "" {
			m.ID += ":" + arm
		}
		total := 0
		for _, person := range people {
			if person.arm != arm {
				continue
			}
			total++
			values, ok, err := pair(person, rows, v.Field)
			if err != nil {
				return nil, err
			}
			if !ok {
				if p.Missing != exclude {
					return nil, fmt.Errorf("受试者缺少时间点或配对观测")
				}
				continue
			}
			for j, x := range values {
				m.Series[j].Rows = append(m.Series[j].Rows, person.visits[0])
				m.Series[j].Values = append(m.Series[j].Values, x)
			}
		}
		for j := range m.Series {
			if err := m.summarize(&m.Series[j], total, nil); err != nil {
				return nil, err
			}
		}
		if err := m.compare(); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func pair(person subject, rows []Row, key string) ([3]float64, bool, error) {
	var values [3]float64
	complete := true
	for j, i := range person.visits {
		if i < 0 {
			complete = false
			continue
		}
		s, err := field(rows[i], key, i)
		if err != nil {
			return values, false, err
		}
		if s == "" {
			complete = false
			continue
		}
		values[j], err = numeric(s, i)
		if err != nil {
			return values, false, err
		}
	}
	values[2] = values[1] - values[0]
	if math.IsInf(values[2], 0) {
		return values, false, fmt.Errorf("配对差值超出范围")
	}
	return values, complete, nil
}

func (p Plan) visits(v Variable, people []subject, groups []string, rows []Row) ([]Measure, error) {
	if p.Type == Change {
		return p.change(v, people, groups, rows)
	}
	return p.paired(v, people, groups, rows)
}

// 空类型仅兼容原有 Go 调用方，此时通过时间字段识别配对设计。
func (p Plan) design(groups int) error {
	switch p.Type {
	case "":
		return nil
	case CorrelationMatrix, Regression, Scale, "metrics", "baseline", "descriptive", "comparison", "paired", Change:
	default:
		return fmt.Errorf("未知分析类型 %q", p.Type)
	}
	if (p.Type == "paired" || p.Type == Change) != (p.TimeBy != "") {
		return fmt.Errorf("paired/change 和 time_by 必须同时配置")
	}
	if p.Type == Change && (len(p.GroupOrder) != 2 || p.GroupBy == "") {
		return fmt.Errorf("change 须指定两组的 group_order")
	}
	if p.Type == "comparison" && groups < 2 {
		return fmt.Errorf("comparison 需要至少两组")
	}
	return nil
}
