package main

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/yn-lo/gostats/stats"
)

// version 是 gostats 自身版本（semver；发布时随 tag 更新）。
const version = "0.6.0-dev"

// writeJSON 输出 Result 的结构化 JSON（协议唯一产物）。
func writeJSON(w io.Writer, r stats.Result) error {
	return json.NewEncoder(w).Encode(r)
}

// versionText 输出 gostats 自身版本 + 上游算源版本（api.md 必带 --version）。
// 依赖版本取自已构建二进制的 module 信息，便于对接方记录/复现环境。
func versionText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "gostats %s\n", version)
	b.WriteString("upstream:\n")

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return b.String()
	}
	for _, setting := range bi.Settings {
		if setting.Key == "vcs.revision" || setting.Key == "vcs.modified" {
			fmt.Fprintf(&b, "  %-22s %s\n", setting.Key, setting.Value)
		}
	}
	want := map[string]string{
		"github.com/go-statistics/stats":     "go-statistics/stats",
		"gonum.org/v1/gonum":                 "gonum",
		"github.com/HazelnutParadise/insyra": "insyra",
		"github.com/glycerine/fisherexact":   "fisherexact",
	}
	deps := make([]string, 0, len(want))
	for _, dep := range bi.Deps {
		if label, ok := want[dep.Path]; ok {
			deps = append(deps, fmt.Sprintf("  %-22s %s", label, dep.Version))
		}
	}
	sort.Strings(deps)
	b.WriteString(strings.Join(deps, "\n"))
	b.WriteString("\n")
	return b.String()
}
