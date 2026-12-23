package table

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"github.com/yn-lo/gostats/dataset"
	"io"
	"strings"
	"testing"
)

func sample(t *testing.T) dataset.Analysis {
	t.Helper()
	a, err := dataset.Analyze(dataset.Plan{GroupBy: "arm", Variables: []dataset.Variable{
		{Field: "x", Type: "continuous", Label: "研究 <A&B>", Test: "welch", Unit: "分"},
		{Field: "sex", Type: "categorical", Test: "fisher"},
	}}, []dataset.Row{
		{"arm": "A", "x": "1", "sex": "F"}, {"arm": "B", "x": "5", "sex": "M"},
		{"arm": "A", "x": "2", "sex": "M"}, {"arm": "B", "x": "6", "sex": "M"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTable(t *testing.T) {
	a := sample(t)
	raw := a.Measures[0].Result.P
	cfg := Options{Title: "表 1 研究 <A&B>", Columns: []string{"groups", "overall", "p_value", "effect_size", "ci"}}
	tab, err := Build(a, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 4 || tab.Rows[0].Cells[0] != "1.50 ± 0.71" || tab.Rows[2].Cells[0] != "1 (50.00%)" || tab.Rows[2].Cells[3] != "" {
		t.Fatalf("%+v", tab)
	}
	html := string(tab.HTML())
	for _, s := range []string{"&lt;A&amp;B&gt;", "<table", "colspan=\"2\"", "Welch", "Fisher"} {
		if !strings.Contains(html, s) {
			t.Error(s)
		}
	}
	if strings.Contains(html, "<A&B>") || a.Measures[0].Result.P != raw {
		t.Fatal("转义或数据改写")
	}
	buf, err := tab.DOCX()
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		t.Fatal(err)
	}
	doc := false
	for _, file := range z.File {
		f, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := xml.Unmarshal(data, new(any)); err != nil {
			t.Fatal(file.Name, err)
		}
		if file.Name == "word/document.xml" {
			doc = true
			for _, s := range []string{"w:tbl", "w:gridSpan", "w:tblHeader", "w:bottom", "1.50 ± 0.71", "&lt;A&amp;B&gt;"} {
				if !strings.Contains(string(data), s) {
					t.Error(s)
				}
			}
		}
	}
	if !doc {
		t.Error("word/document.xml")
	}
}

func TestRejectColumns(t *testing.T) {
	for _, c := range [][]string{{"bogus"}, {"groups", "groups"}, {"p_value"}} {
		if _, err := Build(sample(t), Options{Columns: c}); err == nil {
			t.Error(c)
		}
	}
}

func TestNamedResults(t *testing.T) {
	a := sample(t)
	tab, err := Build(a, Options{Columns: []string{"groups", "stat:mean1", "effect:cohen_d", "ci"}})
	if err != nil {
		t.Fatal(err)
	}
	if tab.Rows[0].Cells[2] != "1.500" || tab.Rows[1].Cells[3] != empty || tab.Rows[0].Cells[3] == empty || !strings.Contains(tab.Notes[0], "均值差") {
		t.Fatal(tab)
	}
	for _, c := range []string{"stat:typo", "effect:typo"} {
		if _, err := Build(a, Options{Columns: []string{"groups", c}}); err == nil {
			t.Error(c)
		}
	}
	if _, err := Build(a, Options{Title: "a\x00b"}); err == nil {
		t.Error("表题不能破坏 XML")
	}
}
