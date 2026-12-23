package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	study "github.com/yn-lo/gostats/dataset"
	"github.com/yn-lo/gostats/plot"
	"github.com/yn-lo/gostats/table"
)

const pngFormat = "png"
const combined = "paper"

type request struct {
	study.Plan
	table.Options
	Plot *plot.Spec `json:"plot,omitempty"`
}

func decodeOne(source io.Reader, target any) error {
	d := json.NewDecoder(source)
	d.UseNumber()
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("JSON 后有额外内容")
	}
	return nil
}

func csvRows(data []byte) ([]study.Row, error) {
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff"))).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("CSV 需要表头及数据行")
	}
	names := records[0]
	seen := map[string]bool{}
	for i, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			return nil, fmt.Errorf("第 %d 列表头重复或为空", i+1)
		}
		names[i] = name
		seen[name] = true
	}
	rows := make([]study.Row, len(records)-1)
	for i, record := range records[1:] {
		row := study.Row{}
		for j, cell := range record {
			row[names[j]] = cell
		}
		rows[i] = row
	}
	return rows, nil
}

func studyRows(in io.Reader, path string) ([]study.Row, error) {
	if path != "" {
		b, err := readFile(path)
		if err != nil {
			return nil, err
		}
		return csvRows(b)
	}
	var records []map[string]any
	if err := decodeOne(in, &records); err != nil {
		return nil, err
	}
	rows := make([]study.Row, len(records))
	for i, record := range records {
		row := study.Row{}
		for key, val := range record {
			switch x := val.(type) {
			case nil:
				row[key] = ""
			case string:
				row[key] = x
			case json.Number:
				row[key] = x.String()
			default:
				return nil, fmt.Errorf("第 %d 行字段 %s 须为数字或字符串", i+1, key)
			}
		}
		rows[i] = row
	}
	return rows, nil
}

func (r request) render(a study.Analysis, format, fontPath string) ([]byte, error) {
	switch r.Type {
	case study.CorrelationMatrix, study.Regression, study.Scale, "metrics", "baseline", "descriptive", "comparison", "paired", study.Change:
	default:
		return nil, fmt.Errorf("未知分析类型 %q", r.Type)
	}
	if (r.Type == "paired" || r.Type == study.Change) != (r.TimeBy != "") {
		return nil, fmt.Errorf("paired/change 和 time_by 必须同时配置")
	}
	if r.Type == "comparison" && len(a.Groups) < 2 {
		return nil, fmt.Errorf("comparison 需要至少两组")
	}
	tab, err := table.Build(a, r.Options)
	if err != nil {
		return nil, err
	}
	if fontPath != "" && format != pngFormat && format != combined {
		return nil, fmt.Errorf("--font 只用于 PNG 或合并 Word")
	}
	var figure plot.Plot
	if r.Plot != nil {
		r.Plot.Style = r.Style.DisplayStyle
		figure, err = plot.Build(a, *r.Plot)
		if err != nil {
			return nil, err
		}
	} else if format == combined || format == "svg" || format == pngFormat {
		return nil, fmt.Errorf("配置缺少 plot")
	}
	return r.export(a, tab, figure, format, fontPath)
}

func (r request) export(a study.Analysis, tab table.Table, figure plot.Plot, format, fontPath string) ([]byte, error) {
	switch format {
	case jsonReport:
		return json.Marshal(struct {
			Analysis study.Analysis `json:"analysis"`
			Table    table.Table    `json:"table"`
			Plot     *plot.Spec     `json:"plot,omitempty"`
		}{a, tab, r.Plot})
	case "html":
		doc := tab.HTML()
		if r.Plot != nil {
			doc = bytes.Replace(doc, []byte("</body>"), []byte(`<figure style="margin:2em 0;text-align:center">`+string(figure.SVG())+"</figure></body>"), 1)
		}
		return doc, nil
	case "docx":
		return tab.DOCX()
	case "svg":
		return figure.SVG(), nil
	case pngFormat, combined:
		var data []byte
		var err error
		if fontPath != "" {
			data, err = readFile(fontPath)
		} else if runtime.GOOS == "windows" {
			data, _ = readFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "msyh.ttc"))
		}
		if err != nil {
			return nil, err
		}
		img, err := figure.PNG(data)
		if err != nil || format == pngFormat {
			return img, err
		}
		spec := figure.Specification()
		return tab.DOCXWithPNG(img, spec.WidthMM, spec.HeightMM, spec.Title)
	default:
		return nil, fmt.Errorf("配置模式支持 json、html、docx、paper、svg、png")
	}
}

func makePaper(in io.Reader, path, config, format, fontPath string) ([]byte, error) {
	b, err := readFile(config)
	if err != nil {
		return nil, err
	}
	var r request
	if err = decodeOne(bytes.NewReader(b), &r); err != nil {
		return nil, fmt.Errorf("配置文件：%w", err)
	}
	rows, err := studyRows(in, path)
	if err != nil {
		return nil, err
	}
	a, err := study.Analyze(r.Plan, rows)
	if err != nil {
		return nil, err
	}
	return r.render(a, format, fontPath)
}

func paperCommand(cmd *cobra.Command, path, config, format, out, fontPath string) error {
	data, err := makePaper(cmd.InOrStdin(), path, config, format, fontPath)
	if err != nil {
		return fmt.Errorf("%w：%w", errBadInput, err)
	}
	if format == jsonReport {
		data = append(data, '\n')
	}
	if out == "" {
		_, err = cmd.OutOrStdout().Write(data)
		return err
	}
	// 仅创建用户指定的新文件，不覆盖原始数据或过去的研究结果。
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600) //nolint:gosec // --out 由用户指定
	if err != nil {
		return fmt.Errorf("%w：%v", errBadInput, err)
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
