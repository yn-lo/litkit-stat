package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/yn-lo/gostats/stats"
)

// dataset 是 CLI 的中间数据形态：宽格式（columns，每列一组）或长格式
// （groups，组名→样本）。两种形态互斥；两两都空视为输入错误。
type dataset struct {
	columns [][]float64          // 宽格式：每列一组数据（表头为列名）
	names   []string             // 列名/组名（用于错误信息）
	groups  map[string][]float64 // 长格式：组名→样本
}

// readFile 读取数据文件（CSV）。--data 由用户显式指定，属 CLI 入口预期 I/O。
//
//nolint:gosec // G304：读取用户通过旗标指定的文件正是 CLI 的唯一 I/O 职责。
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// loadData 读取输入：--data 给 CSV 文件，缺省从 stdin 读 JSON。
func loadData(cmd *cobra.Command, path string) (*dataset, error) {
	if path != "" {
		b, err := readFile(path)
		if err != nil {
			return nil, fmt.Errorf("%w：%v", errBadInput, err)
		}
		return parseCSV(string(b))
	}
	raw, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return nil, fmt.Errorf("%w：读取 stdin 失败：%v", errBadInput, err)
	}
	return parseJSON(raw)
}

// parseCSV 解析 CSV 数据。
//
// 格式约定：
//   - 首行若含非数值单元格则视为表头（列名），否则首行即数据。
//   - 宽格式（默认）：每列一组数据，全部单元格数值。用于两组比较/配对/相关，
//     以及分类检验（列联表：每行一条记录，各列为各格计数）。
//   - 长格式：两列，首列为组标签（非数值），第二列为数值。
func parseCSV(text string) (*dataset, error) {
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w：CSV 解析失败：%v", errBadInput, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%w：空数据", errBadInput)
	}
	// 首行是否全数值 → 无表头。
	headerless := allNumeric(records[0])
	rows := records
	var names []string
	if !headerless {
		names = records[0]
		rows = records[1:]
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w：无数据行", errBadInput)
	}
	// 首列是否数值 → 宽格式；否则长格式。
	if allNumeric(rows[0]) {
		return parseWide(rows, names)
	}
	return parseLong(rows, names)
}

func parseWide(rows [][]string, names []string) (*dataset, error) {
	ncol := len(rows[0])
	cols := make([][]float64, ncol)
	for i := range cols {
		cols[i] = make([]float64, 0, len(rows))
	}
	for _, row := range rows {
		if len(row) != ncol {
			return nil, fmt.Errorf("%w：宽格式每行列数应一致（期望 %d，实际 %d）", errBadInput, ncol, len(row))
		}
		for j, cell := range row {
			v, err := strconv.ParseFloat(strings.TrimSpace(cell), 64)
			if err != nil {
				return nil, fmt.Errorf("%w：第 %d 列含非数值 %q", errBadInput, j+1, cell)
			}
			cols[j] = append(cols[j], v)
		}
	}
	if names == nil {
		names = make([]string, ncol)
		for i := range names {
			names[i] = fmt.Sprintf("列%d", i+1)
		}
	}
	return &dataset{columns: cols, names: names}, nil
}

func parseLong(rows [][]string, names []string) (*dataset, error) {
	if len(names) != 2 {
		return nil, fmt.Errorf("%w：长格式需要两列表头（组名, 数值），实际 %d 列", errBadInput, len(names))
	}
	groups := make(map[string][]float64)
	for i, row := range rows {
		if len(row) != 2 {
			return nil, fmt.Errorf("%w：长格式每行应为两列，第 %d 行实际 %d 列", errBadInput, i+1, len(row))
		}
		g := strings.TrimSpace(row[0])
		if g == "" {
			return nil, fmt.Errorf("%w：第 %d 行组名为空", errBadInput, i+1)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(row[1]), 64)
		if err != nil {
			return nil, fmt.Errorf("%w：第 %d 行数值 %q 非法", errBadInput, i+1, row[1])
		}
		groups[g] = append(groups[g], v)
	}
	return &dataset{groups: groups}, nil
}

// parseJSON 解析 stdin JSON：{"columns":[[...],...]} 或 {"groups":{name:[...],...}}。
func parseJSON(raw []byte) (*dataset, error) {
	var in struct {
		Columns [][]float64          `json:"columns"`
		Groups  map[string][]float64 `json:"groups"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, fmt.Errorf("%w：JSON 解析失败：%v", errBadInput, err)
	}
	if len(in.Columns) > 0 {
		names := make([]string, len(in.Columns))
		for i := range names {
			names[i] = fmt.Sprintf("列%d", i+1)
		}
		return &dataset{columns: in.Columns, names: names}, nil
	}
	if len(in.Groups) > 0 {
		return &dataset{groups: in.Groups}, nil
	}
	return nil, fmt.Errorf("%w：JSON 需含 columns 或 groups", errBadInput)
}

// sortedGroups 返回长格式组（按组名排序，保证确定性输出）。
func (d *dataset) sortedGroups() ([]string, [][]float64) {
	keys := make([]string, 0, len(d.groups))
	for k := range d.groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	vals := make([][]float64, len(keys))
	for i, k := range keys {
		vals[i] = d.groups[k]
	}
	return keys, vals
}

// twoColumns 取两组数据：优先宽格式前两列，其次长格式前两组（按组名排序）。
func (d *dataset) twoColumns() (x, y []float64, err error) {
	if len(d.columns) >= 2 {
		return d.columns[0], d.columns[1], nil
	}
	if len(d.groups) >= 2 {
		_, vals := d.sortedGroups()
		return vals[0], vals[1], nil
	}
	return nil, nil, fmt.Errorf("%w：两组比较需要至少两列/两组数据", errBadInput)
}

// table 取列联表：宽格式矩阵转置为 [行][列] 计数（分类检验用）。
func (d *dataset) table() ([][]int, error) {
	if len(d.columns) < 2 {
		return nil, fmt.Errorf("%w：列联表需要至少两列", errBadInput)
	}
	rows := len(d.columns[0])
	tbl := make([][]int, rows)
	for i := range tbl {
		tbl[i] = make([]int, len(d.columns))
	}
	for j, col := range d.columns {
		if len(col) != rows {
			return nil, fmt.Errorf("%w：列联表各列行数应一致", errBadInput)
		}
		for i, v := range col {
			if v != float64(int(v)) {
				return nil, fmt.Errorf("%w：列联表计数须为整数，got %v", errBadInput, v)
			}
			tbl[i][j] = int(v)
		}
	}
	return tbl, nil
}

// allNumeric 判断一行的所有单元格是否都能解析为数值。
func allNumeric(row []string) bool {
	if len(row) == 0 {
		return false
	}
	for _, cell := range row {
		if _, err := strconv.ParseFloat(strings.TrimSpace(cell), 64); err != nil {
			return false
		}
	}
	return true
}

// dispatch 按检验名路由到 stats 库对应函数；缺省走 Analyze 决策链。
func dispatch(name string, d *dataset) (stats.Result, error) {
	switch name {
	case "", "analyze":
		x, y, err := d.twoColumns()
		if err != nil {
			return stats.Result{}, err
		}
		return stats.Analyze(x, y)
	case "ttest", "t":
		return twoCol(d, stats.IndependentTTest)
	case "welch":
		return twoCol(d, stats.WelchTTest)
	case "paired":
		return twoCol(d, stats.PairedTTest)
	case "mwu", "mannwhitney":
		return twoCol(d, stats.MannWhitneyUTest)
	case "wilcoxon":
		return twoCol(d, stats.WilcoxonSignedRank)
	case "anova":
		return groups(d, stats.OneWayANOVA)
	case "kruskal":
		return groups(d, stats.KruskalWallis)
	case "chi2", "chisquare":
		tbl, err := d.table()
		if err != nil {
			return stats.Result{}, err
		}
		return stats.ChiSquareTest(tbl)
	case "fisher":
		tbl, err := d.table()
		if err != nil {
			return stats.Result{}, err
		}
		return stats.FisherExact(tbl)
	case "pearson":
		return twoCol(d, stats.Pearson)
	case "spearman":
		return twoCol(d, stats.Spearman)
	case "kendall":
		return twoCol(d, stats.Kendall)
	case "lilliefors":
		if len(d.columns) != 1 {
			return stats.Result{}, fmt.Errorf("%w：正态性检验仅支持宽格式单列数据（当前 %d 列，只测单一样本）", errBadInput, len(d.columns))
		}
		return stats.Lilliefors(d.columns[0])
	case "ks":
		return twoCol(d, stats.TwoSampleKS)
	default:
		return stats.Result{}, fmt.Errorf("%w：%q（可用：analyze/ttest/welch/paired/mwu/wilcoxon/anova/kruskal/chi2/fisher/pearson/spearman/kendall/lilliefors/ks）", errUnknownTest, name)
	}
}

// twoCol 把两列/两组路由到二元检验函数。
func twoCol(d *dataset, fn func(x, y []float64) (stats.Result, error)) (stats.Result, error) {
	x, y, err := d.twoColumns()
	if err != nil {
		return stats.Result{}, err
	}
	return fn(x, y)
}

// groups 把长格式/宽格式路由到多组检验函数。
func groups(d *dataset, fn func(groups ...[]float64) (stats.Result, error)) (stats.Result, error) {
	var vals [][]float64
	switch {
	case len(d.groups) > 0:
		_, vals = d.sortedGroups()
	case len(d.columns) > 0:
		vals = d.columns
	default:
		return stats.Result{}, fmt.Errorf("%w：多组检验需要长格式（组名,数值）或宽格式数据", errBadInput)
	}
	return fn(vals...)
}
