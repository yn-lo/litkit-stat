---
last_updated: 2026-12-23
status: active
owner: gostats-core
---

# 接口契约 — gostats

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

- 成功结果所有数值有限。`Stats.expected_i_j` 是第 i 行第 j 列期望频数（下标从 1 开始）。`EffectSizes` 区分真实零与缺失；例如 OR=0 保留命名项。CI 缺失为 null，按检验说明识别区间对象。KS 增补 `statistic_location` 和 `statistic_sign`。
- 两组 `Analyze` 仅适用于独立观测，每组 3–5000 个。两条 Checks 分别报告 Shapiro–Wilk；未拒绝时选择 Welch t，一组或两组 p<0.05 时选 Mann–Whitney U。`ttest` 保持 Student。`Lilliefors` 保留旧签名并返回 `ErrUnavailable`，无自动替换。
- 单样本 t 与 Describe 目前仅供 Go 库调用。Describe 为报告样本标准差要求 n≥2，经验分位数按 R type 1。Pearson 和 Spearman 至少 3 对，Pearson/Spearman 在 n<4 时不提供 Fisher z 区间。秩检验全结、配对差值全零、ANOVA 无组内变异或残差自由度不足时明确报错。

## CLI 现行协议

- stdin 单个 JSON，`{"columns":[[1,2,3],[4,5,6]]}` 或 `{"groups":{"A":[1,2],"B":[3,4]}}`。按列传入，组名按字典序决定第一组。禁止同时提供两种形态，禁止空组和 null。两组检验必须恰好两组。配对和相关只接收按行对应的两列。
- `--data file.csv` 选择文件。`--format auto|wide|long|table` 仅用于 CSV。首行全为文本时按表头处理。自动识别两列文本组名或首列表头为 group/组名/组别/分组的长表。无表头数字组名必须指定 long，否则全数字视作宽表。列联表文件按行输入，JSON 仍按列，计数必须是非负整数且每行每列合计均为正。
- `--test` 默认 analyze，另有 ttest、welch、paired、mwu、wilcoxon、anova、kruskal、chi2、fisher、pearson、spearman、kendall、shapiro、ks。`--engine go` 默认，r 尚未接入。`--version` 列出版本。
- `--report json` 默认输出 Result，显式 md/csv 输出单检验报告。退出 0 成功，1 内部错误，2 输入或统计量不可计算，3 引擎或算源不可用。计算失败输出 `{"error":"..."}`，不打印半份报告。

## 拟议图表契约（设计预览，当前 CLI 不接收）

一个分析标识绑定样本范围、组序、单位、检验、算源版本及原始 Result。Table 单元格和 Plot 标注都引用该标识。更换样式不改动 Result。导出另行请求，默认 JSON 不内嵌附件。

```json
{
  "type": "baseline",
  "title": "两组患者一般资料",
  "group_by": "group",
  "variables": [
    {"field":"age","label":"年龄（岁）","type":"continuous","display":"{mean} ± {sd}","decimals":1,"test":"welch"},
    {"field":"sex","type":"categorical","display":"{count} ({percent}%)","denominator":"group_valid"}
  ],
  "columns":["overall","groups","statistic","p_value","effect_size"],
  "style":{"preset":"three_line","p_decimals":3,"p_threshold":0.001,"language":"zh-CN"}
}
```

```json
{
  "type":"boxplot","x":"group","y":"pain_score",
  "options":{"show_points":true,"show_median":true,"show_sample_size":true},
  "annotations":[{"type":"p_value","result_id":"pain_comparison"}],
  "style":{"preset":"journal_bw","width_mm":85,"height_mm":70,"dpi":600},
  "output":["svg","png"]
}
```

Table 应提供标题、层级行列、单元格原值与显示值、合并范围、注释及来源。Plot 应提供图层数据引用、坐标与单位、比较方向、图例、图注和输出规格。缺指标、错类型、无效引用或比较对象不一致时返回定位错误。验收见[计划](../design/roadmap.md)。
