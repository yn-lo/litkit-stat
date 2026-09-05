package main

import (
	"strings"
	"testing"

	"github.com/yn-lo/gostats/stats"
)

func TestFormatP(t *testing.T) {
	cases := []struct {
		p    float64
		want string
	}{
		{0.0037014, "0.004"},
		{0.0009, "<0.001"},
		{0.02, "0.020"},
		{0.5, "0.500"},
	}
	for _, c := range cases {
		if got := formatP(c.p); got != c.want {
			t.Errorf("formatP(%v) = %q, want %q", c.p, got, c.want)
		}
	}
}

func TestNotationTTest(t *testing.T) {
	r := stats.Result{
		Test: "Student's t-test", Statistic: -3.0932989, DoF: 38, P: 0.0037014,
		Note: "独立样本 t 检验（等方差假定）。",
	}
	if got, want := notation(r), "t(38) = -3.093, p = 0.004"; got != want {
		t.Errorf("notation = %q, want %q", got, want)
	}
}

func TestNotationANOVA(t *testing.T) {
	// 组内 df 不在 Result 字段，须从 Note（自有文案 F(d1, d2)=…）取出。
	r := stats.Result{
		Test: "One-way ANOVA", Statistic: 4.8461, DoF: 2, P: 0.0159, EffectSize: 0.2641,
		Note: "单因素方差分析；F(2, 27)=4.8461，p/eta² 由 insyra OneWayANOVA 计算。",
	}
	if got, want := notation(r), "F(2, 27) = 4.846, p = 0.016, η² = 0.264"; got != want {
		t.Errorf("notation = %q, want %q", got, want)
	}
}

func TestNotationFisher(t *testing.T) {
	r := stats.Result{Test: "Fisher's exact test", P: 0.02857, Note: "Fisher 精确检验（2×2，双侧）。"}
	if got, want := notation(r), "p = 0.029"; got != want {
		t.Errorf("notation = %q, want %q", got, want)
	}
}

func TestRenderMD(t *testing.T) {
	r := stats.Result{
		Test: "Student's t-test", Statistic: -3.0932989, DoF: 38, P: 0.0037014,
		Checks: []stats.AssumptionCheck{
			{Name: "正态性 normal distribution", Pass: true, PValue: 0.62},
			{Name: "方差齐性", Pass: false, PValue: 0.03, Tell: "改用 Welch t 检验"},
		},
		Note: "独立样本 t 检验（等方差假定）。",
	}
	out := renderMD(r)
	for _, want := range []string{
		"## Student's t-test",
		"t(38) = -3.093, p = 0.004",
		"| 统计量 | 自由度 | p 值 | 效应量 |",
		"| -3.093 | 38 | 0.004 | — |",
		"假设校验：",
		"方差齐性（p = 0.030）：未通过",
		"改用 Welch t 检验",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("renderMD 缺 %q：\n%s", want, out)
		}
	}
	if strings.ContainsAny(out, "✅❌") {
		t.Error("报告不应含 emoji")
	}
}

func TestRenderCSV(t *testing.T) {
	r := stats.Result{
		Test: "Chi-square test of independence", Statistic: 5.3333, DoF: 1, P: 0.02092,
		Note: "χ² 由 gonum 计算。",
	}
	var b strings.Builder
	if err := renderCSV(&b, r); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"检验,统计量,自由度,p 值,效应量,95% CI,说明",
		"Chi-square test of independence,5.333,1,0.021,,",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("renderCSV 缺 %q：\n%s", want, b.String())
		}
	}
}
