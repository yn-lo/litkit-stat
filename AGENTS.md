# AGENTS.md — gostats (litkit-stat)

> 护理/临床科研统计分析库：会做前置假设校验、能讲清违规、供 AI 转述给人类。

## 项目概述

Go 1.26 统计检验库，覆盖护理与临床医学科研全场景。核心契约是给 AI 的**结构化结果**（`Result` JSON 必出）；报告/图表为未来可选导出。双产物：`stats/` 纯计算库（进程内 import）+ `cmd/gostats/` CLI（JSON stdin/stdout，供非 Go 工具与 AI agent）。litkit 是首个消费者，`replace` 直连。

技术栈：cobra / 算源库（gonum · insyra · fisherexact；go-moremath 与 montanaflynn 的职能已并入 insyra，不再直接引用）/ R oracle 对拍（二期）。

## 知识导航

| 你需要… | 去这里 |
|---|---|
| 功能设计/范围/算源格局/对外契约 | [`.harness/specs/design/feature-stats.md`](.harness/specs/design/feature-stats.md) |
| 架构（分层意图 / 数据流 / 依赖方向） | [`.harness/specs/architecture/`](.harness/specs/architecture/) |
| Result 契约 + CLI 协议（对接方必读） | [`.harness/specs/reference/api.md`](.harness/specs/reference/api.md) |
| 命名 / 错误 / 测试 / 工具链约定 | [`.harness/specs/conventions/`](.harness/specs/conventions/) |
| R oracle 对拍规范 | [`.harness/constraints/oracle/README.md`](.harness/constraints/oracle/README.md) |

## 构建与验证

module `github.com/<owner>/gostats`（库在 `stats/`，CLI 在 `cmd/gostats/`）。全量门禁：

```bash
.harness/constraints/gate.ps1      # Windows
bash .harness/constraints/gate.sh  # Linux/macOS
```

## 硬性规则

- **统计正确性红线**：p 值/自由度一律由上游算源库计算，**禁止手写统计近似公式**。
- **关键功能 TDD 先行**：检验封装与 `Analyze` 决策链先写测试（教科书已知数据），再写实现。
- **insyra 本期启用**：t 系 / Mann-Whitney U / Wilcoxon 符号秩 / 单因素 ANOVA / Kruskal-Wallis / 三种相关，验证 = 教科书已知数据双源核对（教材 + SPSS/R 发表输出）+ 边界用例（含结 / 不均衡 n / 全结退化），未过验证的函数不暴露；双因素 / 重复测量 / Friedman 与大规模 oracle 对拍留二期。
- **`Result` 字段只增不改名、不删**：litkit / CLI / AI 的唯一稳定契约。
- **算源输出不淹没**：上游库返回的统计量（SS/MS/秩和/均值…）、效应量（Cohen's d/η²/ε²/Cramer's V/OR…）、95%CI 一律透传保留；“字段最小化”指不造冗余，不是丢弃下游未来可能消费的值。
- **stats 纯计算**：禁止网络 / I/O / 文件系统依赖（只准 math 系 + 算源库）；I/O 只在 `cmd/gostats`。
- **禁止 cgo 嵌 R**：R 引擎（二期）只走子进程 + JSON 协议。
- **AI-first 零冗余**：CLI 返回文本与结果一律精炼，避免挤占 AI 上下文——只出结构化 JSON，无寒暄/过程/总结；报告/图表按旗标显式触发（本期未实现）。
- **假设校验失败自动降级**：正态不成立 → 自动落非参数，降级原因写入结果。
- **算源归属**：引用多库必须标注函数归属（如 Wilcoxon ← insyra）；算源 API 以 pkg.go.dev 实测为准，不信二手宣传。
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
