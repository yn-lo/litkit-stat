package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/yn-lo/gostats/stats"
)

// TestOracleR 始终核对 R 固定答案；有 Rscript 时额外实时对拍，绝不更新基线。
func TestOracleR(t *testing.T) {
	const dir = "../../.harness/constraints/oracle/"
	data, err := os.ReadFile(dir + "answers.csv")
	if err != nil {
		t.Fatal(err)
	}
	compareOracle(t, data)
	t.Run("live", func(t *testing.T) {
		path, err := exec.LookPath("Rscript")
		if err != nil {
			t.Skip("未找到 Rscript，已验证离线答案")
		}
		live, err := exec.Command(path, "--vanilla", dir+"reference.R").Output()
		if err != nil {
			t.Fatal(err)
		}
		compareOracle(t, live)
	})
}

func compareOracle(t *testing.T, data []byte) {
	t.Helper()
	inputs := map[string]string{
		"shapiro": `[[2.72,7.39,20.09,54.6,148.4,403.4,1096.6,2981,8103,22026]]`,
		"ks":      `[[0,2,4,6,8,10,12,14,16],[9,11,13,15,17,19,21,23,25]]`,
		"welch":   `[[-5,0,5,10,15],[-1,-0.9,-0.8,-0.7,-0.6,-0.5,-0.4,-0.3,-0.2,-0.1,0,0.1,0.2,0.3,0.4,0.5,0.6,0.7,0.8,0.9,1]]`,
		"chi2":    `[[30,20],[10,20]]`,
		"pearson": `[[1,2,3,4],[2,4,5,7]]`,
		"kruskal": `[[1,2,3],[4,5],[6,7,8,9]]`,
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		name := row[0]
		input, ok := inputs[name]
		if !ok {
			t.Fatalf("意外或重复的答案 %q", name)
		}
		delete(inputs, name)
		out, err := runCLI(t, `{"columns":`+input+"}", "--test", name)
		if err != nil {
			t.Fatal(name, err)
		}
		var got stats.Result
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		for i, v := range []float64{got.Statistic, got.P} {
			ref, err := strconv.ParseFloat(row[i+1], 64)
			if err != nil || math.IsNaN(ref) || math.IsInf(ref, 0) || math.Abs(v-ref) > 1e-12+1e-7*math.Abs(ref) {
				t.Errorf("%s 第 %d 列 got %.15g want %s", name, i+2, v, row[i+1])
			}
		}
	}
	if len(inputs) != 0 {
		t.Errorf("缺失 R 答案 %v", inputs)
	}
}

func TestOracleRandom(t *testing.T) {
	const dir = "../../.harness/constraints/oracle/"
	data, err := os.ReadFile(dir + "random.csv")
	if err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, b []byte) {
		t.Helper()
		rows, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
		if err != nil || len(rows) != 72 {
			t.Fatal(len(rows), err)
		}
		seen := map[string]bool{}
		for i, row := range rows {
			if len(row) != 8 || row[0] != []string{"welch", "paired", "pearson"}[i%3] || seen[row[0]+row[1]] {
				t.Fatalf("第 %d 行基线格式错误或重复", i+1)
			}
			seen[row[0]+row[1]] = true
			input := `{"columns":[[` + strings.ReplaceAll(row[1], " ", ",") + "],[" + strings.ReplaceAll(row[2], " ", ",") + "]]}"
			out, err := runCLI(t, input, "--test", row[0])
			if err != nil {
				t.Fatal(i, err)
			}
			var r stats.Result
			if err = json.Unmarshal([]byte(out), &r); err != nil || r.CI == nil {
				t.Fatal(i, err)
			}
			for k, x := range []float64{r.Statistic, r.P, r.DoF, r.CI[0], r.CI[1]} {
				want, err := strconv.ParseFloat(row[k+3], 64)
				if err != nil || math.IsNaN(want) || math.IsInf(want, 0) || math.Abs(x-want) > 1e-12+1e-7*math.Abs(want) {
					t.Errorf("%d %s %d got %.12g want %.12g", i, row[0], k, x, want)
				}
			}
		}
	}
	check(t, data)
	t.Run("live", func(t *testing.T) {
		path, e := exec.LookPath("Rscript")
		if e != nil {
			t.Skip("未安装 Rscript")
		}
		b, e := exec.Command(path, "--vanilla", dir+"random.R").Output()
		if e != nil {
			t.Fatal(e)
		}
		check(t, b)
	})
}
