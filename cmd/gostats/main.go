// Command gostats 是 stats 库的 CLI 入口：JSON stdin/stdout 协议。
//
// 协议（.harness/specs/reference/api.md）：
//   - 输入：--data 指定 CSV 文件；缺省从 stdin 读 JSON（{"columns":[...]} 宽格式 /
//     {"groups":{...}} 长格式）。
//   - 输出：结构化 JSON（Result 契约）或 {"error":"..."}。
//   - 退出码：0=成功；1=内部错误；2=输入校验错误；3=缺引擎。
//   - --engine r 为二期预留，当前明确报"需 R 引擎"。
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/yn-lo/gostats/examples"
	"github.com/yn-lo/gostats/stats"
)

// 退出码语义（api.md：非 0 按错误类型分支）。
const (
	exitOK       = 0
	exitInternal = 1
	exitInput    = 2
	exitEngine   = 3
)

// 引擎错误：--engine r 为二期（子进程调 R），本期如实报"需 R 引擎"，不伪造结果。
var ErrEngineR = errors.New("需 R 引擎（--engine r 为二期功能，本期请用 --engine go）")

// 本地输入类错误哨兵（映射退出码 2）。
var (
	errBadInput    = errors.New("输入数据不合法")
	errUnknownTest = errors.New("未知检验名")
)

func newRootCmd() *cobra.Command {
	var (
		dataPath                        string
		config, out, fontPath, template string
		format                          string
		testName                        string
		engine                          string
		report                          string
		showVer                         bool
	)
	cmd := &cobra.Command{
		Use:   "gostats",
		Short: "护理/临床科研统计检验 CLI（JSON stdin/stdout）",
		Long: `gostats 护理/临床科研统计检验 CLI（JSON stdin/stdout，AI/工具可直接消费）。

论文模式：--config 计划.json --data 带表头.csv --report json|md|html|docx|paper|svg|png|bundle [--out 新文件]
  不提供 --data 时从 stdin 读取 JSON 对象数组。配置模式不能混用 --test/--format。

单检验输入（二选一）：
  --data <file.csv>   CSV 数据文件
  管道 stdin          JSON（未给 --data 时读取）

CSV 形态（--format auto|wide|long|table）：
  宽格式   每列一组数据（全部数值）→ 两组比较/配对/相关
  长格式   两列：组名,数值 → 多组检验（anova/kruskal）
  列联表   全数值矩阵（行×列计数）→ chi2/fisher
  首行全为文本时视为表头。group/组名/组别/分组表头或文本组名识别为长表。
  无表头数字组名需 --format long，全数字默认宽表。

stdin JSON：
  {"columns": [[...],[...]]}          宽格式（每列一组）
  {"groups": {"A":[...],"B":[...]}}   长格式（组名→样本）

--test 可选值：
  analyze(默认)/ttest/welch/paired/mwu/wilcoxon/anova/kruskal/
  chi2/fisher/pearson/spearman/kendall/shapiro/ks

各检验输入要求（宽=每列一组，长=组名,数值两列，表=列联表矩阵）：
  analyze   宽 2 列或长 2 组，每组 3≤n≤5000，Shapiro-Wilk → Welch 或 Mann-Whitney U
  ttest     两组数据，各组 n≥2
  welch     两组数据，各组 n≥2
  paired    两列等长（配对测量），n≥2
  mwu       两组数据，各组 n≥1
  wilcoxon  两列等长（配对测量）
  anova     宽 ≥2 列或长 ≥2 组，每组非空
  kruskal   宽 ≥2 列或长 ≥2 组，每组非空
  chi2      列联表 ≥2×2（非负整数计数，行列合计均须为正）
  fisher    列联表 2×2（非负整数计数，行列合计均须为正）
  pearson/spearman 两列等长，n≥3
  kendall   两列等长，n≥2
  shapiro   宽格式单列，3≤n≤5000；lilliefors 暂不可用
  ks        两组数据，各组 n≥1
不满足要求时退出码 2，并输出 {"error":"..."} 说明原因。

输出（--report json|md|csv，缺省 json）：
  json  单行结构化 JSON（Result 契约：Test/Statistic/DoF/P/EffectSize/Checks/Note）
  md    Markdown 论文格式报告（标准表述行 + 假设校验，可直接复制）
  csv   统计结果表（CSV，Excel/论文表格直接可用）
失败为 {"error":"..."}。退出码：0 成功 / 2 输入错误 / 3 缺引擎 / 1 内部错误。
md/csv 走 stdout（可重定向落盘），不生成文件；--engine r 为二期预留。`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVer {
				_, err := fmt.Fprint(cmd.OutOrStdout(), versionText())
				return err
			}
			if engine != "go" && engine != "r" {
				return fmt.Errorf("%w：未知引擎 %q", errBadInput, engine)
			}
			if engine != "go" {
				return ErrEngineR
			}
			if template != "" {
				return emitTemplate(cmd, template, out)
			}
			if config != "" {
				if cmd.Flags().Changed("test") || cmd.Flags().Changed("format") {
					return fmt.Errorf("%w：--config 不与 --test 或 --format 混用", errBadInput)
				}
				return paperCommand(cmd, dataPath, config, report, out, fontPath)
			}
			if out != "" || fontPath != "" {
				return fmt.Errorf("%w：--out/--font 需要 --config", errBadInput)
			}
			if !reportFormats[report] {
				return fmt.Errorf("%w：%q（可用：json/md/csv）", errBadInput, report)
			}
			if format == "table" && testName != "chi2" && testName != "chisquare" && testName != "fisher" {
				return fmt.Errorf("%w：列联表仅适用于 chi2/fisher", errBadInput)
			}
			ds, err := loadData(cmd, dataPath, format)
			if err != nil {
				return err
			}
			res, err := dispatch(testName, ds)
			if err != nil {
				return err
			}
			return renderResult(cmd.OutOrStdout(), report, res)
		},
	}
	cmd.Flags().StringVar(&template, "template", "", "输出配置模板 JSON，如 baseline、paired")
	cmd.Flags().StringVar(&fontPath, "font", "", "PNG 字体文件（TTF/OTF/TTC）")
	cmd.Flags().StringVar(&config, "config", "", "统计表配置 JSON 文件")
	cmd.Flags().StringVar(&out, "out", "", "配置模式输出文件，拒绝覆盖")
	cmd.Flags().StringVar(&format, "format", "auto", "CSV 形态：auto / wide / long / table")
	cmd.Flags().StringVar(&dataPath, "data", "", "数据文件路径（CSV）；缺省从 stdin 读 JSON")
	cmd.Flags().StringVar(&testName, "test", "", "检验名（缺省 analyze，自动决策链）")
	cmd.Flags().StringVar(&engine, "engine", "go", "引擎：go（默认，进程内）/ r（二期，子进程）")
	cmd.Flags().StringVar(&report, "report", jsonReport, "输出格式：json（默认），单检验 md/csv，配置模式 md/html/docx/paper/svg/png/bundle")
	cmd.Flags().BoolVar(&showVer, "version", false, "输出 gostats 与上游算源版本")
	return cmd
}

func main() {
	cmd := newRootCmd()
	if err := cmd.Execute(); err != nil {
		writeError(os.Stdout, err)
		os.Exit(exitCode(err))
	}
}

// writeError 把错误输出为 JSON（{"error":"..."}），保持 stdout 可解析。
func writeError(w io.Writer, err error) {
	out, _ := json.Marshal(map[string]string{"error": err.Error()})
	_, _ = fmt.Fprintf(w, "%s\n", out)
}

// exitCode 把错误分类为语义化退出码：输入类→2，缺引擎→3，其余→1。
func exitCode(err error) int {
	switch {
	case errors.Is(err, ErrEngineR), errors.Is(err, stats.ErrUnavailable):
		return exitEngine
	case errors.Is(err, errBadInput), errors.Is(err, errUnknownTest):
		return exitInput
	case errors.Is(err, stats.ErrInvalidData), errors.Is(err, stats.ErrEmpty),
		errors.Is(err, stats.ErrTooSmall),
		errors.Is(err, stats.ErrLengthMismatch),
		errors.Is(err, stats.ErrGroups),
		errors.Is(err, stats.ErrTableShape),
		errors.Is(err, stats.ErrZeroVariance):
		return exitInput
	default:
		return exitInternal
	}
}

func emitTemplate(cmd *cobra.Command, template, out string) error {
	n := cmd.Flags().NFlag()
	if out != "" {
		n--
	}
	if n != 1 {
		return fmt.Errorf("%w：--template 仅可搭配 --out", errBadInput)
	}
	b, err := examples.Templates.ReadFile(template + ".json")
	if err != nil {
		return fmt.Errorf("%w：未知模板", errBadInput)
	}
	return writeOutput(cmd.OutOrStdout(), out, b)
}
