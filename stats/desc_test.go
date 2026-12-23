package stats

import "testing"

// 描述统计教科书已知数据：x=[1..5] 手算 Mean=3, SD=√2.5, Median=3, Q1=2, Q3=4。

func TestDescribe(t *testing.T) {
	d, err := Describe([]float64{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	if d.N != 5 {
		t.Errorf("N = %d, want 5", d.N)
	}
	if !almostEq(d.Mean, 3, 1e-9) {
		t.Errorf("Mean = %v, want 3", d.Mean)
	}
	if !almostEq(d.SD, 1.5811388300841898, 1e-9) {
		t.Errorf("SD = %v, want √2.5", d.SD)
	}
	if !almostEq(d.Median, 3, 1e-9) {
		t.Errorf("Median = %v, want 3", d.Median)
	}
	if !almostEq(d.Q1, 2, 1e-9) {
		t.Errorf("Q1 = %v, want 2", d.Q1)
	}
	if !almostEq(d.Q3, 4, 1e-9) {
		t.Errorf("Q3 = %v, want 4", d.Q3)
	}
	if !almostEq(d.IQR, 2, 1e-9) {
		t.Errorf("IQR = %v, want 2", d.IQR)
	}
	if !almostEq(d.Min, 1, 1e-9) || !almostEq(d.Max, 5, 1e-9) {
		t.Errorf("Min/Max = %v/%v, want 1/5", d.Min, d.Max)
	}
}

func TestDescribeEmpty(t *testing.T) {
	if _, err := Describe(nil); err != ErrEmpty {
		t.Errorf("空样本应报 ErrEmpty，got %v", err)
	}
}

func TestDescribeSingleton(t *testing.T) {
	if _, err := Describe([]float64{5}); err != ErrTooSmall {
		t.Error(err)
	}
}
