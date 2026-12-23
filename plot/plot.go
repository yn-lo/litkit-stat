// Package plot 使用同一组矢量图元输出 SVG 和带物理分辨率的 PNG。
package plot

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/yn-lo/gostats/dataset"
)

// Spec 引用数据集的字段及比较 ID。默认尺寸 150 × 96 mm，300 dpi。
type Spec struct {
	Style      dataset.DisplayStyle `json:"-"`
	Type       string               `json:"type"`
	Title      string               `json:"title,omitempty"`
	X          string               `json:"x,omitempty"`
	Y          string               `json:"y"`
	Arm        string               `json:"arm,omitempty"`
	Level      string               `json:"level,omitempty"`
	ResultID   string               `json:"result_id,omitempty"`
	ShowPoints bool                 `json:"show_points,omitempty"`
	Bins       int                  `json:"bins,omitempty"`
	WidthMM    float64              `json:"width_mm,omitempty"`
	HeightMM   float64              `json:"height_mm,omitempty"`
	DPI        int                  `json:"dpi,omitempty"`
	Preset     string               `json:"preset,omitempty"`
}

// Plot 按点保存版面。渲染时不重新计算统计量。
type Plot struct {
	spec  Spec
	w, h  float64
	marks []mark
}

const (
	ink       = "#192a38"
	grid      = "#dae1e6"
	white     = "#ffffff"
	box       = "boxplot"
	paired    = "paired"
	line      = "line"
	bar       = "bar"
	histogram = "histogram"
	scatter   = "scatter"
	errorbar  = "errorbar"
)

func (s Spec) validate(a dataset.Analysis) error {
	isPair := a.Plan.TimeBy != "" && a.Plan.Type != dataset.Change
	if err := s.Style.Validate(); err != nil {
		return err
	}
	if s.Type != bar && s.Level != "" || s.Type != box && s.ShowPoints || s.Type != histogram && s.Bins != 0 {
		return fmt.Errorf("level、show_points 或 bins 与图形不匹配")
	}
	axis := a.Plan.GroupBy
	if isPair {
		axis = a.Plan.TimeBy
	}
	if s.Type != scatter && s.X != "" && (s.X != axis || s.Type == histogram) {
		return fmt.Errorf("横轴与分组或时间字段不符")
	}
	return nil
}

func (s *Spec) defaults() error {
	if s.WidthMM == 0 {
		s.WidthMM = 150
	}
	if s.HeightMM == 0 {
		s.HeightMM = 96
	}
	if s.DPI == 0 {
		s.DPI = 300
	}
	if !(s.WidthMM >= 70 && s.WidthMM <= 400 && s.HeightMM >= 60 && s.HeightMM <= 400 && s.DPI >= 72 && s.DPI <= 1200) {
		return fmt.Errorf("图宽 70–400 mm，高 60–400 mm，DPI 72–1200")
	}
	if s.Preset != "" && s.Preset != "journal_bw" && s.Preset != "color" {
		return fmt.Errorf("未知绘图预设 %q", s.Preset)
	}
	if s.Bins == 0 {
		s.Bins = 10
	}
	if s.Bins < 1 || s.Bins > 100 {
		return fmt.Errorf("bins 应在 1–100 之间")
	}
	return nil
}

func lookup(a dataset.Analysis, field, arm string) (dataset.Measure, error) {
	for _, m := range a.Measures {
		if m.Field == field && m.Arm == arm {
			return m, nil
		}
	}
	return dataset.Measure{}, fmt.Errorf("找不到匹配字段 %q 和组别 %q 的分析", field, arm)
}

func (s Spec) matches(m dataset.Measure) bool {
	return s.ResultID == "" || (m.Result != nil && s.ResultID == m.ID && s.Type != scatter && s.Type != histogram && s.Type != bar)
}

func (s Spec) selectData(a dataset.Analysis) (dataset.Measure, error) {
	isPair := a.Plan.TimeBy != "" && a.Plan.Type != dataset.Change
	arm := s.Arm
	if !isPair && s.Type == histogram {
		arm = ""
	}
	m, err := lookup(a, s.Y, arm)
	if err != nil {
		return m, err
	}
	if (m.Type == dataset.Categorical) != (s.Type == bar) {
		return m, fmt.Errorf("分类变量仅支持 bar，其他图要求连续变量")
	}
	if !s.matches(m) {
		return m, fmt.Errorf("result_id 与当前绘图比较不符")
	}
	if s.Type == paired && !isPair {
		return m, fmt.Errorf("配对图需要时间点和受试者 ID")
	}
	if isPair {
		if s.Type == scatter || s.Type == histogram || len(m.Series) != 3 {
			return m, fmt.Errorf("配对数据请选择 paired、boxplot、line 或 errorbar")
		}
		m.Series = m.Series[:2]
	}
	if s.Type == line && !isPair && len(a.Plan.GroupOrder) == 0 {
		return m, fmt.Errorf("独立组折线图须声明 group_order")
	}
	if len(m.Series) == 0 {
		return m, fmt.Errorf("没有可绘制的组")
	}
	for _, g := range m.Series {
		if m.Type != dataset.Categorical && len(g.Values) == 0 {
			return m, fmt.Errorf("需要原始观测，请使用 dataset.Analyze 的内存结果")
		}
	}
	return m, nil
}

// Build 生成固定版面。图中 p 值只引用同一个 Measure 的检验。
func Build(a dataset.Analysis, s Spec) (Plot, error) {
	if err := s.validate(a); err != nil {
		return Plot{}, err
	}
	if err := s.defaults(); err != nil {
		return Plot{}, err
	}
	if s.Type == "forest" {
		return forestPlot(a, s)
	}
	m, err := s.selectData(a)
	if err != nil {
		return Plot{}, err
	}
	p := Plot{spec: s, w: s.WidthMM * 72 / 25.4, h: s.HeightMM * 72 / 25.4}
	if s.Title == "" {
		s.Title = m.Label
	}
	p.spec.Title = s.Title
	p.text(11, 16, s.Title, 12, 0)
	caption := m.Label
	if m.Unit != "" {
		caption += " (" + m.Unit + ")"
	}
	if s.Type == bar {
		caption += " · " + s.Level + " (%)"
	}
	if s.Type == histogram {
		caption += s.Style.Text(" · 频数", " · count")
	}
	if m.Arm != "" {
		caption += " · " + m.Arm
	}
	p.text(11, 33, caption, 9, 0)
	if s.ResultID != "" {
		v := m.Result.P
		prefix := ""
		if m.AdjustedP != nil {
			v = *m.AdjustedP
			prefix = a.Plan.Adjust + " "
		}
		value := s.Style.PValue(v)
		label := "p = " + value
		if strings.HasPrefix(value, "<") {
			label = "p < " + value[1:]
		}
		label = m.Result.Test + "   " + prefix + label
		p.text(p.w-12, 33, label, 9, 1)
	}
	switch s.Type {
	case box, errorbar, paired, line, bar:
		err = p.grouped(m)
	case scatter:
		err = p.scatterPlot(a, m)
	case histogram:
		err = p.histogramPlot(m)
	default:
		err = fmt.Errorf("未知图形 %q", s.Type)
	}
	if err != nil {
		return Plot{}, err
	}
	return p, p.checkLayout()
}

func (p *Plot) color(i int) string {
	if p.spec.Preset == "journal_bw" {
		return []string{"#242424", "#666666", "#444444", "#888888"}[i%4]
	}
	return []string{"#006b83", "#b04c14", "#654694", "#267443"}[i%4]
}

func (p *Plot) symbol(x, y float64, i int) {
	color := p.color(i)
	fill := color
	if i%4 > 1 {
		fill = white
	}
	if i%2 == 0 {
		p.circle(x, y, 2.3, color, fill)
		return
	}
	p.rect(x-2, y-2, 4, 4, color, fill)
}

func scale(lo, hi, a, b float64) func(float64) float64 {
	return func(v float64) float64 { return a + (v-lo)/(hi-lo)*(b-a) }
}

func label(v float64) string {
	return strconv.FormatFloat(v, 'g', 4, 64)
}

const left = 45.0

func (p *Plot) axis(lo, hi float64, fromZero bool) func(float64) float64 {
	if hi == lo {
		hi++
		if !fromZero {
			lo--
		}
	}
	pad := (hi - lo) * 0.07
	if !fromZero {
		lo -= pad
	}
	hi += pad
	top, bottom := 49.0, p.h-46
	y := scale(lo, hi, bottom, top)
	step := (hi - lo) / 4
	magnitude := math.Pow(10, math.Floor(math.Log10(step)))
	for _, v := range []float64{1, 2, 2.5, 5, 10} {
		if magnitude*v >= step {
			step = magnitude * v
			break
		}
	}
	start := math.Ceil(lo / step)
	for i := range 6 {
		v := (start + float64(i)) * step
		if v > hi {
			break
		}
		p.line(left, y(v), p.w-15, y(v), grid, 0.55)
		p.text(left-6, y(v), label(v), 8, 1)
	}
	p.line(left, top, left, bottom, ink, 0.85)
	p.line(left, bottom, p.w-15, bottom, ink, 0.85)
	return y
}

func (p *Plot) grouped(m dataset.Measure) error {
	n := len(m.Series)
	width := (p.w - left - 15) / float64(n)
	if width < 32 {
		return fmt.Errorf("组数过多，请加宽图形")
	}
	x := func(i int) float64 { return left + width*(float64(i)+0.5) }
	lo, hi := math.Inf(1), math.Inf(-1)
	foot := ""
	for _, g := range m.Series {
		switch p.spec.Type {
		case bar:
			if !slices.Contains(m.Levels, p.spec.Level) {
				return fmt.Errorf("bar 需要指定已有分类 level")
			}
			lo, hi = 0, 100
			foot = p.spec.Style.Text("占组内有效人数的百分比", "% of valid observations")
			if m.Denominator == "group_total" {
				foot = p.spec.Style.Text("占组内总人数的百分比", "% of all observations")
			}
		case errorbar, line:
			sd, ok := g.Raw["sd"]
			if !ok {
				return fmt.Errorf("均数和标准差至少需要两条观测")
			}
			lo = min(lo, g.Raw["mean"]-sd)
			hi = max(hi, g.Raw["mean"]+sd)
			foot = p.spec.Style.Text("均值 ± 标准差", "Mean ± SD")
		default:
			lo = min(lo, g.Raw["min"])
			hi = max(hi, g.Raw["max"])
			foot = p.spec.Style.Text("最小值 · Q1 · 中位数 · Q3 · 最大值", "Min · Q1 · Median · Q3 · Max")
		}
	}
	y := p.axis(lo, hi, p.spec.Type == bar)
	if p.spec.Type == paired {
		foot = p.spec.Style.Text("每条线连接同一受试者，重合点水平错开", "Paired observations, ties offset horizontally")
		p.pairs(m, x, y, width)
	}
	for i, g := range m.Series {
		n := g.Raw["valid"]
		if p.spec.Type == bar {
			n = g.Levels[slices.Index(m.Levels, p.spec.Level)].Raw["denominator"]
		}
		p.text(x(i), p.h-34, fmt.Sprintf("%s (n=%.0f)", g.Name, n), 8, 0.5)
		if p.spec.Type == line && i > 0 {
			p.line(x(i-1), y(m.Series[i-1].Raw["mean"]), x(i), y(g.Raw["mean"]), ink, 1)
		}
		p.group(m, g, i, x(i), width, y)
	}
	p.text(p.w/2, p.h-12, foot, 8, 0.5)
	return nil
}

func (p *Plot) group(m dataset.Measure, g dataset.Series, i int, x, width float64, y func(float64) float64) {
	half := min(24.0, width*0.23)
	color := p.color(i)
	r := g.Raw
	switch p.spec.Type {
	case bar:
		h := g.Levels[slices.Index(m.Levels, p.spec.Level)].Raw["percent"]
		p.rect(x-half, y(h), 2*half, y(0)-y(h), color, color)
	case errorbar, line:
		mean, sd := r["mean"], r["sd"]
		p.whiskers(x, y(mean+sd), y(mean-sd), half/2, color)
		p.symbol(x, y(mean), i)
	case box:
		p.whiskers(x, y(r["max"]), y(r["min"]), half/2, color)
		p.rect(x-half, y(r["q3"]), 2*half, y(r["q1"])-y(r["q3"]), color, white)
		p.line(x-half, y(r["median"]), x+half, y(r["median"]), color, 2)
		if p.spec.ShowPoints {
			for j, v := range g.Values {
				p.symbol(x+half*0.16*float64((j*7+3)%11-5), y(v), i)
			}
		}
	}
}

func (p *Plot) whiskers(x, top, bottom, half float64, color string) {
	p.line(x, top, x, bottom, color, 1)
	p.line(x-half, top, x+half, top, color, 1)
	p.line(x-half, bottom, x+half, bottom, color, 1)
}

func (p *Plot) histogramPlot(m dataset.Measure) error {
	g := m.Series[0]
	if p.spec.Arm != "" {
		i := slices.IndexFunc(m.Series, func(g dataset.Series) bool { return g.Name == p.spec.Arm })
		if i < 0 {
			return fmt.Errorf("未知组名 %q", p.spec.Arm)
		}
		g = m.Series[i]
	} else if m.Overall != nil {
		g = *m.Overall
	}
	lo, hi := g.Raw["min"], g.Raw["max"]
	if lo == hi {
		return fmt.Errorf("直方图需要变化的数值")
	}
	bins := make([]int, p.spec.Bins)
	for _, v := range g.Values {
		i := int((v - lo) / (hi - lo) * float64(len(bins)))
		bins[min(i, len(bins)-1)]++
	}
	y := p.axis(0, float64(slices.Max(bins)), true)
	w := (p.w - left - 15) / float64(len(bins))
	for i, n := range bins {
		h := y(float64(n))
		p.rect(left+float64(i)*w, h, w, y(0)-h, white, p.color(0))
	}
	p.text(left, p.h-34, label(lo), 8, 0.5)
	p.text(p.w-15, p.h-34, label(hi), 8, 0.5)
	p.text(p.w/2, p.h-12, fmt.Sprintf(p.spec.Style.Text("%s   n=%d   分箱数=%d", "%s   n=%d   bins=%d"), g.Name, len(g.Values), len(bins)), 8, 0.5)
	return nil
}

// 散点按相同源行配对，禁止两列单独排除缺失后按下标拼接。
func (p *Plot) scatterPlot(a dataset.Analysis, m dataset.Measure) error {
	xdata, err := lookup(a, p.spec.X, "")
	if err != nil {
		return err
	}
	if xdata.Type != "continuous" || len(xdata.Series) != len(m.Series) || len(m.Series) > 4 {
		return fmt.Errorf("散点图需要两项连续变量，最多四组")
	}
	type point struct {
		x, y float64
		i    int
	}
	var points []point
	xmin, xmax, ymin, ymax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i, g := range m.Series {
		xs := xdata.Series[i]
		byRow := make(map[int]float64, len(xs.Rows))
		for j, r := range xs.Rows {
			byRow[r] = xs.Values[j]
		}
		for j, r := range g.Rows {
			xv, ok := byRow[r]
			if !ok {
				continue
			}
			yv := g.Values[j]
			points = append(points, point{xv, yv, i})
			xmin, xmax = min(xmin, xv), max(xmax, xv)
			ymin, ymax = min(ymin, yv), max(ymax, yv)
		}
	}
	if len(points) == 0 {
		return fmt.Errorf("没有可配对的散点")
	}
	if xmin == xmax {
		xmin--
		xmax++
	}
	x, y := scale(xmin, xmax, left+6, p.w-21), p.axis(ymin, ymax, false)
	for _, v := range points {
		p.symbol(x(v.x), y(v.y), v.i)
	}
	for i := range 5 {
		v := xmin + (xmax-xmin)*float64(i)/4
		p.text(x(v), p.h-35, label(v), 8, 0.5)
	}
	name := xdata.Label
	if xdata.Unit != "" {
		name += " (" + xdata.Unit + ")"
	}
	p.text(left, p.h-13, fmt.Sprintf("%s   n=%d", name, len(points)), 8, 0)

	for i, g := range m.Series {
		if g.Name != "" {
			pos := p.w - 15 - float64(len(m.Series)-i)*55
			p.symbol(pos, p.h-13, i)
			p.text(pos+6, p.h-13, g.Name, 8, 0)
		}
	}
	return nil
}

// 配对图将相同分值的点沿时间点横向排开，保留每个点的纵坐标和受试者顺序。
func (p *Plot) pairs(m dataset.Measure, x func(int) float64, y func(float64) float64, width float64) {
	var xpos [2][]float64
	for i, g := range m.Series {
		total, seen := map[float64]int{}, map[float64]int{}
		for _, v := range g.Values {
			total[v]++
		}
		for _, v := range g.Values {
			span := float64(total[v] - 1)
			step := min(7.0, 0.45*width/max(1, span))
			xpos[i] = append(xpos[i], x(i)+step*(float64(seen[v])-span/2))
			seen[v]++
		}
	}
	for j, v := range m.Series[0].Values {
		p.line(xpos[0][j], y(v), xpos[1][j], y(m.Series[1].Values[j]), "#98a9b3", 0.85)
	}
	for i, g := range m.Series {
		for j, v := range g.Values {
			p.symbol(xpos[i][j], y(v), i)
		}
	}
}

// Specification 返回应用默认尺寸及标题后的实际绘图配置。
func (p Plot) Specification() Spec { return p.spec }
