package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yn-lo/gostats/stats"
)

func TestRejectBadData(t *testing.T) {
	for _, tc := range []struct{ name, data string }{
		{"ttest", `{"columns":[[5,null,7],[1,2,3]]}`},
		{"ttest", `{"groups":{"A":[1,null],"B":[2,3]}}`},
		{"ttest", `{"columns":[[1,2],[3,4],[5,6]]}`},
		{"mwu", `{"groups":{"a":[1],"b":[2],"c":[3]}}`},
		{"ttest", `{"columns":[[1,2],[3,4]],"groups":{"a":[1]}}`},
		{"chi2", `{"columns":[[-1,6],[6,4]]}`},
		{"pearson", `{"columns":[[1,2],[3,4]]}`},
		{"spearman", `{"columns":[[1,2],[3,4]]}`},
		{"paired", `{"groups":{"A":[1,2],"B":[3,5]}}`},
		{"ttest", `{"columns":[[1,2],[3,4]],"groups":null}`},
		{"fisher", `{"columns":[[-1,6],[6,4]]}`},
		{"wilcoxon", `{"columns":[[1,2,3],[1,2,3]]}`},
		{"anova", `{"columns":[[1],[2]]}`},
		{"anova", `{"columns":[[1,1],[2,2]]}`},
	} {
		for _, format := range []string{"json", "md", "csv"} {
			out, err := runCLI(t, tc.data, "--test", tc.name, "--report", format)
			if err == nil || exitCode(err) != 2 || out != "" {
				t.Errorf("%s/%s %s: %v", tc.name, format, tc.data, err)
			}
		}
	}
}

func TestCSVShape(t *testing.T) {
	for _, tc := range []struct {
		csv, format string
		n           float64
	}{
		{"A,100\nA,1\nA,2\nB,3\nB,4\n", "auto", 5},
		{"group,value\n1,10\n1,11\n2,10\n2,11\n", "auto", 4},
		{"1,10\n1,11\n2,10\n2,11\n", "long", 4},
		{"1,10\n1,11\n2,10\n2,11\n", "wide", 8},
		{"a,b\n1,2\n3,Inf\n", "wide", 0},
		{"A,NaN\nA,1\nA,2\nB,3\nB,4\n", "long", 0},
		{"1,\n2,3\n3,4\n", "auto", 0},
	} {
		path := filepath.Join(t.TempDir(), "data.csv")
		if err := os.WriteFile(path, []byte(tc.csv), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := runCLI(t, "", "--test", "anova", "--data", path, "--format", tc.format)
		if tc.n == 0 {
			if err == nil || exitCode(err) != 2 {
				t.Errorf("invalid CSV %q: %v", tc.csv, err)
			}
			continue
		}
		var r stats.Result
		if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Stats["n_total"] != tc.n {
			t.Errorf("CSV %q %s: %s %v", tc.csv, tc.format, out, err)
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestReportFields(t *testing.T) {
	r := stats.Result{Test: "Fisher's exact test", EffectSizes: []stats.EffectSizeEntry{{Type: "odds_ratio", Value: 0}}, P: 0.0002}
	if s := notation(r); s != "p < 0.001, OR = 0.000" {
		t.Error(s)
	}
	if err := renderCSV(failedWriter{}, r); err == nil {
		t.Error("lost flush error")
	}
	var b strings.Builder
	if err := renderCSV(&b, r); err != nil || !strings.Contains(b.String(), ",<0.001,0.000,") {
		t.Error(b.String(), err)
	}
}

func TestUnavailableAndSmallCorrelation(t *testing.T) {
	if _, err := runCLI(t, `{"columns":[[1,2,3,4,5]]}`, "--test", "lilliefors"); err == nil || exitCode(err) != 3 {
		t.Errorf("lilliefors: %v", err)
	}
	for _, method := range []string{"pearson", "spearman"} {
		out, err := runCLI(t, `{"columns":[[1,2,3],[1,2,3]]}`, "--test", method)
		if err != nil || !strings.Contains(out, `"CI":null`) || !strings.Contains(out, "不提供") {
			t.Errorf("%s: %s %v", method, out, err)
		}
	}
}
