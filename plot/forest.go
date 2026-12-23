package plot

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/yn-lo/gostats/dataset"
)

// 森林图仅接受同单位的变化均值差，不能混合位移区间、均值区间或不同量纲。
func forestPlot(a dataset.Analysis, s Spec) (Plot, error) {
	if a.Plan.Type != dataset.Change || len(a.Groups) != 2 || len(a.Measures) == 0 || s.ResultID != "" || s.Arm != "" || s.X != "" || s.Y != "" {
		return Plot{}, fmt.Errorf("forest 展示 change 的全部变化均值差，请省略 x、y、arm 和 result_id")
	}
	lo, hi, err := forestLimits(a)
	if err != nil {
		return Plot{}, err
	}
	unit := a.Measures[0].Unit
	if s.Title == "" {
		s.Title = s.Style.Text("组间变化均值差", "Difference in mean changes")
	}
	p := Plot{spec: s, w: s.WidthMM * 72 / 25.4, h: s.HeightMM * 72 / 25.4}
	leftEdge, rightEdge := 92.0, p.w-145
	step := (p.h - 95) / float64(len(a.Measures))
	if step < 18 || rightEdge-leftEdge < 100 || hi <= lo || math.IsInf(hi-lo, 0) {
		return Plot{}, fmt.Errorf("森林图幅不足或区间退化")
	}
	x := scale(lo, hi, leftEdge, rightEdge)
	p.text(10, 16, s.Title, 12, 0)
	p.text(10, 36, "Δ "+a.Groups[0]+" − Δ "+a.Groups[1]+" ("+unit+")", 9, 0)
	p.text(p.w-10, 36, s.Style.Text("均值差 (95% CI)", "Difference (95% CI)"), 9, 1)
	p.line(x(0), 48, x(0), p.h-43, ink, .7)
	for i, m := range a.Measures {
		y := 48 + step*(float64(i)+.5)
		l, r := m.Result.CI[0], m.Result.CI[1]
		color := p.color(0)
		name := strings.TrimPrefix(m.Label, "Δ ")
		if utf8.RuneCountInString(name) > 8 {
			return Plot{}, fmt.Errorf("森林图变量标签过长，请缩短至 8 字符以内")
		}
		p.text(10, y, name, 9, 0)
		p.line(x(l), y, x(r), y, color, 1.1)
		p.line(x(l), y-3, x(l), y+3, color, 1)
		p.line(x(r), y-3, x(r), y+3, color, 1)
		p.symbol(x(*m.Estimate), y, 1)
		p.text(p.w-10, y, fmt.Sprintf("%.3f [%.3f, %.3f]", *m.Estimate, l, r), 8, 1)
	}
	p.line(leftEdge, p.h-43, rightEdge, p.h-43, ink, .8)
	for i := range 5 {
		v := lo + (hi-lo)*float64(i)/4
		p.text(x(v), p.h-31, label(v), 8, .5)
	}
	p.text(p.w/2, p.h-11, s.Style.Text("竖线表示零差值，区间未经多重校正", "Zero reference line, unadjusted intervals"), 8, .5)
	return p, p.checkLayout()
}

func forestLimits(a dataset.Analysis) (float64, float64, error) {
	unit := a.Measures[0].Unit
	lo, hi := 0.0, 0.0
	for _, m := range a.Measures {
		if unit == "" || unit != m.Unit || m.Estimate == nil || m.Result == nil || m.Result.CI == nil {
			return 0, 0, fmt.Errorf("forest 需要同一明确单位、估计值和 95%% CI")
		}
		lo = min(lo, m.Result.CI[0])
		hi = max(hi, m.Result.CI[1])
	}
	return lo, hi, nil
}
