// arch_check 检查 gostats 分层架构：
//
//  1. stats/ 必须纯计算 —— 禁止 import 网络/I/O 标准库与第三方 I/O 包
//  2. 分层方向单向：cmd/gostats → stats/，stats/ 不得依赖 cmd/
//
// 运行方式（在仓库根）：go run .harness/constraints/arch/main.go
// 退出码：0 = 通过（无输出）；1 = 违规（只输出错误）。
//
// 对应 .harness/specs/architecture/boundaries.md。
package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// 禁止出现在 stats/ 及其子包中的 import 前缀（网络 / I/O / 文件 / 数据库 / 入口层）。
// ponytail: 统计纯计算红线以黑名单近似，若未来 stats 需要合法 I/O（不含），逐个按来源加入白名单判定并向边界文档升级。
var forbiddenStatsImports = []string{
	"net", "os", "io", "bufio", "syscall",
	"database", "log", "os/signal",
	"encoding/csv", "github.com/yn-lo/gostats/cmd",
}

func main() {
	_, srcFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "arch_check: 无法定位源文件路径")
		os.Exit(1)
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(srcFile), "..", "..", ".."))
	if err != nil {
		fmt.Fprintf(os.Stderr, "arch_check: 无法定位项目根: %v\n", err)
		os.Exit(1)
	}

	var violations []string
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".harness" || d.Name() == ".git" || d.Name() == "vendor") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		// 只检查 src 下的源码（stats/ 与 cmd/）；oracle/ 的 .go 若存在也检查其是否被 stats 引用
		if strings.HasPrefix(rel, "stats/") {
			checkFile(path, rel, "stats", &violations)
		} else if strings.HasPrefix(rel, "cmd/") {
			checkFile(path, rel, "cmd", &violations)
		}
		return nil
	})
	if walkErr != nil {
		fmt.Fprintf(os.Stderr, "arch_check: 遍历失败: %v\n", walkErr)
		os.Exit(1)
	}

	if len(violations) > 0 {
		sort.Strings(violations)
		for _, v := range violations {
			fmt.Println(v)
		}
		os.Exit(1)
	}
}

func checkFile(absPath, rel, layer string, violations *[]string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, absPath, nil, parser.ImportsOnly)
	if err != nil {
		*violations = append(*violations, fmt.Sprintf("%s: 解析失败: %v", rel, err))
		return
	}
	for _, imp := range f.Imports {
		importPath := strings.Trim(imp.Path.Value, `"`)
		if layer == "stats" {
			for _, forbid := range forbiddenStatsImports {
				if importPath == forbid || strings.HasPrefix(importPath, forbid+"/") {
					pos := fset.Position(imp.Pos())
					*violations = append(*violations, fmt.Sprintf("%s: stats 层禁止 import %q（统计纯计算红线）。I/O 只允许在 cmd/gostats。参见 .harness/specs/architecture/boundaries.md",
						pos, importPath))
					break
				}
			}
		}
	}
}
