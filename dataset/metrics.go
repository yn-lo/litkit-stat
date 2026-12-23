package dataset

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/yn-lo/gostats/stats"
)

// Format 只解析 {指标名}，在展示时舍入，计数始终显示为整数。
func Format(pattern string, raw map[string]float64, decimals int) (string, error) {
	if decimals < 0 || decimals > 10 {
		return "", fmt.Errorf("精度必须在 0 到 10 之间")
	}
	var out strings.Builder
	found := false
	for {
		prefix, rest, open := strings.Cut(pattern, "{")
		if strings.Contains(prefix, "}") {
			return "", fmt.Errorf("多余的 }")
		}
		out.WriteString(prefix)
		if !open {
			break
		}
		name, tail, ok := strings.Cut(rest, "}")
		v, exists := raw[name]
		if !ok || !exists || name == "" {
			return "", fmt.Errorf("无效或不适用的指标 {%s}", name)
		}
		digits := decimals
		switch name {
		case "n", "valid", "missing", "count", "denominator":
			digits = 0
		}
		out.WriteString(strconv.FormatFloat(v, 'f', digits, 64))
		found = true
		pattern = tail
	}
	if !found {
		return "", fmt.Errorf("display 必须包含指标占位符")
	}
	return out.String(), nil
}

func (m Measure) summarize(s *Series, total int, counts map[string]int) error {
	raw := map[string]float64{"n": float64(total)}
	s.Raw = raw
	valid := len(s.Values)
	for _, n := range counts {
		valid += n
	}
	raw["valid"] = float64(valid)
	raw["missing"] = float64(total - valid)
	if m.Type == Categorical {
		denom := valid
		if m.Denominator == "group_total" {
			denom = total
		}
		if denom == 0 {
			return fmt.Errorf("百分比分母为零")
		}
		for _, level := range m.Levels {
			n := float64(counts[level])
			values := map[string]float64{"n": raw["n"], "valid": raw["valid"], "missing": raw["missing"], "count": n, "denominator": float64(denom), "percent": 100 * n / float64(denom)}
			if _, err := Format(m.Display, values, 2); err != nil {
				return err
			}
			s.Levels = append(s.Levels, Level{level, values})
		}
		if len(s.Levels) == 0 {
			return fmt.Errorf("没有可用分类")
		}
		return nil
	}
	if valid == 1 {
		for _, key := range []string{"min", "max", "mean", "median", "q1", "q3"} {
			raw[key] = s.Values[0]
		}
		raw["iqr"] = 0
	} else {
		d, err := stats.Describe(s.Values)
		if err != nil {
			return err
		}
		raw["mean"], raw["sd"], raw["median"] = d.Mean, d.SD, d.Median
		raw["q1"], raw["q3"], raw["iqr"] = d.Q1, d.Q3, d.IQR
		raw["min"], raw["max"] = d.Min, d.Max
	}
	_, err := Format(m.Display, raw, 2)
	return err
}

func (m *Measure) compare() error {
	if m.Test == "" {
		return nil
	}
	r, err := m.run()
	if err != nil {
		return fmt.Errorf("%s：%w", m.Test, err)
	}
	m.Result = &r
	return nil
}

func (m Measure) run() (stats.Result, error) {
	if m.Type == Categorical {
		counts := make([][]int, len(m.Series))
		for i, s := range m.Series {
			for _, level := range s.Levels {
				counts[i] = append(counts[i], int(level.Raw["count"]))
			}
		}
		switch m.Test {
		case "chi2":
			return stats.ChiSquareTest(counts)
		case "fisher":
			return stats.FisherExact(counts)
		}
		return stats.Result{}, fmt.Errorf("分类变量可选 chi2 或 fisher")
	}
	samples := make([][]float64, len(m.Series))
	for i, s := range m.Series {
		samples[i] = s.Values
	}
	if m.pairedDesign {
		switch m.Test {
		case "paired":
			return stats.PairedTTest(samples[1], samples[0])
		case "wilcoxon":
			return stats.WilcoxonSignedRank(samples[1], samples[0])
		}
		return stats.Result{}, fmt.Errorf("配对数据可选 paired 或 wilcoxon")
	}
	switch m.Test {
	case "anova":
		return stats.OneWayANOVA(samples...)
	case "kruskal":
		return stats.KruskalWallis(samples...)
	}
	if len(samples) != 2 {
		return stats.Result{}, fmt.Errorf("需要两个独立组")
	}
	switch m.Test {
	case "auto", "analyze":
		return stats.Analyze(samples[0], samples[1])
	case "ttest":
		return stats.IndependentTTest(samples[0], samples[1])
	case "welch":
		return stats.WelchTTest(samples[0], samples[1])
	case "mwu":
		return stats.MannWhitneyUTest(samples[0], samples[1])
	case "ks":
		return stats.TwoSampleKS(samples[0], samples[1])
	}
	return stats.Result{}, fmt.Errorf("未知或不适用的连续变量检验")
}

// DisplayStyle 在统计表和图中共享语言、p 值精度及报告阈值。
type DisplayStyle struct {
	PDecimals  *int     `json:"p_decimals,omitempty"`
	PThreshold *float64 `json:"p_threshold,omitempty"`
	Language   string   `json:"language,omitempty"`
}

// Text 按当前语言选择显示文本。
func (s DisplayStyle) Text(zh, en string) string {
	if s.Language == "en" {
		return en
	}
	return zh
}

// Validate 检查语言和报告精度。
func (s DisplayStyle) Validate() error {
	if s.Language != "" && s.Language != "zh-CN" && s.Language != "en" {
		return fmt.Errorf("language 需为 zh-CN 或 en")
	}
	if n := s.PDecimals; n != nil {
		if *n < 1 || *n > 10 {
			return fmt.Errorf("p_decimals 应在 1 到 10 之间")
		}
	}
	if p := s.PThreshold; p != nil && (!(*p > 0 && *p < 1) || *p < math.Pow10(-s.pDigits())) {
		return fmt.Errorf("p_threshold 必须在 (0,1) 内且与 p_decimals 匹配")
	}
	return nil
}

func (s DisplayStyle) pDigits() int {
	if s.PDecimals != nil {
		return *s.PDecimals
	}
	return 3
}

// PValue 比较未舍入的 p 值并按配置输出。
func (s DisplayStyle) PValue(p float64) string {
	digits := s.pDigits()
	threshold := math.Pow10(-digits)
	if s.PThreshold != nil {
		threshold = *s.PThreshold
	}
	if p < threshold {
		return "<" + strconv.FormatFloat(threshold, 'f', -1, 64)
	}
	return strconv.FormatFloat(p, 'f', digits, 64)
}

// Change 指定两组完整配对变化量的独立比较。
const Change = "change"

func (p Plan) change(v Variable, people []subject, groups []string, rows []Row) ([]Measure, error) {
	if v.Test != "welch" && v.Test != "ttest" {
		return nil, fmt.Errorf("两组均值变化比较须显式指定 welch 或 ttest")
	}
	within := v
	within.Test = ""
	pairs, err := p.paired(within, people, groups, rows)
	if err != nil {
		return nil, err
	}
	m := Measure{Variable: v, ID: v.Field}
	m.Label = "Δ " + m.Label
	overall := Series{}
	total := 0
	for _, arm := range pairs {
		g := arm.Series[2]
		g.Name = arm.Arm
		m.Series = append(m.Series, g)
		total += int(g.Raw["n"])
		overall.Values = append(overall.Values, g.Values...)
	}
	if err = m.summarize(&overall, total, nil); err != nil {
		return nil, err
	}
	m.Overall = &overall
	if err = m.compare(); err != nil {
		return nil, err
	}
	diff := m.Series[0].Raw["mean"] - m.Series[1].Raw["mean"]
	if math.IsInf(diff, 0) {
		return nil, stats.ErrInvalidData
	}
	m.Estimate = &diff
	return []Measure{m}, nil
}

func (a *Analysis) adjust() error {
	var ps []float64
	for _, m := range a.Measures {
		if m.Result != nil {
			ps = append(ps, m.Result.P)
		}
	}
	if len(ps) < 2 {
		return fmt.Errorf("adjust 至少需要两个检验")
	}
	adj, err := stats.AdjustPValues(ps, a.Plan.Adjust)
	if err != nil {
		return err
	}
	for i, m := range a.Measures {
		if m.Result != nil {
			a.Measures[i].AdjustedP = &adj[0]
			adj = adj[1:]
		}
	}
	return nil
}
