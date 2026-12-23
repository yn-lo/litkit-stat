# AGENTS.md — gostats (litkit-stat)

> 面向护理与临床科研的统计分析和论文图表引擎。统计分析、指标自定义、论文统计表、论文统计图均为核心功能。

## 导航与优先级

- 先读[产品设计](.harness/specs/design/feature-stats.md)和[开发计划与验收](.harness/specs/design/roadmap.md)。先守住统计与数据正确性，再交付指标、可编辑三线表和论文图。区分已实现与拟议接口。
- [分层和依赖](.harness/specs/architecture/overview.md) · [边界](.harness/specs/architecture/boundaries.md) · [算源矩阵](.harness/specs/reference/stat-packages.md)
- [Result、CLI 与图表配置](.harness/specs/reference/api.md) · [流程](.harness/specs/conventions/process.md) · [命名](.harness/specs/conventions/naming.md) · [对拍](.harness/constraints/oracle/README.md)

## 技术与验证

模块 `github.com/yn-lo/gostats`。Go 1.27，`stats/` 供 litkit 进程内调用，`cmd/gostats/` 使用 Cobra。Windows 运行 `.harness/constraints/gate.ps1`，Linux/macOS 运行 `bash .harness/constraints/gate.sh`。

论文模式走 `dataset.Analyze → table.Build / plot.Build`。验证时用 [基线表](examples/baseline.json)和[配对表](examples/paired.json)及各自同名 CSV。修改指标或渲染后必须同时检查 JSON 原值、表格显示和图中标注，尤其是缺失分母、差值方向、p 值阈值与单位。

扩展验证使用 `examples/change.json` 和 `forest.json` 配合 `paired.csv`，`correlation.json`、`scale.json` 和 `regression.json` 配合 `items.csv`。同步检查组序、校正族、完整病例、区间对象与归档重跑。只嵌入明确列出的合成配置。真实研究文件及输出留在仓库外。

## 硬性规则

- p 值、自由度一律由上游算源提供。禁止手写统计近似公式。以 pkg.go.dev 和固定版本源码实测为准，标明归属和方法选项。未通过独立验证的能力不得暴露。
- 关键功能 TDD。先写已知数据和边界失败用例，再写封装、决策、指标与图表。新算源须有独立参考结果与边界验证，insyra 核对教材及 R/SPSS 输出，覆盖含结、不均衡和退化情形。禁止用被测实现生成标准答案。
- 两独立组 Analyze 检查正态性，未拒绝时默认 Welch；拒绝时自动降级 Mann–Whitney U，在 Checks 和 Note 写明依据。无法校验要返回错误。不要把未拒绝解释为已证明。
- 拒绝无声明的缺失值、非法计数、歧义输入及静默截断。成功结果必须可编码为有限 JSON，不得用 0 填充不可计算的指标。报告和 JSON 使用相同判定。
- Result 字段只增不改名、不删，保留统计量、组统计、效应量及有效 CI。Table、Plot 使用独立契约。指标可选可组合，图表引用同批结果，全精度计算、末端舍入。禁止解析 Note 取数或由 AI 生成统计值。
- stats 纯计算，禁止网络、I/O、文件系统或进程依赖。数据读写只在 cmd/gostats；R 引擎只走子进程和 JSON，禁止 cgo 嵌 R。
- CLI 默认单一结构化 JSON，无过程文本。单检验 md/csv 和配置模式 md/html/docx/paper/svg/png/bundle 均显式请求，失败输出错误 JSON 和语义退出码。
- 禁止 force push 主分支；代码中严禁 emoji。

# Ponytail, lazy senior dev mode

Lazy = efficient, not careless. Best code is the code never written.

## Before writing code, stop at the first rung that holds

1. Need to build at all? (YAGNI)
2. Already in this codebase? Reuse it, don't re-write.
3. Stdlib does it? Use it.
4. Native platform feature covers it? Use it.
5. Installed dependency solves it? Use it.
6. Can be one line? Make it one line.
7. Only then: write the minimum that works.

**Climb only after reading the task and tracing the real flow end-to-end.** Small diff you don't understand isn't lazy, it's a second bug.

**Bug fix = root cause, not symptom.** Grep every caller; fix the shared function once. Patching only the named path leaves siblings broken.

## Rules

- No abstractions not explicitly requested
- No new dependency if avoidable
- No unasked boilerplate
- Deletion > addition. Boring > clever. Fewest files possible
- Shortest working diff wins — but only after understanding the problem
- Question complex requests: "Need X, or does Y cover it?"
- Two equal stdlib approaches → pick edge-case-correct (lazy = less code, not flimsier)
- Deliberate corner-cuts (global lock / O(n²) / naive heuristic) marked with `ponytail:` comment naming ceiling + upgrade path

## Not lazy about

Understanding the problem · trust-boundary input validation · data-loss-preventing error handling · security · accessibility · **statistical correctness (never hand-write p-value formulas)** · anything explicitly requested.

Non-trivial logic leaves ONE runnable check behind — smallest thing that fails if logic breaks (assert demo / one tiny test; no frameworks). Trivial one-liners need no test.
