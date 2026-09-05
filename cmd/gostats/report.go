// 报告渲染：--report md|csv 把 Result 渲染为论文可复制的文本输出。
// 渲染层只在 CLI（I/O 侧）；stats 库保持纯计算。
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/yn-lo/gostats/stats"
)

// reportFormats 合法 --report 取值。
var reportFormats = map[string]bool{"json": true, "md": true, "csv": true}

// renderResult 按格式渲染单个 Result 到 w。
func renderResult(w io.Writer, format string, r stats.Result) error {
	switch format {
	case "json":
		return writeJSON(w, r)
	case "md":
		_, err := io.WriteString(w, renderMD(r))
		return err
	case "csv":
		return renderCSV(w, r)
	default:
		return fmt.Errorf("%w：未知报告格式 %q（可用：json/md/csv）", errBadInput, format)
	}
}

// formatStat 统计量 3 位小数。
func formatStat(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

// formatDoF 自由度：整数不带小数点。
func formatDoF(v float64) string {
	if v == float64(int64(v)) {
		return strconv.Itoa(int(v))
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// formatP p 值论文惯例：<0.001 截断，否则 3 位小数。
func formatP(p float64) string {
	if p < 0.001 {
		return "<0.001"
	}
	return formatStat(p)
}

// formatCI 格式化 95% CI 为 "[lo, hi]"；nil（不适用）返回空串。
func formatCI(ci *[2]float64) string {
	if ci == nil {
		return ""
	}
	return fmt.Sprintf("[%s, %s]", formatStat(ci[0]), formatStat(ci[1]))
}

// isCorrelation 相关性检验的系数即效应量本身，避免 notation 重复追加 ES。
func isCorrelation(test string) bool {
	switch test {
	case "Pearson correlation", "Spearman correlation", "Kendall tau-b correlation":
		return true
	}
	return false
}

// notation 生成论文惯用的检验表述行，如 "t(38) = -3.093, p = 0.004"。
func notation(r stats.Result) string {
	p := fmt.Sprintf("p = %s", formatP(r.P))
	stat := formatStat(r.Statistic)
	var s string
	switch r.Test {
	case "Student's t-test", "Welch t-test", "Paired t-test", "One-sample t-test":
		s = fmt.Sprintf("t(%s) = %s, %s", formatDoF(r.DoF), stat, p)
	case "Mann-Whitney U test":
		s = fmt.Sprintf("U = %s, %s", stat, p)
	case "Wilcoxon signed-rank test":
		s = fmt.Sprintf("W = %s, %s", stat, p)
	case "One-way ANOVA":
		s = fmt.Sprintf("F(%s) = %s, %s", anovaDoF(r), stat, p)
	case "Kruskal-Wallis H test":
		s = fmt.Sprintf("H(%s) = %s, %s", formatDoF(r.DoF), stat, p)
	case "Chi-square test of independence":
		s = fmt.Sprintf("χ²(%s) = %s, %s", formatDoF(r.DoF), stat, p)
	case "Fisher's exact test":
		s = p
	case "Pearson correlation":
		s = fmt.Sprintf("r = %s, %s", stat, p)
	case "Spearman correlation":
		s = fmt.Sprintf("ρ = %s, %s", stat, p)
	case "Kendall tau-b correlation":
		s = fmt.Sprintf("τb = %s, %s", stat, p)
	case "Lilliefors normality", "Two-sample Kolmogorov-Smirnov":
		s = fmt.Sprintf("D = %s, %s", stat, p)
	default:
		s = fmt.Sprintf("统计量 = %s, %s", stat, p)
	}
	if r.CI != nil {
		s += fmt.Sprintf(", 95%%CI %s", formatCI(r.CI))
	}
	if r.EffectSize != 0 && !isCorrelation(r.Test) {
		s += ", " + effectSizeText(r.Test, r.EffectSize)
	}
	return s
}

// effectSizeText 效应量的论文符号（按检验类型）。
func effectSizeText(test string, es float64) string {
	switch test {
	case "One-way ANOVA":
		return fmt.Sprintf("η² = %s", formatStat(es))
	case "Kruskal-Wallis H test":
		return fmt.Sprintf("ε² = %s", formatStat(es))
	case "Wilcoxon signed-rank test":
		return fmt.Sprintf("r_rb = %s", formatStat(es))
	case "Fisher's exact test":
		return fmt.Sprintf("OR = %s", formatStat(es))
	default:
		return fmt.Sprintf("ES = %s", formatStat(es))
	}
}

// anovaDoF 单因素 ANOVA 需要 (组间df, 组内df) 两个自由度；组内 df 不在 Result
// 字段，从自有 Note 文案（F(%d, %d)=…）取，失败则退回单个 DoF。
func anovaDoF(r stats.Result) string {
	if d1, d2, ok := parseANOVADoFs(r.Note); ok {
		return fmt.Sprintf("%d, %d", d1, d2)
	}
	return formatDoF(r.DoF)
}

// parseANOVADoFs 从 Note 提取 F(d1, d2) 两个自由度（stats 层自有文案格式）。
func parseANOVADoFs(note string) (int, int, bool) {
	i := strings.Index(note, "F(")
	if i < 0 {
		return 0, 0, false
	}
	rest := note[i+2:]
	j := strings.Index(rest, ",")
	if j < 0 {
		return 0, 0, false
	}
	d1, err1 := strconv.Atoi(strings.TrimSpace(rest[:j]))
	rest = rest[j+1:]
	k := strings.Index(rest, ")")
	if k < 0 {
		return 0, 0, false
	}
	d2, err2 := strconv.Atoi(strings.TrimSpace(rest[:k]))
	return d1, d2, err1 == nil && err2 == nil
}

// renderMD 生成论文可复制的 Markdown 报告（无 emoji，可直接进 Word/LaTeX）。
func renderMD(r stats.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", r.Test)
	fmt.Fprintf(&b, "%s\n\n", r.Note)
	fmt.Fprintf(&b, "**%s**\n\n", notation(r))

	es := "—"
	if r.EffectSize != 0 {
		es = formatStat(r.EffectSize)
	}
	ci := "—"
	if r.CI != nil {
		ci = formatCI(r.CI)
	}
	b.WriteString("| 统计量 | 自由度 | p 值 | 效应量 | 95% CI |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: |\n")
	fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", formatStat(r.Statistic), formatDoF(r.DoF), formatP(r.P), es, ci)

	if len(r.Checks) > 0 {
		b.WriteString("\n假设校验：\n")
		for _, c := range r.Checks {
			mark := "未通过"
			if c.Pass {
				mark = "通过"
			}
			fmt.Fprintf(&b, "- %s（p = %s）：%s\n", c.Name, formatP(c.PValue), mark)
			if c.Tell != "" && !c.Pass {
				fmt.Fprintf(&b, "  - 建议：%s\n", c.Tell)
			}
		}
	}
	b.WriteString("\n")
	return b.String()
}

// renderCSV 生成统计结果表（CSV，Excel 可直接打开）。
func renderCSV(w io.Writer, r stats.Result) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()
	if err := cw.Write([]string{"检验", "统计量", "自由度", "p 值", "效应量", "95% CI", "说明"}); err != nil {
		return err
	}
	es := ""
	if r.EffectSize != 0 {
		es = formatStat(r.EffectSize)
	}
	ci := ""
	if r.CI != nil {
		ci = formatCI(r.CI)
	}
	return cw.Write([]string{r.Test, formatStat(r.Statistic), formatDoF(r.DoF), formatP(r.P), es, ci, r.Note})
}
