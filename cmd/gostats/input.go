package main

import (
	"encoding/csv"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/yn-lo/gostats/stats"
)

// dataset 是 CLI 的中间数据形态：宽格式（columns，每列一组）或长格式
// （groups，组名→样本）。两种形态互斥；两两都空视为输入错误。
type dataset struct {
	columns [][]float64          // 宽格式：每列一组数据（表头为列名）
	groups  map[string][]float64 // 长格式：组名→样本
}

// readFile 读取数据文件（CSV）。--data 由用户显式指定，属 CLI 入口预期 I/O。
//
//nolint:gosec // G304：读取用户通过旗标指定的文件正是 CLI 的唯一 I/O 职责。
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// loadData 读取输入：--data 给 CSV 文件，缺省从 stdin 读 JSON。
func loadData(cmd *cobra.Command, path, format string) (*dataset, error) {
	if path != "" {
		b, err := readFile(path)
		if err != nil {
			return nil, fmt.Errorf("%w：%v", errBadInput, err)
		}
		return parseCSV(string(b), format)
	}
	if format != "auto" {
		return nil, fmt.Errorf("%w：--format 只适用于 CSV 文件", errBadInput)
	}
	raw, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return nil, fmt.Errorf("%w：读取 stdin 失败：%v", errBadInput, err)
	}
	return parseJSON(raw)
}

// 首行全为文本才可能是表头。A,100 是数据行；数字组名可用 --format long 明确指定。
func parseCSV(text, format string) (*dataset, error) {
	if !utf8.ValidString(text) {
		return nil, fmt.Errorf("%w：CSV 需要 UTF-8 编码", errBadInput)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff"))).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w：CSV 解析失败：%v", errBadInput, err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w：空 CSV", errBadInput)
	}
	first := rows[0]
	header, err := csvHeader(first)
	if err != nil {
		return nil, err
	}
	offset := 1
	if header {
		rows = rows[1:]
		offset++
		if len(rows) == 0 {
			return nil, fmt.Errorf("%w：无数据行", errBadInput)
		}
	}
	if format == "auto" {
		label := strings.ToLower(strings.TrimSpace(first[0]))
		grouped := header && (label == "group" || label == "组名" || label == "组别" || label == "分组")
		if len(first) == 2 && (grouped || !allNumeric(rows[0])) {
			format = "long"
		} else {
			format = "wide"
		}
	}
	if format == "long" {
		return parseLong(rows, offset)
	}
	if format != "wide" && format != "table" {
		return nil, fmt.Errorf("%w：未知 CSV 格式 %q", errBadInput, format)
	}
	return parseWide(rows, offset)
}

func parseWide(rows [][]string, offset int) (*dataset, error) {
	cols := make([][]float64, len(rows[0]))
	for j := range cols {
		cols[j] = make([]float64, len(rows))
	}
	for i, row := range rows {
		for j, cell := range row {
			v, err := csvNumber(cell, i+offset, j+1)
			if err != nil {
				return nil, err
			}
			cols[j][i] = v
		}
	}
	return &dataset{columns: cols}, nil
}

func csvHeader(first []string) (bool, error) {
	header := true
	for _, cell := range first {
		cell = strings.TrimSpace(cell)
		if cell == "" || strings.EqualFold(cell, "NA") || strings.EqualFold(cell, "null") {
			return false, fmt.Errorf("%w：CSV 首行含缺失值", errBadInput)
		}
		if _, err := strconv.ParseFloat(cell, 64); err == nil || errors.Is(err, strconv.ErrRange) {
			header = false
		}
	}
	return header, nil
}

func csvNumber(cell string, row, col int) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(cell), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%w：CSV 第 %d 行第 %d 列应为有限数", errBadInput, row, col)
	}
	return v, nil
}

func parseLong(rows [][]string, offset int) (*dataset, error) {
	if len(rows[0]) != 2 {
		return nil, fmt.Errorf("%w：长格式需要组名、数值两列", errBadInput)
	}
	groups := make(map[string][]float64)
	for i, row := range rows {
		g := strings.TrimSpace(row[0])
		if g == "" {
			return nil, fmt.Errorf("%w：第 %d 行组名为空", errBadInput, i+offset)
		}
		v, err := csvNumber(row[1], i+offset, 2)
		if err != nil {
			return nil, err
		}
		groups[g] = append(groups[g], v)
	}
	return &dataset{groups: groups}, nil
}

// 指针保留 JSON null 的位置，避免 encoding/json 将缺失值解成 0。
func observations(values []*float64, label string) ([]float64, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("%w：%s 为空", errBadInput, label)
	}
	out := make([]float64, len(values))
	for i, v := range values {
		if v == nil {
			return nil, fmt.Errorf("%w：%s 第 %d 个观测为 null", errBadInput, label, i+1)
		}
		out[i] = *v
	}
	return out, nil
}

func parseJSON(raw []byte) (*dataset, error) {
	if !jsontext.Value(raw).IsValid() {
		return nil, fmt.Errorf("%w：JSON 非法或包含重复键", errBadInput)
	}
	var in struct{ Columns, Groups json.RawMessage }
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, fmt.Errorf("%w：JSON 解析失败：%v", errBadInput, err)
	}
	if (in.Columns != nil) == (in.Groups != nil) {
		return nil, fmt.Errorf("%w：JSON 须提供且仅提供一种非空的 columns 或 groups", errBadInput)
	}
	var columns [][]*float64
	var groups map[string][]*float64
	if in.Columns != nil {
		if err := json.Unmarshal(in.Columns, &columns); err != nil || len(columns) == 0 {
			return nil, fmt.Errorf("%w：columns 应为非空数值列数组", errBadInput)
		}
	} else if err := json.Unmarshal(in.Groups, &groups); err != nil || len(groups) == 0 {
		return nil, fmt.Errorf("%w：groups 应为非空的组名到数值列映射", errBadInput)
	}
	d := &dataset{groups: make(map[string][]float64)}
	for i, col := range columns {
		values, err := observations(col, fmt.Sprintf("第 %d 列", i+1))
		if err != nil {
			return nil, err
		}
		d.columns = append(d.columns, values)
	}
	for name, col := range groups {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%w：组名为空", errBadInput)
		}
		values, err := observations(col, name)
		if err != nil {
			return nil, err
		}
		d.groups[name] = values
	}
	return d, nil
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

// twoColumns 取两组数据：宽格式两列或按组名排序的长格式两组。
func (d *dataset) twoColumns() (x, y []float64, err error) {
	if len(d.columns) == 2 {
		return d.columns[0], d.columns[1], nil
	}
	if len(d.groups) == 2 {
		_, vals := d.sortedGroups()
		return vals[0], vals[1], nil
	}
	return nil, nil, fmt.Errorf("%w：两组比较需要恰好两列/两组数据", errBadInput)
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
			if v < 0 || v > 1<<53-1 || v != float64(int(v)) {
				return nil, fmt.Errorf("%w：列联表计数须为可精确表示的非负整数，收到 %v", errBadInput, v)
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
		return twoCol(d, stats.Analyze)
	case "ttest", "t":
		return twoCol(d, stats.IndependentTTest)
	case "welch":
		return twoCol(d, stats.WelchTTest)
	case "paired":
		return pairedColumns(d, stats.PairedTTest)
	case "mwu", "mannwhitney":
		return twoCol(d, stats.MannWhitneyUTest)
	case "wilcoxon":
		return pairedColumns(d, stats.WilcoxonSignedRank)
	case "anova":
		return groups(d, stats.OneWayANOVA)
	case "kruskal":
		return groups(d, stats.KruskalWallis)
	case "chi2", "chisquare", "fisher":
		tbl, err := d.table()
		if err != nil {
			return stats.Result{}, err
		}
		if name == "fisher" {
			return stats.FisherExact(tbl)
		}
		return stats.ChiSquareTest(tbl)
	case "pearson":
		return pairedColumns(d, stats.Pearson)
	case "spearman":
		return pairedColumns(d, stats.Spearman)
	case "kendall":
		return pairedColumns(d, stats.Kendall)
	case "shapiro", "lilliefors":
		if len(d.columns) != 1 {
			return stats.Result{}, fmt.Errorf("%w：正态性检验仅支持宽格式单列数据（当前 %d 列，只测单一样本）", errBadInput, len(d.columns))
		}
		if name == "shapiro" {
			return stats.ShapiroWilk(d.columns[0])
		}
		return stats.Lilliefors(d.columns[0])
	case "ks":
		return twoCol(d, stats.TwoSampleKS)
	default:
		return stats.Result{}, fmt.Errorf("%w：%q（可用：analyze/ttest/welch/paired/mwu/wilcoxon/anova/kruskal/chi2/fisher/pearson/spearman/kendall/shapiro/ks）", errUnknownTest, name)
	}
}

func pairedColumns(d *dataset, fn func(x, y []float64) (stats.Result, error)) (stats.Result, error) {
	if len(d.columns) != 2 {
		return stats.Result{}, fmt.Errorf("%w：配对或相关检验需要两列按行对齐的数据", errBadInput)
	}
	return fn(d.columns[0], d.columns[1])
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
