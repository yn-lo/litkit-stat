package stats

import "testing"

// Analyze 决策链：正态数据走 t / 非正态自动落 Mann-Whitney（设计文档 TDD 要求）。

func TestAnalyzeNormalDataUsesTTest(t *testing.T) {
	// bigbend/boxcanyon：两组均通过 Lilliefors 正态性 → 独立 t（与任务3 教科书算例同值）
	r, err := Analyze(bigbend, boxcanyon)
	if err != nil {
		t.Fatal(err)
	}
	if r.Test != "Student's t-test" {
		t.Fatalf("Test = %q, want Student's t-test", r.Test)
	}
	if !almostEq(r.Statistic, -3.0932989351, 1e-6) {
		t.Errorf("Statistic = %v, want -3.093299", r.Statistic)
	}
	if !almostEq(r.P, 0.0037014357, 1e-6) {
		t.Errorf("P = %v, want 0.0037014", r.P)
	}
	if len(r.Checks) != 2 {
		t.Fatalf("Checks 应有 2 条正态性校验，got %d", len(r.Checks))
	}
	for _, c := range r.Checks {
		if !c.Pass {
			t.Errorf("正态数据应全部 PASS：%s p=%v", c.Name, c.PValue)
		}
		if c.Tell == "" {
			t.Error("Tell（白话补救）缺失")
		}
	}
}

func TestAnalyzeNonNormalFallsBackToMWU(t *testing.T) {
	// x 为对数正态（Lilliefors p≈0.002 < 0.05），y 整体高于 x → 自动降级 Mann-Whitney。
	// 全部 y > x 时精确 U=0，双侧 p=2/C(20,10)。
	x := []float64{2.72, 7.39, 20.09, 54.6, 148.4, 403.4, 1096.6, 2981, 8103, 22026}
	y := []float64{30002.7, 30007.4, 30020.1, 30054.6, 30148.4, 30403.4, 31096.6, 32981, 38103, 52026}
	r, err := Analyze(x, y)
	if err != nil {
		t.Fatal(err)
	}
	if r.Test != "Mann-Whitney U test" {
		t.Fatalf("Test = %q, want Mann-Whitney U test（应自动降级）", r.Test)
	}
	if !almostEq(r.Statistic, 0, 1e-9) {
		t.Errorf("Statistic = %v, want 0（全部 y>x）", r.Statistic)
	}
	if !almostEq(r.P, 2.0/184756, 1e-9) {
		t.Errorf("P = %v, want 2/184756", r.P)
	}
	fail := false
	for _, c := range r.Checks {
		if !c.Pass {
			fail = true
		}
	}
	if !fail {
		t.Error("应有至少一条正态性校验 FAIL（触发降级）")
	}
	if r.Note == "" || !contains(r.Note, "降级") {
		t.Errorf("Note 应写明降级原因，got %q", r.Note)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
