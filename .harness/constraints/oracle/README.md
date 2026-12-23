# R 独立数值回归

[reference.R](reference.R) 仅使用 R 基础发行版。第一批 [answers.csv](answers.csv) 由 WebR 0.6.1 的 R 4.6.0 执行该脚本生成。每行无表头，依次为 CLI 检验名、统计量、双侧或相应检验的 p 值。Pearson 按 Result 使用相关系数 r。KS 明确 exact，Welch 不合并方差，卡方关闭 Yates 校正。

1. `go test ./... -count=1 -run Oracle -v` 始终通过真实 CLI 路由和 JSON 编码检查固定答案及 stats 包的 SciPy 边界参考值。
2. 有 Rscript 时 [TestOracleR](../../../cmd/gostats/oracle_test.go) 额外执行 `Rscript --vanilla .harness/constraints/oracle/reference.R`，逐项核对实时输出。无 R 只跳过 live 子测试。R 不进入发布依赖。
3. 每个 R 数值容差为 `1e-12 + 1e-7 × |参考值|`。未知、重复、缺行、非有限值或超差都失败。输入与方法选项见脚本和测试，升级时人工审核差异，禁止自动覆盖基线。
4. 新增检验先增加独立样例。后续扩展到效应量、区间、含结、校正和随机样本。当前六例仅覆盖首批方法，不能推断所有选项均已验证。

## 扩展对拍

- [random.R](random.R) 以固定种子生成 24 份独立数据，各自对 Welch、配对 t、Pearson 计算统计量、双侧 p、自由度和 95% CI。[random.csv](random.csv) 由 WebR 4.6.0 环境下的基础 R 生成，保留输入序列。TestOracleRandom 每次检查全部 72 例，并在有 Rscript 时重新生成独立数据对拍。
- [extended.R](extended.R) 从仓库根运行。变化量直接读取 examples/paired.csv 并按 ID 重排，避免手工抄录。补充 p.adjust、lm 和 cor 核对，psych 为可选包。
- [extended.py](extended.py) 使用独立的 statsmodels、Pingouin 和 factor_analyzer。对应测试为 TestOracleExtended 和 TestOracleChange。Python 与 R 扩展包仅用于人工复核。