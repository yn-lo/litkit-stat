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
		dataPath string
		testName string
		engine   string
		showVer  bool
	)
	cmd := &cobra.Command{
		Use:           "gostats",
		Short:         "护理/临床科研统计检验 CLI（JSON stdin/stdout）",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVer {
				_, err := fmt.Fprint(cmd.OutOrStdout(), versionText())
				return err
			}
			if engine != "go" {
				return ErrEngineR
			}
			ds, err := loadData(cmd, dataPath)
			if err != nil {
				return err
			}
			res, err := dispatch(testName, ds)
			if err != nil {
				return err
			}
			return writeJSON(cmd.OutOrStdout(), res)
		},
	}
	cmd.Flags().StringVar(&dataPath, "data", "", "数据文件路径（CSV）；缺省从 stdin 读 JSON")
	cmd.Flags().StringVar(&testName, "test", "", "检验名（缺省 analyze，自动决策链）")
	cmd.Flags().StringVar(&engine, "engine", "go", "引擎：go（默认，进程内）/ r（二期，子进程）")
	cmd.Flags().BoolVar(&showVer, "version", false, "输出 gostats 与上游五库版本")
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
	case errors.Is(err, ErrEngineR):
		return exitEngine
	case errors.Is(err, errBadInput), errors.Is(err, errUnknownTest):
		return exitInput
	case errors.Is(err, stats.ErrEmpty),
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
