package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCLI 在进程内执行 gostats 命令（capture stdout），返回 (stdout, error)。
func runCLI(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetArgs(args)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	err := cmd.Execute()
	return out.String(), err
}

// bigbend/boxcanyon 教科书算例（R t.test 示例数据），用于 CLI 决策链冒烟。
const ttestCSV = `group,weight
bigbend,6.2
bigbend,6.6
bigbend,7.1
bigbend,7.4
bigbend,7.6
bigbend,7.9
bigbend,8
bigbend,8.3
bigbend,8.4
bigbend,8.5
bigbend,8.6
bigbend,8.8
bigbend,8.8
bigbend,9.1
bigbend,9.2
bigbend,9.4
bigbend,9.4
bigbend,9.7
bigbend,9.9
bigbend,10.2
bigbend,10.4
bigbend,10.8
bigbend,11.3
bigbend,11.9
boxcanyon,8.1
boxcanyon,8.8
boxcanyon,9
boxcanyon,9.5
boxcanyon,9.5
boxcanyon,9.8
boxcanyon,9.9
boxcanyon,10.3
boxcanyon,10.4
boxcanyon,10.6
boxcanyon,10.7
boxcanyon,10.9
boxcanyon,10.9
boxcanyon,11.1
boxcanyon,11.4
boxcanyon,12
`

func TestVersionFlag(t *testing.T) {
	out, err := runCLI(t, "", "--version")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gostats ", "gonum", "insyra", "fisherexact"} {
		if !strings.Contains(out, want) {
			t.Errorf("version 输出缺 %q：\n%s", want, out)
		}
	}
}

func TestHelpDocumentsInputContract(t *testing.T) {
	// AI 消费者靠 --help 自解释协议：输入形态与各检验要求必须完整可见。
	out, err := runCLI(t, "", "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"宽格式", "长格式", "列联表", "columns", "groups", "等长", "2×2", "n≥4", "退出码"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help 缺输入要求说明 %q", want)
		}
	}
}

func TestAnalyzeFromStdinJSON(t *testing.T) {
	// 宽格式 JSON：两列均正态 → Student's t（与教科书算例同值）。
	in := `{"columns":[[6.2,6.6,7.1,7.4,7.6,7.9,8,8.3,8.4,8.5,8.6,8.8,8.8,9.1,9.2,9.4,9.4,9.7,9.9,10.2,10.4,10.8,11.3,11.9],[8.1,8.8,9,9.5,9.5,9.8,9.9,10.3,10.4,10.6,10.7,10.9,10.9,11.1,11.4,12]]}`
	out, err := runCLI(t, in, "--test", "analyze")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Test      string  `json:"Test"`
		Statistic float64 `json:"Statistic"`
		P         float64 `json:"P"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("输出非 JSON：%v\n%s", err, out)
	}
	if r.Test != "Student's t-test" {
		t.Errorf("Test = %q, want Student's t-test", r.Test)
	}
	if r.Statistic < -3.0933 || r.Statistic > -3.0932 {
		t.Errorf("Statistic = %v, want -3.0932989", r.Statistic)
	}
}

func TestAnalyzeFromCSV(t *testing.T) {
	// 长格式 CSV：组名+数值 → Analyze 决策链。
	path := filepath.Join(t.TempDir(), "data.csv")
	if err := os.WriteFile(path, []byte(ttestCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "", "--data", path)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Test string `json:"Test"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("输出非 JSON：%v\n%s", err, out)
	}
	if r.Test != "Student's t-test" {
		t.Errorf("Test = %q, want Student's t-test", r.Test)
	}
}

func TestChiSquareFromCSV(t *testing.T) {
	// 列联表（手算算例，同 stats 层）：2×2 计数 → χ²=16/3≈5.333, p≈0.0209。
	path := filepath.Join(t.TempDir(), "tab.csv")
	csv := "30,10\n20,20\n"
	if err := os.WriteFile(path, []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "", "--data", path, "--test", "chi2")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Test string  `json:"Test"`
		P    float64 `json:"P"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("输出非 JSON：%v\n%s", err, out)
	}
	if r.Test != "Chi-square test of independence" {
		t.Errorf("Test = %q", r.Test)
	}
	if r.P < 0.02092 || r.P > 0.02093 {
		t.Errorf("P = %v, want ≈0.0209213", r.P)
	}
}

func TestEngineRReturnsEngineError(t *testing.T) {
	// 进程内执行时错误由 main() 写 error JSON；这里只验证错误类型映射。
	_, err := runCLI(t, "", "--engine", "r")
	if err == nil {
		t.Fatal("--engine r 应报错（二期未实现）")
	}
	if exitCode(err) != exitEngine {
		t.Errorf("exitCode = %d, want %d", exitCode(err), exitEngine)
	}
}

func TestWriteErrorIsJSON(t *testing.T) {
	var buf bytes.Buffer
	writeError(&buf, ErrEngineR)
	var m map[string]string
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("writeError 输出非 JSON：%v\n%s", err, buf.String())
	}
	if _, ok := m["error"]; !ok {
		t.Errorf("error JSON 缺 error 字段：%s", buf.String())
	}
}

func TestBadInputExitCode(t *testing.T) {
	// 只有一列 → 两组比较缺数据 → 退出码 2（输入校验）。
	in := `{"columns":[[1,2,3]]}`
	_, err := runCLI(t, in, "--test", "analyze")
	if err == nil {
		t.Fatal("应报错")
	}
	if exitCode(err) != exitInput {
		t.Errorf("exitCode = %d, want %d", exitCode(err), exitInput)
	}
}

func TestUnknownTestExitCode(t *testing.T) {
	in := `{"columns":[[1,2,3],[4,5,6]]}`
	_, err := runCLI(t, in, "--test", "nosuchtest")
	if err == nil {
		t.Fatal("应报错")
	}
	if exitCode(err) != exitInput {
		t.Errorf("exitCode = %d, want %d", exitCode(err), exitInput)
	}
}

func TestMWUFallbackFromStdin(t *testing.T) {
	// 对数正态（非正态）→ 自动降级 Mann-Whitney（与 stats 层同断言）。
	in := `{"columns":[[2.72,7.39,20.09,54.6,148.4,403.4,1096.6,2981,8103,22026],[30002.7,30007.4,30020.1,30054.6,30148.4,30403.4,31096.6,32981,38103,52026]]}`
	out, err := runCLI(t, in, "--test", "analyze")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Test string `json:"Test"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("输出非 JSON：%v\n%s", err, out)
	}
	if r.Test != "Mann-Whitney U test" {
		t.Errorf("Test = %q, want Mann-Whitney U test（自动降级）", r.Test)
	}
}

func TestReportFlagMD(t *testing.T) {
	// --report md：输出 Markdown 论文报告，不再输出 JSON。
	in := `{"columns":[[6.2,6.6,7.1,7.4,7.6,7.9,8,8.3,8.4,8.5,8.6,8.8,8.8,9.1,9.2,9.4,9.4,9.7,9.9,10.2,10.4,10.8,11.3,11.9],[8.1,8.8,9,9.5,9.5,9.8,9.9,10.3,10.4,10.6,10.7,10.9,10.9,11.1,11.4,12]]}`
	out, err := runCLI(t, in, "--report", "md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "## Student's t-test") {
		t.Errorf("--report md 输出异常：\n%s", out)
	}
	if strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Error("--report md 不应输出 JSON")
	}
}

func TestReportFlagCSV(t *testing.T) {
	// --report csv：列联表 → χ² → CSV 结果表。
	in := `{"columns":[[30,10],[20,20]]}`
	out, err := runCLI(t, in, "--test", "chi2", "--report", "csv")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Chi-square test of independence,5.333,1,0.021,0.258,,") {
		t.Errorf("--report csv 输出异常：\n%s", out)
	}
}

func TestReportFlagUnknown(t *testing.T) {
	_, err := runCLI(t, "", "--report", "pdf")
	if err == nil {
		t.Fatal("未知报告格式应报错")
	}
	if exitCode(err) != exitInput {
		t.Errorf("exitCode = %d, want %d", exitCode(err), exitInput)
	}
}

func TestLillieforsRejectsMultiColumn(t *testing.T) {
	// 正态性只测单一样本：多列时不再静默取第一列，明确报输入错误（退出码 2）。
	in := `{"columns":[[1,2,3,4,5],[6,7,8,9,10]]}`
	_, err := runCLI(t, in, "--test", "lilliefors")
	if err == nil {
		t.Fatal("多列输入 lilliefors 应报错")
	}
	if exitCode(err) != exitInput {
		t.Errorf("exitCode = %d, want %d", exitCode(err), exitInput)
	}
}

func TestCorrelationZeroVarianceExitCode(t *testing.T) {
	// 常数列：不再是 JSON 序列化失败的"内部错误"，而是明确的输入错误（退出码 2）。
	in := `{"columns":[[1,1,1],[2,2,2]]}`
	_, err := runCLI(t, in, "--test", "pearson")
	if err == nil {
		t.Fatal("常数列相关应报错")
	}
	if exitCode(err) != exitInput {
		t.Errorf("exitCode = %d, want %d（方差为零属输入错误，而非内部错误）", exitCode(err), exitInput)
	}
}
