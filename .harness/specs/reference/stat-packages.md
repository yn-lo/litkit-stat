# 统计包选型与覆盖矩阵 — gostats

---
last_updated: 2026-09-05
status: active
owner: gostats-core
---

> 算源选择的唯一依据。所有能力均**以 pkg.go.dev 实测函数清单为准**，不信二手宣传。本文档是设计文档 [feature-stats.md](../design/feature-stats.md) 的选型支撑。

## 选型结论

**五库分工，缺一不可**：

| 库 | 角色 | 成熟度 | 选型理由 |
|---|---|---|---|
| `gonum.org/v1/gonum/stat`(+distuv) | 描述统计底座 + 分布 | 高（Go 科学计算事实标准） | 数值性能 / 分布求 p / 底层 BLAS |
| `aclements/go-moremath/stats` | 推断检验主体（t 系 + Mann-Whitney） | 中高（golang.org/x/perf 血统） | 高质量假设检验 + 结校正 |
| `montanaflynn/stats` | 补 Spearman 与描述 | 高 | 零依赖、Spearman 现成 |
| `HazelnutParadise/insyra/stats` | 补多组与非参数族 | ⚠️ 年轻（v0.3.x） | Wilcoxon/ANOVA/Kruskal 现成；**必须过 R oracle 对拍才启用** |
| `glycerine/fisherexact` | 补 Fisher | 小而专 | Fisher 精确(2×2)，C 代码移植 |

## 各库函数清单（逐库逐函数）

### gonum.org/v1/gonum/stat
- 描述：`Mean` `Median` `Mode` `Variance` `StdDev` `PopVariance` `PopStdDev` `StdErr` `Skew` `ExKurtosis` `Min` `Max` `Quantile` `Histogram`
- 相关：`Correlation`(Pearson) `Kendall` `Spearman`（`Spearman*` 辅助）`CCC`
- 检验：`KolmogorovSmirnov`（双样本）`ChiSquare(obs, exp)`（**只算统计量，p 需接 distuv**）
- 其他：`LinearRegression` `ROC` `AUC` `Entropy` `KullbackLeibler` `CovarianceMoment`
- **不含**任何单样本/多组假设检验函数（t 检验等均在姊妹库）

### gonum.org/v1/gonum/stat/distuv
- 分布：`Normal` `StudentT` `ChiSquare` `F` `Binomial` `Poisson` `Bernoulli` `Beta` `Gamma` `Exponential` `Uniform` `Laplace` 等
- 方法：`CDF` `Survival` `Quantile` `Mean` `StdDev` `Variance`（卡方 p = `ChiSquare{DF}.Survival(χ²)`）

### aclements/go-moremath/stats
- 检验：`TwoSampleTTest` `TwoSampleWelchTTest` `PairedTTest` `OneSampleTTest` `MannWhitneyUTest`（内置结校正 + 精确/近似自动切换）
- 分布：`NormalDist` `StudentsTDist` `ChiSquareDist` `BinomialDist` `HypergeometricDist` `BetaDist`
- 描述/C I：`MeanCI` `QuantileCI` `StdDev` `Quantile` `IQR` `Median`
- **没有**：Wilcoxon 符号秩、ANOVA、Kruskal-Wallis、Spearman、Friedman

### montanaflynn/stats
- 描述统计全套（均值/中位数/众数/方差/标准差/MAD/IQR/分位数/四分位离群检测/调和/几何均值）
- 相关：`Correlation`(Pearson) `Spearman` `AutoCorrelation`
- 检验：`ZTest` `ChiSquare`（统计量级）
- 其他：`LinearRegression` `ExponentialRegression` `LogarithmicRegression`、距离函数、`Entropy`、`SoftMax`、`Sigmoid`、`Sample`

### HazelnutParadise/insyra/stats
- 检验：`WilcoxonTest`（符号秩）`OneWayANOVA` `TwoWayANOVA` `RepeatedMeasuresANOVA` `KruskalWallis` `Friedman` `ChiSquareTest` `BartlettTest` `FTest`
- 描述：完整描述统计、置信区间、效应量（结果结构体含 EffectSizes 字段）
- ⚠️ 年轻库，v0.3.x 才合入非参数族；**数值正确性须逐检验 R oracle 对拍通过后启用**

### glycerine/fisherexact
- `FisherExact`（2×2）`ChiSquareYates`（带 Yates 校正卡方）；C 代码移植（htslib 修正版）

## 纯 Go 覆盖矩阵（五库合计）

| 检验/功能 | 算源 | 状态 |
|---|---|---|
| 独立 t（等方差） | go-moremath `TwoSampleTTest` | ✅ |
| 独立 t（Welch） | go-moremath `TwoSampleWelchTTest` | ✅ |
| 配对 t | go-moremath `PairedTTest` | ✅ |
| 单样本 t | go-moremath `OneSampleTTest` | ✅ |
| Mann-Whitney U | go-moremath `MannWhitneyUTest` | ✅ |
| Wilcoxon 符号秩 | insyra `WilcoxonTest` | ✅（本期·教科书双源验证） |
| 单/双/重复 ANOVA | insyra `*ANOVA` | ✅（单因素本期·教科书双源验证；双/重复二期） |
| Kruskal-Wallis | insyra `KruskalWallis` | ✅（本期·教科书双源验证） |
| Friedman | insyra `Friedman` | ✅（二期） |
| 卡方（拟合/独立性） | gonum `ChiSquare` + distuv 求 p / insyra `ChiSquareTest` / fisherexact `ChiSquareYates` | ✅ |
| Fisher 精确 2×2 | fisherexact `FisherExact` | ✅ |
| Pearson | gonum / montanaflynn `Correlation` | ✅ |
| Spearman | montanaflynn `Spearman` | ✅ |
| Kendall τ | gonum `Kendall` | ✅ |
| Lilliefors 正态性 | gonum 双样本 KS 改造（单样本校正） | 🟡 需自写薄壳 |
| 双样本 KS | gonum `KolmogorovSmirnov` | ✅ |
| 描述统计（均/中位/SD/IQR/分位） | gonum + go-moremath + montanaflynn | ✅ |
| 均值/分位置信区间 | go-moremath `MeanCI`/`QuantileCI` | ✅ |

## 硬缺口（仅 R 可解）

| 缺口 | R 方案 | 说明 |
|---|---|---|
| SEM/CFA（路径/拟合指数） | `lavaan` | Go 生态整类缺失 |
| 生存分析（Cox/KM/竞争风险） | `survival` | R 推荐包 |
| Shapiro-Wilk | `shapiro.test` | 纯 Go 只能 Lilliefors 代 |
| 现代贝叶斯（MCMC/层次） | `brms`/Stan | 远期 |

## 已被否定的方案（为什么不用）

| 方案 | 否决原因 |
|---|---|
| 自写统计公式、R 只做校验 | 统计正确性是红线，手写公式=制造第二个 bug；且对拍只覆盖想到的用例 |
| cgo 嵌 R（rgo 路线） | 破坏交叉编译、部署需带 R 共享库 |
| R 作为必需运行时 | 宿主必须装 R，崩溃点；改为可选引擎 + CI oracle |

## 关键警示

- 二手资料多声称"gonum 有完整假设检验/t 检验/ANOVA"——**实测 gonum/stat 无任何单样本/多组检验函数**，t 系在 go-moremath，ANOVA 系在 insyra。引用多库必须标注函数归属。
- 采用任何包前：核对维护状态 / Go 版本兼容 / 数值边界；先过 R oracle 对拍再进产品代码。