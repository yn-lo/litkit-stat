package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPaperCLI(t *testing.T) {
	for _, example := range []string{"baseline", "paired"} {
		base := "../../examples/" + example
		args := []string{"--config", base + ".json", "--data", base + ".csv"}
		out, err := runCLI(t, "", args...)
		if err != nil || !json.Valid([]byte(out)) || !strings.Contains(out, "measures") {
			t.Fatal(err, out)
		}
		out, err = runCLI(t, "", append(args, "--report", "html")...)
		if err != nil || !strings.Contains(out, "<table") {
			t.Fatal(err, out)
		}
		dest := filepath.Join(t.TempDir(), "result.docx")
		args = append(args, "--report", "docx", "--out", dest)
		out, err = runCLI(t, "", args...)
		b, e := os.ReadFile(dest)
		if err != nil || e != nil || !strings.HasPrefix(string(b), "PK") || out != "" {
			t.Fatal(err, e, out)
		}
		if _, err = runCLI(t, "", args...); err == nil {
			t.Fatal("不得覆盖已有文件")
		}
	}
}

func TestRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.json")
	cfg := `{"type":"metrics","variables":[{"field":"x","type":"continuous","display":"{mean}"}]}`
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--config", path}
	out, err := runCLI(t, `[{"x":2},{"x":4}]`, args...)
	if err != nil || !strings.Contains(out, `"mean":3`) {
		t.Fatal(out, err)
	}
	for _, in := range []string{`[{"x":null}]`, `[{"x":true}]`, `[{"x":1}] []`, `[{}]`} {
		if _, err = runCLI(t, in, args...); err == nil || exitCode(err) != 2 {
			t.Error(in, err)
		}
	}
}

func TestStudyPlot(t *testing.T) {
	base := "../../examples/paired"
	args := []string{"--config", base + ".json", "--data", base + ".csv"}
	out, err := runCLI(t, "", append(args, "--report", "svg")...)
	if err != nil || !strings.Contains(out, "<svg") || !strings.Contains(out, "干预后") {
		t.Fatal(out, err)
	}
	out, err = runCLI(t, "", append(args, "--report", "html")...)
	if err != nil || !strings.Contains(out, "<svg") || !strings.Contains(out, "<table") {
		t.Fatal(err)
	}
}

func TestSharedPStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "paper.json")
	cfg := `{"type":"comparison","group_by":"arm","style":{"p_decimals":2,"p_threshold":0.05},"variables":[{"field":"x","type":"continuous","test":"welch"}],"plot":{"type":"boxplot","y":"x","result_id":"x"}}`
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, `[{"arm":"A","x":1},{"arm":"A","x":2},{"arm":"B","x":5},{"arm":"B","x":6}]`, "--config", path, "--report", "html")
	if err != nil || strings.Count(out, "&lt;0.05")+strings.Count(out, "&lt; 0.05") != 2 {
		t.Fatal("表图 p 阈值不一致", err)
	}
}
