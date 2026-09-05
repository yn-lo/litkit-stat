# 接口契约 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

> 对接方（litkit / 其他 Go 工具 / AI agent / 人类）统一依赖本契约。**`Result` 字段只增不改名、不删**。

## Result 数据契约（库层，也是最底层稳定边界）

核心结构由 `stats` 包导出，所有消费者复用。

| 字段 | 类型 | 说明 |
|---|---|---|
| `Test` | string | 最终选定的检验名（如 `"Welch t-test"`） |
| `Statistic` | float64 | 检验统计量 |
| `DoF` | float64 | 自由度 |
| `P` | float64 | p 值 |
| `EffectSize` | float64 | 主效应量（可得项，如 Cohen's d / Cramer's V / OR；不适用时为 0） |
| `CI` | *\[2\]float64 | 95% 置信区间 `[lower, upper]`（可得项；`null` = 不适用） |
| `EffectSizes` | []EffectSizeEntry | 命名效应量列表（算源透传：`cohen_d`/`rank_biserial`/`eta_squared`/`epsilon_squared`/`cramers_v`/`odds_ratio`…） |
| `Stats` | map[string]float64 | 检验特有统计量（算源透传：`u1`/`u2`/`z`/`mean1`/`mean2`/`ss_*`/`df_*`/`ms_*`/`n_total`/`rank_sum_i`…） |
| `Checks` | []AssumptionCheck | 每项假设校验的 PASS/FAIL + 白话补救 |
| `Note` | string | 给 AI/人类的一段白话流程说明 |

`EffectSizeEntry`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `Type` | string | snake_case 符号名（如 `"cohen_d"`） |
| `Value` | float64 | 效应量数值 |

`AssumptionCheck`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `Name` | string | 校验名（如 `"正态性 normal distribution"`） |
| `Pass` | bool | 是否通过 |
| `PValue` | float64 | 校验 p 值 |
| `Tell` | string | 人类可读的补救建议 |

**规则**
- 字段只增不改名、不删、语义不漂移；新增必须向后兼容
- 字段最小化：够下游判断即可，报告/图表不进默认结果
- 算源透传（AGENTS.md）：上游返回的统计量/效应量/CI 尽量保留到 `CI`/`EffectSizes`/`Stats`，不造冗余、不丢弃

## CLI 协议（cmd/gostats）

- 统一 `JSON stdin/stdout`
- 退出码语义化：`0` = 成功；非 `0` = 错误类型（输入校验/缺引擎/内部错误），供编程工具分支
- 必带 `--version`：输出 gostats 自身版本 + 上游算源版本
- 输入校验返回明确错误类型（样本量不足、分组不一致），不静默 NaN
- `--engine`：`go`（默认，进程内）/ `r`（二期，子进程）；无 R 时明确报错并回退纯 Go
- 缺 R 专属检验如实报"需 R 引擎"，不伪造结果

## 引擎路由

```
gostats --engine go   （默认，纯 Go，覆盖两组/多组/分类/相关/正态性）
gostats --engine r    （二期，子进程调 R，解锁 SEM/生存分析/Shapiro-Wilk）
```