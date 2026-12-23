package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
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

func TestCombinedPaper(t *testing.T) {
	cfg := `{"type":"descriptive","style":{"preset":"journal_compact","language":"en"},"variables":[{"field":"x","type":"continuous"}],"plot":{"type":"boxplot","y":"x","width_mm":100,"height_mm":80}}`
	path := filepath.Join(t.TempDir(), "cfg.json")
	run := func(c string) (string, error) {
		if e := os.WriteFile(path, []byte(c), 0600); e != nil {
			t.Fatal(e)
		}
		return runCLI(t, `[{"x":2},{"x":4}]`, "--config", path, "--report", "paper")
	}
	out, err := run(cfg)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader([]byte(out)), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]string{}
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		parts[f.Name] = string(b)
		if !strings.HasSuffix(f.Name, "png") && xml.Unmarshal(b, new(any)) != nil {
			t.Fatal(f.Name)
		}
	}
	doc := parts["word/document.xml"]
	for _, s := range []string{"w:tblHeader", "w:cantSplit", "w:drawing", `cx="3600000" cy="2880000"`, `w:sz w:val="18"`, "3.00 ± 1.41"} {
		if !strings.Contains(doc, s) {
			t.Error(s)
		}
	}
	if !strings.Contains(parts["word/_rels/document.xml.rels"], "media/figure.png") || !strings.HasPrefix(parts["word/media/figure.png"], "\x89PNG") {
		t.Fatal("图像或关系缺失")
	}
	if _, err = run(strings.Replace(cfg, "100", "380", 1)); err == nil {
		t.Error("版心溢出")
	}
}

func TestTemplate(t *testing.T) {
	out, err := runCLI(t, "", "--template", "baseline")
	if err != nil || !json.Valid([]byte(out)) || !strings.Contains(out, "variables") {
		t.Fatal(err)
	}
	if _, err = runCLI(t, "", "--template", "../bad"); err == nil {
		t.Fatal("非法模板")
	}
}

func TestOracleChange(t *testing.T) {
	out, err := runCLI(t, "", "--config", "../../examples/change.json", "--data", "../../examples/paired.csv")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Analysis struct {
			Measures []struct {
				Result struct {
					P, DoF float64
					CI     [2]float64
				}
			}
		}
	}
	if err = json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	r := doc.Analysis.Measures[0].Result
	if r.P < .00228706722 || r.P > .00228706723 || r.DoF < 13.15171 || r.DoF > 13.15172 || r.CI[0] > -3.14436 || r.CI[1] < -.85564 || !strings.Contains(out, "-2.000") {
		t.Fatal(r)
	}
}
func TestAdjustmentAgreement(t *testing.T) {
	cfg := `{"type":"comparison","group_by":"g","adjust":"holm","variables":[{"field":"x","type":"continuous","test":"welch"},{"field":"y","type":"continuous","test":"welch"}],"plot":{"type":"boxplot","y":"x","result_id":"x"}}`
	path := filepath.Join(t.TempDir(), "cfg.json")
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, `[{"g":"A","x":1,"y":1},{"g":"A","x":2,"y":2},{"g":"B","x":5,"y":5},{"g":"B","x":6,"y":6}]`, "--config", path, "--report", "html")
	if err != nil || strings.Count(out, "0.060") != 3 || !strings.Contains(out, "holm") {
		t.Error("校正值应在表格和图中一致", err)
	}
}

func TestMatrixReports(t *testing.T) {
	for name, items := range map[string][]string{"correlation": {"0.840", "0.822", "0.700", "holm"}, "regression": {"0.777", "0.058", "1.588", "0.706"}, "scale": {"0.917", "16.855", "0.001", "Bartlett"}} {
		args := []string{"--config", "../../examples/" + name + ".json", "--data", "../../examples/items.csv", "--report", "html"}
		out, err := runCLI(t, "", args...)
		if err != nil {
			t.Error(err)
			continue
		}
		for _, s := range items {
			if !strings.Contains(out, s) {
				t.Error(name, s)
			}
		}
	}
}
func TestForest(t *testing.T) {
	out, err := runCLI(t, "", "--config", "../../examples/forest.json", "--data", "../../examples/paired.csv", "--report", "svg")
	if err != nil || !strings.Contains(out, "-2.000") || !strings.Contains(out, "-3.144") || !strings.Contains(out, "对照组") {
		t.Error("缺少变化差、CI 或组序", err)
	}
}

func TestBundle(t *testing.T) {
	cfg := `{"type":"descriptive","subject_id":"id","style":{"language":"en"},"variables":[{"field":"x","label":"a|<b>","type":"continuous"}],"plot":{"type":"boxplot","y":"x"}}`
	path := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	data := `[{"id":"private1","x":2},{"id":"private2","x":4}]`
	args := []string{"--config", path, "--report", "bundle"}
	out, err := runCLI(t, data, args...)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader([]byte(out)), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		files[f.Name] = string(b)
		if bytes.Contains(b, []byte("private1")) {
			t.Fatal(f.Name)
		}
	}
	for _, key := range []string{"config.json", "results.json", "version.txt", "table.md", "paper.docx", "figure.svg", "figure.png", "preview.html"} {
		if files[key] == "" {
			t.Error(key)
		}
	}
	if !strings.Contains(files["table.md"], `a\|&lt;b&gt;`) || !strings.Contains(files["table.md"], "3.00 ± 1.41") {
		t.Error(files["table.md"])
	}
	if err = os.WriteFile(path, []byte(files["config.json"]), 0600); err != nil {
		t.Fatal(err)
	}
	replay, err := runCLI(t, data, args[:2]...)
	if err != nil || strings.TrimSpace(replay) != strings.TrimSpace(files["results.json"]) {
		t.Error("结果不可复现", err)
	}
}

func TestRejectAmbiguousJSON(t *testing.T) {
	if _, err := parseJSON([]byte(`{"groups":{"a":[1,2],"a":[2,3],"b":[1,2]}}`)); err == nil {
		t.Error("重复组名")
	}
	var r request
	if err := decodeOne(strings.NewReader(`{"type":"paired","type":"baseline"}`), &r); err == nil {
		t.Error("重复配置")
	}
	if _, err := studyRows(strings.NewReader(`[{"x":1,"x":2}]`), ""); err == nil {
		t.Error("重复观测")
	}
	if _, err := csvRows([]byte("x\n\xff\n")); err == nil {
		t.Error("非法编码")
	}
}
func TestTemplateToFile(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "plan.json")
	out, err := runCLI(t, "", "--template", "baseline", "--out", dest)
	if err != nil || out != "" {
		t.Fatal(err)
	}
	b, e := os.ReadFile(dest)
	if e != nil || !json.Valid(b) {
		t.Fatal(e)
	}
}
