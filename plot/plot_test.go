package plot

import (
	"bytes"
	"encoding/xml"
	"github.com/yn-lo/gostats/dataset"
	"image/png"
	"strings"
	"testing"
)

func fixture(t *testing.T) dataset.Analysis {
	t.Helper()
	a, err := dataset.Analyze(dataset.Plan{GroupBy: "arm", GroupOrder: []string{"A", "B"}, Variables: []dataset.Variable{
		{Field: "x", Type: "continuous", Test: "welch"}, {Field: "y", Type: "continuous"}, {Field: "sex", Type: "categorical"},
	}}, []dataset.Row{
		{"arm": "A", "x": "1", "y": "5", "sex": "M"}, {"arm": "A", "x": "3", "y": "4", "sex": "F"},
		{"arm": "B", "x": "6", "y": "3", "sex": "M"}, {"arm": "B", "x": "5", "y": "4", "sex": "M"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPlot(t *testing.T) {
	a := fixture(t)
	for _, spec := range []Spec{
		{Type: "boxplot", Y: "x", ResultID: "x", ShowPoints: true},
		{Type: "scatter", Y: "y", X: "x"},
		{Type: "bar", Y: "sex", Level: "M"},
		{Type: "line", Y: "x"},
		{Type: "errorbar", Y: "x"},
		{Type: "histogram", Y: "y", Arm: "A", Bins: 4},
	} {
		t.Run(spec.Type, func(t *testing.T) {
			spec.Style.Language = "en"
			spec.Title = "A < B & C"
			spec.WidthMM = 127
			spec.HeightMM = 76.2
			spec.DPI = 100
			p, err := Build(a, spec)
			if err != nil {
				t.Fatal(err)
			}
			svg := p.SVG()
			if err = xml.Unmarshal(svg, new(any)); err != nil || !bytes.Contains(svg, []byte("A &lt; B &amp; C")) || bytes.Contains(svg, []byte("NaN")) {
				t.Fatal(err, string(svg))
			}
			if spec.Type == "boxplot" && !strings.Contains(string(svg), "p = ") {
				t.Error("缺 p 值")
			}
			b, err := p.PNG(nil)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(b))
			if err != nil || cfg.Width != 500 || cfg.Height != 300 || !bytes.Contains(b, []byte("pHYs")) {
				t.Error(cfg, err)
			}
		})
	}
}

func TestPlotRejectsMismatch(t *testing.T) {
	for _, spec := range []Spec{
		{Type: "boxplot", Y: "x", ResultID: "y"},
		{Type: "scatter", Y: "y", X: "x", ResultID: "y"},
		{Type: "bar", Y: "sex", Level: "absent"},
		{Type: "line", Y: "sex"},
		{Type: "paired", Y: "x"},
		{Type: "histogram", Y: "x", Bins: 1000},
		{Type: "boxplot", Y: "x", DPI: 20000},
	} {
		if _, err := Build(fixture(t), spec); err == nil {
			t.Error(spec)
		}
	}
}

func TestPaired(t *testing.T) {
	a, err := dataset.Analyze(dataset.Plan{SubjectID: "id", TimeBy: "t", TimeOrder: []string{"pre", "post"}, Variables: []dataset.Variable{{Field: "x", Type: "continuous", Test: "paired"}}}, []dataset.Row{
		{"id": "1", "t": "pre", "x": "1"}, {"id": "2", "t": "post", "x": "6"}, {"id": "1", "t": "post", "x": "2"}, {"id": "2", "t": "pre", "x": "3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Build(a, Spec{Y: "x", Type: "paired", ResultID: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(p.SVG(), []byte("NaN")) || !bytes.Contains(p.SVG(), []byte("post")) {
		t.Fatal("paired")
	}
}

func TestBarDenominator(t *testing.T) {
	a, err := dataset.Analyze(dataset.Plan{Missing: "exclude", Variables: []dataset.Variable{{Field: "sex", Type: "categorical", Denominator: "group_total"}}}, []dataset.Row{{"sex": "F"}, {"sex": ""}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Build(a, Spec{Type: "bar", Y: "sex", Level: "F"})
	if err != nil || !bytes.Contains(p.SVG(), []byte("n=2")) {
		t.Fatal("应显示百分比分母", err)
	}
	if _, err := Build(fixture(t), Spec{Type: "boxplot", X: "typo", Y: "x"}); err == nil {
		t.Error("错误的横轴绑定")
	}
}

func TestTiedPairsRemainVisible(t *testing.T) {
	a, err := dataset.Analyze(dataset.Plan{SubjectID: "id", TimeBy: "t", TimeOrder: []string{"a", "b"}, Variables: []dataset.Variable{{Field: "x", Type: "continuous"}}}, []dataset.Row{
		{"id": "1", "t": "a", "x": "1"}, {"id": "2", "t": "a", "x": "1"}, {"id": "2", "t": "b", "x": "3"}, {"id": "1", "t": "b", "x": "2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Build(a, Spec{Type: "paired", Y: "x"})
	if err != nil {
		t.Fatal(err)
	}
	var paths []mark
	for _, m := range p.marks {
		if m.kind == line && m.stroke == "#98a9b3" {
			paths = append(paths, m)
		}
	}
	if len(paths) != 2 || paths[0].x == paths[1].x || paths[0].y != paths[1].y || paths[0].v <= paths[1].v {
		t.Fatal("相同分值应水平错开且不改变配对", paths)
	}
}
