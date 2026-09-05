# 工具链与流程约定 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

> 命名见 [`naming.md`](naming.md)，接口契约见 [`../reference/api.md`](../reference/api.md)。

## 1. 语言与工具链

| 项 | 约定 |
|---|---|
| 语言 | Go ≥ 1.26 |
| 格式化 | gofmt + goimports，CI 强制 |
| 静态检查 | golangci-lint（govet/staticcheck/errcheck/unused 等） |
| 测试 | go test（表驱动） |
| 覆盖率 | `go test -cover` ≥ 60%，CI 强制 |
| 构建 | `go build ./...`；CLI `go build ./cmd/gostats` |
| 发布 | 库打 tag（semver），CLI 经 goreleaser（二期） |

## 2. 编码总则

- **分层单向**：`cmd/` → `stats/`；详见 [`../architecture/boundaries.md`](../architecture/boundaries.md)
- **stats 纯计算**：只 import math 系 + 算源五库；禁止网络/I/O/文件/数据库依赖（arch-check 强制）
- **统计正确性红线**：p 值/自由度一律由上游库计算，**禁止手写近似公式**
- **insyra 门槛**：未过教科书双源核对 + 边界用例验证的 insyra 函数不暴露（大规模随机对拍二期补强）
- **契约稳定**：`Result` 字段只增不改名不删，见 [`../reference/api.md`](../reference/api.md)
- **注释**：中文注释；导出类型/函数必须有 godoc；复杂逻辑解释"为什么"

## 3. CI 门禁

```
gofmt / goimports   (格式)
golangci-lint       (静态分析)
go vet              (编译器级)
go test ./...       (单元测试，离线)
cover ≥ 60%         (覆盖率)
arch-check          (stats 纯计算 + 分层方向)
oracle-check        (R 对拍，装了 R 才跑，无则跳过并告警)
govulncheck         (依赖漏洞)
```

> oracle-check 遵循"优雅降级"：本机无 R 时跳过并提示，不阻塞本地；CI 服务器应装 R 跑全。

## 4. 文档规范

- 知识地图只指路不重复细节；引用必须真实存在（禁断链）
- 规格文档 YAML front matter（`last_updated`/`status`/`owner`）
- 设计文档为功能唯一基线，实现前先定设计

## 5. 提交规范

- 提交信息：`<type>: <subject>`，type ∈ feat/fix/refactor/docs/test/chore
- 不提交：`.env`、R 临时输出、缓存目录
- 不可逆操作：禁止 force push 主分支

## 6. 开发环境

```bash
go version                                # ≥ 1.26
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
# 本地全量门禁
.harness/constraints/gate.ps1    # Windows
bash .harness/constraints/gate.sh # Linux/macOS
```