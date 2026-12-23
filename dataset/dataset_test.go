package dataset

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func study() (Plan, []Row) {
	return Plan{SubjectID: "id", GroupBy: "arm", GroupOrder: []string{"B", "A"}, Missing: "exclude", Variables: []Variable{
			{Field: "score", Type: "continuous", Test: "welch", Unit: "分", Display: "{mean} ± {sd} (n={valid}, 缺失={missing})"},
			{Field: "sex", Type: "categorical", Denominator: "group_total"},
		}}, []Row{
			{"id": "P1", "arm": "A", "score": "1", "sex": "F"},
			{"id": "P2", "arm": "B", "score": "4", "sex": "M"},
			{"id": "P3", "arm": "B", "score": "5", "sex": ""},
			{"id": "P4", "arm": "A", "score": "3", "sex": "M"},
			{"id": "P5", "arm": "A", "score": "", "sex": "F"},
		}
}

func TestStudy(t *testing.T) {
	p, rows := study()
	a, err := Analyze(p, rows)
	if err != nil {
		t.Fatal(err)
	}
	m := a.Measures[0]
	s := m.Series[1]
	if m.Result.Test != "Welch t-test" || m.Result.Stats["mean1"] != 4.5 || s.Name != "A" || s.Raw["valid"] != 2 || s.Raw["missing"] != 1 || m.Overall.Raw["mean"] != 3.25 || s.Raw["sd"] != math.Sqrt(2) {
		t.Fatalf("%+v", m)
	}
	txt, err := Format(m.Display, s.Raw, 1)
	if err != nil || txt != "2.0 ± 1.4 (n=2, 缺失=1)" {
		t.Fatal(txt, err)
	}
	if a.Measures[1].Series[0].Levels[1].Raw["percent"] != 50 {
		t.Fatal("分母应包含缺失")
	}
	p.Variables[1].Denominator = "group_valid"
	a, err = Analyze(p, rows)
	if err != nil || a.Measures[1].Series[0].Levels[1].Raw["percent"] != 100 {
		t.Fatal(err)
	}
	b, err := json.Marshal(a)
	if err != nil || strings.Contains(string(b), "P1") {
		t.Fatal(string(b), err)
	}
}

func TestRejectInvalidStudy(t *testing.T) {
	for name, bad := range map[string]func(*Plan, []Row){
		"unannounced missing": func(p *Plan, _ []Row) { p.Missing = "" },
		"typo":                func(p *Plan, _ []Row) { p.Variables[0].Display = "{medain}" },
		"incompatible":        func(p *Plan, _ []Row) { p.Variables[1].Display = "{mean}" },
		"no denominator":      func(p *Plan, r []Row) { r[1]["sex"] = ""; p.Variables[1].Denominator = "group_valid" },
		"id":                  func(p *Plan, r []Row) { r[1]["id"] = "P1" },
		"duplicate": func(p *Plan, _ []Row) {
			p.Variables = append(p.Variables, Variable{Field: "score", Type: "continuous", Unit: "mg"})
		},
		"absent":    func(p *Plan, r []Row) { delete(r[1], "score") },
		"order":     func(p *Plan, _ []Row) { p.GroupOrder = []string{"A", "A"} },
		"nonfinite": func(p *Plan, r []Row) { r[1]["score"] = "NaN" },
		"level":     func(p *Plan, _ []Row) { p.Variables[1].Levels = []string{"F"} },
	} {
		t.Run(name, func(t *testing.T) {
			p, r := study()
			bad(&p, r)
			if _, err := Analyze(p, r); err == nil {
				t.Fatal("应拒绝")
			}
		})
	}
}

func TestPaired(t *testing.T) {
	p := Plan{SubjectID: "id", TimeBy: "visit", TimeOrder: []string{"pre", "post"}, Variables: []Variable{{Field: "x", Type: "continuous", Test: "paired"}}}
	rows := []Row{{"id": "b", "visit": "post", "x": "13"}, {"id": "a", "visit": "pre", "x": "3"}, {"id": "b", "visit": "pre", "x": "9"}, {"id": "a", "visit": "post", "x": "5"}}
	a, err := Analyze(p, rows)
	if err != nil {
		t.Fatal(err)
	}
	m := a.Measures[0]
	if m.Series[2].Raw["mean"] != 3 || m.Result.Statistic != 3 {
		t.Fatalf("%+v", m)
	}
	if _, err = Analyze(p, rows[:3]); err == nil {
		t.Fatal("漏访")
	}
	p.Missing = "exclude"
	rows = append(rows, Row{"id": "c", "visit": "pre", "x": "8"})
	a, err = Analyze(p, rows)
	if err != nil || a.Measures[0].Series[0].Raw["missing"] != 1 {
		t.Fatal(err)
	}
	rows[3]["visit"] = "pre"
	if _, err = Analyze(p, rows); err == nil {
		t.Fatal("重复采样")
	}
}

func TestFormat(t *testing.T) {
	for _, item := range []string{"", "{mean", "{other}", "{{mean}}", "{mean} }", "{mean+1}", "text"} {
		if _, err := Format(item, map[string]float64{"mean": 2}, 1); err == nil {
			t.Error(item)
		}
	}
}

func TestPairOverflow(t *testing.T) {
	p := Plan{SubjectID: "id", TimeBy: "t", TimeOrder: []string{"a", "b"}, Variables: []Variable{{Field: "x", Type: "continuous", Display: "{mean}"}}}
	if _, err := Analyze(p, []Row{{"id": "1", "t": "a", "x": "-1e308"}, {"id": "1", "t": "b", "x": "1e308"}}); err == nil {
		t.Error("差值溢出")
	}
}

func TestListwise(t *testing.T) {
	p := Plan{Type: "correlation", Missing: "exclude", Variables: []Variable{{Field: "x", Type: "continuous"}, {Field: "y", Type: "continuous"}}}
	rows := []Row{{"x": "1", "y": "2"}, {"x": "", "y": "500"}, {"x": "2", "y": "3"}, {"x": "3", "y": "2"}, {"x": "4", "y": "7"}}
	a, err := Analyze(p, rows)
	if err != nil || a.Measures[1].Series[0].Raw["valid"] != 4 || a.Measures[1].Series[0].Raw["mean"] != 3.5 {
		t.Fatal("全部列使用同一组完整病例", err)
	}
	rows[1]["y"] = "invalid"
	if _, err = Analyze(p, rows); err == nil {
		t.Fatal("排除缺失不能掩盖非数值")
	}
}

func TestDeclaredDesign(t *testing.T) {
	for _, name := range []string{"paired", "change", "bad", "comparison"} {
		p := Plan{Type: name, Variables: []Variable{{Field: "x", Type: "continuous"}}}
		if _, err := Analyze(p, []Row{{"x": "1"}, {"x": "2"}}); err == nil {
			t.Errorf("错误研究设计 %s", name)
		}
	}
}
func TestChangeOrder(t *testing.T) {
	p := Plan{Type: Change, SubjectID: "id", GroupBy: "arm", GroupOrder: []string{"A", "B"}, TimeBy: "visit", TimeOrder: []string{"pre", "post"}, Missing: "exclude", Variables: []Variable{{Field: "score", Type: "continuous", Test: "welch"}}}
	var rows []Row
	for i, score := range []string{"1", "3", "5", "6", ""} {
		id := string(rune('a' + i))
		arm := "A"
		if i >= 2 {
			arm = "B"
		}
		rows = append(rows, Row{"id": id, "arm": arm, "visit": "post", "score": score}, Row{"id": id, "arm": arm, "visit": "pre", "score": "2"})
	}
	a, err := Analyze(p, rows)
	if err != nil {
		t.Fatal(err)
	}
	m := a.Measures[0]
	if *m.Estimate != -3.5 || m.Series[1].Raw["missing"] != 1 || m.Overall.Raw["valid"] != 4 {
		t.Fatal(m)
	}
	p.GroupOrder = []string{"B", "A"}
	b, err := Analyze(p, rows)
	if err != nil {
		t.Fatal(err)
	}
	if *b.Measures[0].Estimate != 3.5 || math.Abs(b.Measures[0].Result.P-m.Result.P) > 1e-10 {
		t.Fatal("反转组序错误")
	}
}
