# 功能设计：统计分析包

---
last_updated: 2026-09-05
status: draft
owner: gostats-core
---

## 目标

提供一组"**会做前置假设校验、能讲清违规、供 AI 转述给人类**"的统计检验，覆盖**护理与临床科研论文全场景**所可能用到的分析。核心契约是给 AI 的**结构化结果**（`Result`，必出）；人类可读的报告与图表为**可选导出**，仅最终定稿时触发，避免多轮探讨冗余。独立建仓（本仓库），litkit 作为首个消费者直连接入，同时作为独立组件供其他 Go 工具与他人/AI 复用。

## 算源格局（已逐库核实 pkg.go.dev 函数清单，2026-09-04）

| 库 | 角色 | 提供内容 | 成熟度 |
|---|---|---|---|
| **gonum.org/v1/gonum/stat** (+distuv) | 描述统计底座 | 均值/方差/Skew/分位数、Pearson/Kendall、双样本 `KolmogorovSmirnov`、`ChiSquare` 统计量；`distuv` 分布 `CDF/Survival` 求 p。**无假设检验函数** | 高，Go 科学计算事实标准 |
| **aclements/go-moremath/stats** | 已并入 insyra | 原 t 系/Mann-Whitney 职能迁至 insyra（CI/效应量更全），不再直接依赖 | 中高（golang.org/x/perf 血统） |
| **montanaflynn/stats** | 已并入 insyra | 原 Spearman 职能迁至 insyra（含结处理 + p/CI），不再直接依赖 | 高 |
| **HazelnutParadise/insyra/stats** | 推断检验主体 | `TwoSampleTTest`/`PairedTTest`/`SingleSampleTTest`（含 95%CI/效应量/组均值）、`MannWhitneyU`、`PairedWilcoxon`、`OneWayANOVA`/`TwoWayANOVA`/`RepeatedMeasuresANOVA`、`KruskalWallis`、`Friedman`、`Correlation`（Pearson/Spearman/Kendall，含 p/df/CI）、`ChiSquareTest`、`BartlettTest`、`FTest` | ⚠️ 年轻（v0.3.x，2026-05 才合入非参数族），数值正确性必须经 R oracle 对拍后才启用 |
| **glycerine/fisherexact** | 补 Fisher | Fisher 精确检验（2×2）+ 带 Yates 校正卡方 | 小而专，C 代码移植 |

### 纯 Go 覆盖（算源库合计）

- 两组连续：独立 t（等/异方差）、配对 t、单样本 t、Mann-Whitney U、Wilcoxon 符号秩
- 多组连续：单因素/双因素/重复测量 ANOVA、Kruskal-Wallis、Friedman
- 分类：卡方（拟合优度/独立性）、Fisher 精确（2×2）
- 相关：Pearson、Spearman、Kendall τ
- 描述统计：Mean/Median/SD/IQR/分位数、均值/分位数置信区间
- 正态性：Lilliefors（gonum 双样本 KS 改造，单样本校正）

### 纯 Go 硬缺口（仅 R 可解，决定分层分发）

| 缺口 | R 方案 | 备注 |
|---|---|---|
| **SEM/CFA**（路径模型、拟合指数 CFI/RMSEA） | `lavaan` | 量表构建/中介效应刚需，Go 生态整类缺失 |
| **生存分析**（Cox 回归、Kaplan-Meier、竞争风险） | `survival` | R 推荐包，默认安装自带；随访研究刚需 |
| **Shapiro-Wilk** | `shapiro.test` | 纯 Go 只能 Lilliefors 代，论文若点名 Shapiro-Wilk 需 R |
| **现代贝叶斯**（MCMC、层次模型） | `brms`/Stan | 远期 |

另有部分缺口半解：效应量（insyra 结果结构体含 EffectSizes 字段，Cohen's d/Cramer's V/η² 种类待核实）；rstatix 全家桶依赖过重，R 引擎阶段一并评估。

## 分层分发策略

**体积账**：纯 Go 单 exe 约 15-25 MB；R 完整运行时装机 450-500 MB（下载 85-90 MB）；加 lavaan +20-40 MB；rstatix +100-150 MB。

- **默认层（所有用户）**：纯 Go 单二进制，覆盖上述"纯 Go 覆盖"全部检验，安装包保持 ~20 MB
- **R 增强层（可选）**：`gostats --engine r` 显式触发；运行时探测本机 R，无则明确报错并回退纯 Go（缺的检验如实报"需 R 引擎"）
- **增强包分发**：安装器可选勾选或事后单独下载"R 增强包"（约 100-200 MB，含精简 R 运行时 + lavaan），不捆绑进默认安装
- **权威性双保险**：常规检验的正确性由 CI 中的 **R oracle 对拍**背书（开发期用 R 算标准答案断言纯 Go 结果一致）；SEM/生存分析等 R 专属检验由 R 直接执行
- **禁止** cgo 嵌入 R（rgo 路线）：破坏交叉编译、部署需带 R 共享库；统一走子进程 + JSON 协议
- R 引擎具体实现（子进程协议、R 脚本打包）为二期，本期只做纯 Go

## 范围

### 包含（本期，纯 Go 算源）
- **两组连续变量**：独立 t（含 Welch）、配对 t、单样本 t、Mann-Whitney U、Wilcoxon signed-rank
- **多组连续变量**：单因素 ANOVA、Kruskal-Wallis H（双因素/重复测量视二期）
- **分类变量**：卡方独立性（gonum `ChiSquare` + `distuv` 求 p 或 insyra 直接出）、Fisher 精确 2×2
- **相关性**：Pearson（insyra）、Spearman（insyra）、Kendall τ（insyra）
- **分布检验**：Lilliefors 正态性（KS 校正）、双样本 KS
- **描述统计**：Mean/Median/SD/IQR/分位数，供论文表格基线数据
- 统一入口 `Analyze` 返回结构化结果：选定检验、统计量、df、p 值、效应量（可得项）、每项假设校验 PASS/FAIL + 白话补救
- **默认输出**结构化 JSON（必出）；`--report md|csv` 论文报告本期已实现（stdout 输出），统计图留二期 R 引擎

### 不包含（本期）
- R 引擎执行路径（SEM/CFA/生存分析/Shapiro-Wilk/贝叶斯）——二期；分层分发协议本期预留 `--engine` 旗标位
- 图表渲染（SVG/PDF 出版级统计图）——二期随 R 引擎（ggplot2）；本期 Markdown 报告与 CSV 结果表已实现（`--report md|csv`，走 stdout 可重定向落盘）
- 效应量全套（Cohen's d/Cramer's V/η²）——随 insyra 核实后按需补
- 概率分布全套封装，仅暴露检验所需最小面

## 分层设计

仓库双产物：`stats/` 公共库（纯计算）+ `cmd/gostats/` CLI。

### stats（库层）
- `analyze.go`：`Analyze` 统一入口（两组比较决策链，含假设校验自动降级）
- `tests.go`：封装各库假设检验（t 系/配对/Mann-Whitney/Wilcoxon ← insyra）
- `multigroup.go`：单因素 ANOVA/Kruskal-Wallis（← insyra，透传 SS/MS/秩和）
- `chi2.go`：分类变量卡方（gonum）+ Fisher 精确（fisherexact，含 OR）
- `corr.go`：Pearson/Spearman/Kendall（insyra，含 p/df/CI）
- `normality.go`：正态性判定（Lilliefors/KS）→ 驱动 t 系 vs 非参数系
- `desc.go`：描述统计（均值/中位数/SD/分位数）
- 依赖：gonum + insyra + fisherexact，**全部隔离在本包内**，CLI 与外部消费者不感知上游
- **纯计算硬约束**：只允许 math 系与算源库，禁止网络/I/O/文件系统依赖

### cmd/gostats（入口层）
`gostats --data x.csv`（默认出结构化 JSON；`--report json|md|csv` 可选论文报告，md/csv 走 stdout；`--engine r` 旗标位预留，二期实现）；CLI 负责唯一 I/O（读入数据、输出结果）。

### oracle（对拍基建，不进主二进制，二期建设）
R 对拍脚本、标准答案、对拍工具，归属本仓，见 `.harness/constraints/oracle/`；本期教科书算例验证不依赖它。

## 关键规则/约束

- 统计正确性属"不可省"硬约束：p 值/自由度一律由上游库计算，禁止手写近似公式
- 分层单向：`stats/` 不得依赖 `cmd/`；`cmd/` 可依赖 `stats/`
- 默认零冗余：普通调用只输出结构化 JSON；报告/图表按旗标显式触发（`--report md|csv` 本期；统计图二期）
- 结构化结果字段最小化：检验/统计量/df/p/效应量/假设校验项，够 AI 判断即可
- 假设校验失败自动降级：正态不成立 → 自动落非参数并列明降级原因到结果
- 引用多库时必须标注各函数归属，避免误判某检验的算源
- insyra 启用前提：对应检验先通过 R oracle 对拍测试；未过对拍的 insyra 函数不暴露
- 禁止 cgo 嵌 R；R 引擎（二期）只走子进程 + JSON 协议

## 测试要求

- [ ] TDD：`Analyze` 决策链——正态数据走 t / 非正态自动落 Mann-Whitney（教科书已知数据对拍）
- [ ] t/配对 t/Mann-Whitney 各一个已知数据用例（insyra 直出），断言统计量/p 与教科书或 SPSS 一致
- [ ] Wilcoxon 符号秩/单因素 ANOVA/Kruskal-Wallis 已知数据用例（insyra），期望值双源核对（教材 + SPSS/R 发表输出），覆盖含结与不均衡 n 边界用例
- [ ] 卡方 2×2：断言 χ²、df、p 与手工计算一致；Fisher 精确小样本用例
- [ ] 相关：Pearson/Spearman/Kendall 已知数列断言 r/ρ，并断言 p/df/CI 存在
- [ ] 正态性：正态样本 PASS、偏态/离群样本 FAIL 且降级路径正确
- [ ] `Result` JSON 序列化：默认字段最小集，无报告冗余；CI/EffectSizes/Stats 透传字段存在
- [ ] gate 门禁：go.mod 新增算源依赖过 lint/vulncheck/arch/oracle

## 对外对接契约（未来接入方必读）

litkit 是 gostats 的**首个消费者**，未来其他 Go 工具 / 非 Go 工具 / AI agent 均通过同一契约接入：

**Result 数据契约**
- `Result` 字段**只增不改名、不删**；新增字段必须向后兼容——这是所有消费者的唯一稳定契约
- 字段最小化：检验/统计量/df/p/效应量/假设校验项，够下游判断即可；报告/图表不进默认结果

**CLI 协议（cmd/gostats）**
- 统一 `JSON stdin/stdout`；进程退出码语义化（0=成功，非 0=错误类型），AI 与编程工具共用此协议
- 必带 `--version`：输出 gostats 自身版本 + 上游算源版本，便于对接方记录/复现环境
- 输入校验返回明确错误类型（样本量不足、分组不一致），而非静默 NaN

**引擎路由**
- `--engine go`（默认，进程内）/ `--engine r`（子进程，二期）；无 R 时明确报错并回退纯 Go
- 缺 R 专属检验（SEM/生存分析等）如实报"需 R 引擎"，不伪造结果

**对接边界**
- litkit 只依赖 gostats 公共 API 与外部契约，不感知上游算源库
- oracle 基建（R 对拍脚本 / 标准答案 / 对拍工具）归 gostats 仓，下游不重复建；正确性证明件由本仓维护

## 备注

- insyra/gonum 均 v0.x/事实标准，封装层隔离其上游变更，避免波及 CLI 与外部消费者
- 二手资料宣传与实际 API 有落差（例：多来源声称 gonum 有完整假设检验），一律以 pkg.go.dev 实测函数清单为准
- 仓库名 gostats 为占位，正式建仓前查重