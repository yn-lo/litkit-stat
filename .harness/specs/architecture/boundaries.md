---
last_updated: 2026-12-23
status: active
owner: gostats-core
---

# 分层边界

- `cmd/gostats → table / plot → dataset → stats → 算源`，单检验入口可直接调用 stats。文件、网络、子进程、标准输入输出只能由入口层处理。CLI 不实现统计公式。测试用 oracle 与发布程序隔离。
- `stats` 是内存纯计算。输入切片归调用方所有，不原地排序。直接依赖仅限算源、数学及必要的标准库数据结构、错误与格式化工具。禁止导入 cmd、渲染包及任何文件或网络接口。依赖行为由端到端测试复核。
- `dataset` 不依赖表格、绘图和文件格式。`table` 和 `plot` 不互相依赖。Table、Plot 只消费可追溯的样本、摘要与 Result。渲染器返回内存结果，文件落盘留给调用方。渲染器不得自行选检验、解析 Note、用已舍入值比较阈值或改变样本。
- litkit 和 AI 依赖[公开契约](../reference/api.md)，不得直接依赖具体算源类型。R 实时对拍仅在测试运行，未来运行时 R 引擎通过显式子进程与 JSON，禁止 cgo 嵌入。
- [架构门禁](../../constraints/arch/main.go)扫描直接导入。它不能证明传递依赖没有副作用，升级依赖时另验 CLI 的 stdout/stderr 和默认离线执行。
