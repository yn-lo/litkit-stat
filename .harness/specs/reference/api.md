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

## 论文模式

`gostats --config plan.json --data study.csv --report html --out study.html`。独立调用 `gostats --template baseline` 或 `gostats --template paired` 输出可修改的 JSON 模板，供人或 AI 编辑。完整配置及合成数据见 [baseline.json](../../../examples/baseline.json)、[baseline.csv](../../../examples/baseline.csv)、[paired.json](../../../examples/paired.json)、[paired.csv](../../../examples/paired.csv)。`--config` 与 `--test`、`--format` 互斥，未知配置项报错。

```json
{
  "type":"baseline", "title":"表 1 基线特征", "subject_id":"id",
  "group_by":"arm", "group_order":["干预组","对照组"], "missing":"exclude",
  "variables":[
    {"field":"age","type":"continuous","label":"年龄","unit":"岁","display":"{mean} ± {sd}","decimals":1,"test":"welch"},
    {"field":"sex","type":"categorical","label":"性别","display":"{count} ({percent}%)","denominator":"group_valid"}
  ],
  "columns":["overall","groups","statistic","p_value","effect:cohen_d","ci"],
  "style":{"preset":"three_line","language":"zh-CN","p_decimals":3,"p_threshold":0.001},
  "plot":{"type":"boxplot","y":"age","result_id":"age","show_points":true,"preset":"journal_bw"}
}
```

### 样本与指标

- `--data` 读取 UTF-8 CSV，首行是唯一非空列名。省略时 stdin 传 JSON 对象数组，例如 `[{"x":1},{"x":2}]`。数值或字符串均可，null 和去掉首尾空格后的空串记作缺失。缺字段直接报错。默认 `missing: "reject"`，选 `exclude` 按变量排除，配对时按变量排除不完整的整对。ID、组别和时间点不可缺失。
- `type` 可选 `metrics`、`descriptive`、`baseline`、`comparison`（至少两组）或 `paired`。另有 change、correlation、regression、scale，见后文。前四种共用独立样本模型，未声明 `subject_id` 时按行计数。声明 ID 时须唯一。`group_by` 可选，组序默认按首次出现，`group_order` 必须无重复且覆盖全部组。
- `paired` 要求 `subject_id`、`time_by` 和两个不同的 `time_order` 值。同一 ID 跨组或重复访视报错。按 ID 对齐，按组分别给出前、后及 Δ（后减前）。仅检验组内变化，不能据此判定两组干预效果有差异。
- `variables` 按声明顺序输出。每项须有唯一 `field` 和 `type`，可加 `label`、`display`、`decimals`、`test`。通用占位符是 `{n}`（含缺失的总人数）、`{valid}`、`{missing}`。显示精度 0–10 位，变量优先于 `style.decimals`，默认 2，计数始终为整数。原值不舍入。
- `continuous` 可设 `unit`，默认 `{mean} ± {sd}`。也支持 `{median} ({q1}, {q3})`、`{iqr}`、`{min}`、`{max}`。分位数为经验分位数（R type 1），样本标准差至少需要两个有效观测。单个有效观测可选均值等可计算指标。
- `categorical` 默认 `{count} ({percent}%)`。显示百分比时必须同时显示频数。`{denominator}` 默认为组内有效数，`denominator: "group_total"` 时包含缺失，检验只用实际频数。`levels` 如提供须恰好覆盖已观察分类，否则默认按名称排序。暂不支持配对分类。
- 不指定 `test` 时只描述。连续独立组支持 `auto` / `analyze`、`ttest`、`welch`、`mwu`、`ks`、`anova`、`kruskal`，配对支持 `paired`、`wilcoxon`。分类支持 `chi2` 和 2×2 的 `fisher`。各方法沿用单检验边界。显式方法由研究者根据设计选择。

### 表格与统计图

- `columns` 至少含 `groups`。省略时默认显示各组，有检验时另加 `statistic`、`p_value`。可选 `overall`（独立分组）、`test`、`df`、`effect_size`（首个命名效应量）、`ci`。使用 `stat:mean1`、`effect:cohen_d` 等精确引用 `Stats` 的键或 `EffectSizes[].Type`。所有变量均无此命名指标时报错，个别行无结果用“—”，分类检验只出现在父行。
- `style.preset` 可选 `three_line` 或小字号紧凑版 `journal_compact`。表头重复，分类标题跟随第一条明细。三线表支持 `style.language` 为 `zh-CN`（默认）或 `en`，保留用户文字和算源检验名。表图共享 `p_decimals`（1–10，默认 3）和 `p_threshold`（默认 10 的负精度次方，可增大但须小于 1），先比较后舍入。
- `plot` 可选，每份配置一张图。`y` 引用变量字段，`title` 指定图题。分组配对数据用 `arm` 定位某一组。`result_id` 可选，须匹配该变量的检验 ID（一般为字段名，分组配对用 `字段:组名`）。散点、直方、分类柱图不接受比较标注。
- `boxplot` 须线到最小值和最大值，`show_points` 叠加原始点。`paired` 连接同一受试者，相同分值的点横向错开。`line` 与 `errorbar` 显示均值 ± 样本 SD，独立组折线须给出 `group_order`。`scatter` 的 `x` 为另一连续变量，按同一行取完整观测，最多四组。`bar` 通过 `level` 选择一个分类的百分比。`histogram` 默认总体，可指定 `arm`，`bins` 为 1–100，默认 10。
- `preset` 为 `color`（默认）或 `journal_bw`。`width_mm`、`height_mm` 默认 150 × 96 mm，宽 70–400、高 60–400。`dpi` 默认 300，可设 72–1200，PNG 上限 3200 万像素。PNG 可用 `--font` 读取 TTF、TTC 或 OTF，Windows 尝试微软雅黑，否则回退 Go Regular，缺字报错。

### 结果与复用

`--report json` 默认输出 `analysis`（plan、groups、measures）、`table` 和可选的 `plot` 配置。常规表的 `table.rows[].source` 指向 `analysis.measures[].id`。每项含序列 `series[].raw`、可选总体、分类层级与原始 `result`。JSON 不包含逐行观测和受试者 ID 值。点图、配对图和小样本仍可能反映个人观测，分享前请确认脱敏。

`html` 提供表格及可选内嵌 SVG，`docx` 只含可编辑表格，`paper` 需要 plot 并在同一 DOCX 内嵌 PNG（可用 --font），超出版心会报错，`svg`、`png` 只输出图。`--out` 仅创建新文件，未指定时写 stdout，二进制输出推荐直接写文件。Go 调用方通过 `dataset.Analyze` 获得内存结果后，分别调用 `table.Build` 和 `plot.Build`。绘图所需的原始观测只在内存保留，不能通过 JSON 还原。用 `--version` 另存算源版本。

### 变化量及多重比较

`type: "change"` 使用 [change.json](../../../examples/change.json) 和 [paired.csv](../../../examples/paired.csv)。指定两个时间点和两组的顺序。仅纳入每个指标的完整配对，Δ 为后减前，`estimate` 列是第一组 Δ 均值减第二组 Δ 均值。显式指定 `welch` 或 `ttest`。该分析比较未调整的变化量，不能代替协变量调整或复杂纵向模型。

可在顶层指定 `adjust` 为 `holm`、`bonferroni` 或 `BH`。同一配置的所有有效检验构成一个预先定义的检验族，至少两个。保留原始 Result.P，另存 `adjusted_p`，表格追加校正列，图上使用注明方法的校正值。区间仍为单项 95% CI。BH 需考虑检验间的依赖条件。
### 完整病例矩阵与森林图

[相关矩阵](../../../examples/correlation.json)、[回归](../../../examples/regression.json)和[量表](../../../examples/scale.json)使用 [items.csv](../../../examples/items.csv)。三者均只接受连续变量，不分组、不指定时间点，按全列完整病例分析。`missing: "exclude"` 排除任一所选变量缺失的整行。固定列，`style.decimals` 控制系数精度（默认 3），不接收单项检验、单项格式或自选列。

- `correlation` 输出 Pearson 下三角矩阵，括号中是双侧 P。指定 adjust 后对全部唯一变量对统一校正，原始检验在 `analysis.correlations`。
- `regression` 的首项为因变量，其余为预测变量。含截距普通最小二乘，B 为未标准化系数。输出 SE、t、双侧 P、单项 95% CI、R² 与调整 R²。需自行核对线性、独立性、残差与方差假设。`analysis.regression.Terms` 首项为截距，不包含逐行残差。
- `scale` 至少三道已统一计分方向的题目。报告 Cronbach α、Feldt 95% CI、标准化 α、校正题总相关、删题后 α 和 Bartlett 球形检验。量表统计见 `analysis.scale`。不得据此宣称量表效度已确立。
- [forest.json](../../../examples/forest.json) 搭配 paired.csv 使用，`plot.type: "forest"` 不指定 x、y，展示 change 内所有同单位指标的均值差与未校正的 95% CI。变量短标签最多 8 字，图中竖线为零效应参考线。
### 交接及归档

`--template NAME --out plan.json` 生成 UTF-8 配置，模板名为 examples 内七个 JSON 文件的主文件名。`--report md` 输出按 Markdown 转义的表格，供 litkit 手稿使用。`--report bundle --out report.zip` 同次计算打包 config.json、results.json、version.txt、paper.docx、preview.html、table.md。有 plot 时还包含 figure.svg、figure.png，Word 内嵌图片。没有 plot 时 Word 只含表格。

归档不包含输入 CSV 或字体文件。保留对应的输入、命令与字体，使用相同版本重跑。临床数据需另行脱敏，图形中可能有逐个观测的精确坐标。`--font` 显式指定可用于 png、paper 和含图的 bundle。默认尝试 Windows 微软雅黑、Linux 系统路径下的 Noto Sans CJK 或 macOS PingFang。TTC 使用第一款字体，缺字请显式提供适用字体。

提示 AI 时可提供已导出的模板和列字典，要求只返回一份 JSON，保留研究方案规定的组序、时间顺序、单位和缺失策略。未确定的分析方法交由研究者决定。CLI 离线校验配置并输出预览，不调用外部模型。