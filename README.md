# gostats

简体中文 | [English](README.en.md) · [Go API](https://pkg.go.dev/github.com/yn-lo/gostats/stats) · [MIT](LICENSE)

面向护理与临床科研的 Go 统计分析和论文图表引擎。核心能力包括统计分析、指标自定义、论文统计表与统计图。可通过 Go 库和 CLI 从一份配置生成可编辑 Word 三线表、HTML 预览和 SVG/PNG 图片。阶段范围和验收见[开发计划](.harness/specs/design/roadmap.md)。

## 快速开始

使用 Go 1.27.5 或更高版本。从仓库根目录构建，示例数据为合成数据。

```powershell
go build -o gostats.exe ./cmd/gostats
./gostats.exe --data testdata/two_groups.csv
'{"columns":[[6.2,6.6,7.1],[8.1,8.8,9]]}' | ./gostats.exe --test welch --report md
./gostats.exe --help
./gostats.exe --version
```

作为库可用 `go get github.com/yn-lo/gostats/stats`，在 Go 代码中调用 `stats.Analyze(x, y)` 并检查返回的 error。单样本 t 和 Describe 也可通过库调用。

## 从 CSV 生成论文表图

从[基线表配置](examples/baseline.json)或[干预前后配置](examples/paired.json)开始。每列的变量名对应 CSV 表头。修改 `variables[].display`、`decimals` 和 `columns` 即可自选指标、精度和列顺序。

```powershell
./gostats.exe --config examples/baseline.json --data examples/baseline.csv --report html --out baseline.html
./gostats.exe --config examples/baseline.json --data examples/baseline.csv --report docx --out baseline.docx
./gostats.exe --config examples/paired.json --data examples/paired.csv --report svg --out paired.svg
./gostats.exe --config examples/paired.json --data examples/paired.csv --report png --out paired.png
```

用 `./gostats.exe --template baseline` 获取离线 JSON 模板。`--report paper --out combined.docx` 可直接合并表图，需配置 plot。`style.preset` 可选紧凑期刊样式 `journal_compact`。HTML 可同时预览图表。DOCX 内为可编辑的表格，图可另行插入。`--out` 只创建新文件。中文 PNG 在 Windows 上优先使用微软雅黑，其他环境请通过 `--font` 指定含中文字形的字体。省略 `--report` 可检查原值、检验结果与表格显示值。[配置字段与指标](.harness/specs/reference/api.md#论文模式)

## 一次生成论文材料

```powershell
./gostats.exe --template change --out plan.json
./gostats.exe --config plan.json --data examples/paired.csv --report bundle --out report.zip
./gostats.exe --config plan.json --data examples/paired.csv --report md --out table.md
```

解压后先查 `results.json` 的组序、样本量、方法与未舍入结果，再打开 `paper.docx` 编辑表格。`preview.html` 可在浏览器查看。压缩包还包含配置、版本、Markdown 表格和已选图形。请另行保管原始数据和字体。图中可见个体分值，分享前检查隐私。

| 模板 | 合成数据 | 用途 |
|---|---|---|
| [baseline](examples/baseline.json) | [baseline.csv](examples/baseline.csv) | 描述、分类分母、两组检验与箱线图 |
| [paired](examples/paired.json) | [paired.csv](examples/paired.csv) | 各组前后配对变化与连线图 |
| [change](examples/change.json)、[forest](examples/forest.json) | paired.csv | 独立组间变化均值差与 95% CI |
| [correlation](examples/correlation.json) | [items.csv](examples/items.csv) | Pearson 矩阵，Holm 校正 |
| [regression](examples/regression.json) | items.csv | 含截距多元线性回归，因变量列在首位 |
| [scale](examples/scale.json) | items.csv | Cronbach α、删题分析与 Bartlett 球形检验 |

litkit 可将 `table.md` 放进手稿，`results.json` 的相对路径和分析命令写入 `.litkit/study-facts.yaml` 的 `statistical_results.source` 与 `command`。手工核对统计设计和样本范围后再标记 verified。`litkit verify table.md --type empirical --check statistics` 只检查格式。

## 单检验输入与输出

- stdin 传入 `{"columns":[[1,2,3],[4,5,6]]}` 或 `{"groups":{"A":[1,2,3],"B":[4,5,6]}}`，二选一。组名按字典序排列。拒绝空组、缺失或非有限数和多余分组。
- `--data` 读取 CSV，`--format auto|wide|long|table` 指明形态。首行全为文本视为表头。两列长表可用文本组名或 group、组名、组别、分组表头。无表头数字组名请指定 long，全数值默认宽表。配对和相关检验要求两列按行匹配。列联表 CSV 按行，JSON 按列，频数必须是非负整数。
- `--test` 支持 analyze（默认）、ttest、welch、paired、mwu、wilcoxon、anova、kruskal、chi2、fisher、pearson、spearman、kendall、shapiro、ks。
- `--report json` 默认输出单个 Result。`md` 和 `csv` 输出单次检验报告。失败返回错误 JSON，退出码 1 为内部错误，2 为输入或不可计算，3 为算源或引擎不可用。`--engine r` 尚未接入。

## 从 0.1.0 迁移

- 新算源要求 Go 1.27，当前模块使用 1.27.5。请用兼容的工具链重建 litkit。历史 KS 和自动分析结果建议用原始数据复算。
- 两独立组 Analyze 改用 Shapiro–Wilk（每组 3–5000 个观测）。两组均未拒绝正态性时选择 Welch t，任一 p<0.05 时按项目策略选择 Mann–Whitney U 并说明原因。等方差 Student t 仍用 `--test ttest`。`lilliefors` 暂停，旧入口明确返回错误，需 Shapiro–Wilk 请显式选择 `shapiro`。
- 全结 Mann–Whitney、差值全零 Wilcoxon、无组内变异 ANOVA 返回输入错误。Pearson 和 Spearman 至少 3 对，Pearson/Spearman 少于 4 对不报 Fisher z 区间。Describe 至少 2 个观测。

## 设计与验证

[产品设计](.harness/specs/design/feature-stats.md) · [接口与配置](.harness/specs/reference/api.md) · [算源矩阵](.harness/specs/reference/stat-packages.md) · [工具链](.harness/specs/conventions/process.md) · [R 对拍](.harness/constraints/oracle/README.md)

运行 `go test ./...`。全量门禁为 Windows `.harness/constraints/gate.ps1` 或 Linux/macOS `bash .harness/constraints/gate.sh`。离线 R 标准答案始终核对，安装 Rscript 后额外执行实时对拍。
