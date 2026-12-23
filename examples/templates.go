// Package examples 提供可离线复制和修改的合成数据分析模板。
package examples

import "embed"

// Templates 仅含已提交的方案文件。
//
//go:embed baseline.json paired.json change.json forest.json scale.json regression.json correlation.json
var Templates embed.FS
