---
last_updated: 2026-12-23
status: active
owner: gostats-core
---

# 算源归属与验证

版本以 [go.mod](../../../go.mod) 和 CLI `--version` 为准。新增、替换或升级算源须验证固定版本源码、[接口](api.md)、独立数值案例和退化输入。禁止直接根据宣传材料启用函数。

| 方法 | 固定版本 API | 约定与回归 |
|---|---|---|
| Shapiro–Wilk | [go-statistics/stats v0.1.1](https://pkg.go.dev/github.com/go-statistics/stats@v0.1.1#ShapiroWilk) | 3–5000 个有限观测，拒绝常量。R 与 SciPy 参考值，覆盖偏态与小样本 |
| 双样本 KS | [KSTest2Samp](https://pkg.go.dev/github.com/go-statistics/stats@v0.1.1#KSTest2Samp) | 双侧、自动精确/渐近，连续分布假设，非离散含结专用分布。保留 D 位置与符号 |
| Pearson 卡方 | [Chi2Contingency](https://pkg.go.dev/github.com/go-statistics/stats@v0.1.1#Chi2Contingency) 与 ndarray.FromData | 关闭 Yates 校正，上游返回 χ²、df、p 和各格期望数。库另算 Cramer's V |
| t 检验 | [insyra/stats v0.3.6](https://pkg.go.dev/github.com/HazelnutParadise/insyra@v0.3.6/stats) 的 TwoSampleTTest、PairedTTest、SingleSampleTTest | 自动选 Welch，显式 Student 用等方差；保留均值、CI、效应量 |
| 秩检验 | insyra.MannWhitneyU、PairedWilcoxon | 双侧、自动精确/近似，保留 U1、U2 或有效对数、有效 z、CI 和效应量。全结或全零差值返回错误 |
| 多组 | insyra.OneWayANOVA、KruskalWallis | 不均衡、含结、PlantGrowth 回归；保留 SS、MS、df 或秩和 |
| 相关 | insyra.Correlation | Pearson、Spearman、Kendall τ-b。系数作为主效应；Pearson 和 Spearman 的 Fisher z 区间限 n≥4 |
| Fisher | [fisherexact.FisherExactTest22](https://pkg.go.dev/github.com/glycerine/fisherexact@v0.3.6#FisherExactTest22) | 双侧、单侧概率与表概率。另给出有限的样本 OR，不等同于条件极大似然估计 |
| 描述 | [gonum/stat](https://pkg.go.dev/gonum.org/v1/gonum@v0.17.0/stat) | 样本 SD、经验分位数（R type 1），至少 2 个值 |

Lilliefors 暂无验证通过的纯 Go 算源，保留调用签名并报错，不以其他检验冒名代替。go-moremath、montanaflynn 不作为直接依赖。R 参考脚本仅用于[数值验证](../../constraints/oracle/README.md)。

## 分析扩展

固定版本 [insyra/stats v0.3.6](https://pkg.go.dev/github.com/HazelnutParadise/insyra@v0.3.6/stats) 的 AdjustPValues（Holm、Bonferroni、BH）、LinearRegression（含截距 OLS）、CronbachAlpha（原始、标准化、Feldt 区间及条目统计）、BartlettSphericity（球形检验）。变动量的 Welch/Student 检验复用既有算源。没有上游残差自由度字段时不自行推导。

[扩展 R 核对](../../constraints/oracle/extended.R) 使用 t.test、p.adjust、lm、cor 和可选 psych。[Python 独立参考](../../constraints/oracle/extended.py) 使用 statsmodels、Pingouin 和 factor_analyzer。固定测试见 stats/model_test.go 与 cmd/gostats/paper_test.go。矩阵样本须多于列数，无常量及完全线性相关列。含截距矩阵的条件数超过 10¹² 时保守拒绝。