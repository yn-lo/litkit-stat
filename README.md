# gostats

简体中文 | [English](README.en.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/yn-lo/gostats.svg)](https://pkg.go.dev/github.com/yn-lo/gostats)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go Version](https://img.shields.io/badge/Go-1.26-blue)

面向护理与临床医学科研的 Go 统计检验库。核心契约是给 AI 的**结构化结果**（`Result` JSON 必出）；它同时提供纯计算库（`stats/`，进程内 import）和 JSON stdin/stdout 的 CLI（`cmd/gostats/`，供非 Go 工具与 AI agent 消费）。

> 统计正确性红线：p 值/自由度一律由上游算源（gonum / insyra / fisherexact）计算，不手写统计近似公式；假设不成立时自动降级并说明原因。

---

## 目录

- [功能总览](#功能总览)
- [安装](#安装)
- [快速开始（CLI）](#快速开始cli)
- [输入](#输入)
- [输出](#输出)
- [Go 库用法](#go-库用法)
- [架构与算源](#架构与算源)
- [测试与门禁](#测试与门禁)
- [测试数据集](#测试数据集)
- [路线图（未实现）](#路线图未实现)
- [许可证](#许可证)

---

## 功能总览

| 类别 | 检验 | 算源 |
|---|---|---|
| 两组比较 | 独立 t（等方差）· Welch t · 配对 t · 单样本 t | insyra |
| 两组比较 | Mann-Whitney U · Wilcoxon 符号秩 | insyra |
| 多组比较 | 单因素 ANOVA · Kruskal-Wallis H | insyra |
| 分类 | 卡方独立性（r×c）· Fisher 精确（2×2） | gonum / fisherexact |
| 相关 | Pearson · Spearman · Kendall τ-b | insyra |
| 分布/描述 | Lilliefors 正态性 · 双样本 KS · 描述统计（Mean/Median/SD/IQR） | 自写(发表近似) / gonum |
| 决策链 | `Analyze`：正态性校验 → 自动选 t 或降级 Mann-Whitney | — |

## 安装

作为库使用：

```bash
go get github.com/yn-lo/gostats
```

## 快速开始（CLI）

```powershell
go build -o gostats.exe ./cmd/gostats     # Windows
# GOOS=linux GOARCH=amd64 go build -o gostats ./cmd/gostats   # Linux/macOS

# 文件输入
./gostats.exe --data testdata/datasets/glucose_two_groups.csv
# stdin JSON 输入（零临时文件）
echo '{"columns":[[6.2,6.6,7.1],[8.1,8.8,9]]}' | ./gostats.exe --test ttest
# 论文格式 Markdown 报告
./gostats.exe --data testdata/datasets/bp_before_after.csv --test paired --report md
# 版本与协议自述
./gostats.exe --version
./gostats.exe --help
```

`--test` 可选值：`analyze`（默认）/ `ttest` / `welch` / `paired` / `mwu` / `wilcoxon` / `anova` / `kruskal` / `chi2` / `fisher` / `pearson` / `spearman` / `kendall` / `lilliefors` / `ks`。

## 输入

**两种入口（二选一）**：`--data <file.csv>`，或管道 stdin JSON（未给 `--data` 时）。

**CSV 三种形态（自动识别，无需声明）**：

- **宽格式**：每列一组数据（全部数值）→ 两组比较 / 配对 / 相关
- **长格式**：两列 `组名,数值` → 多组检验（anova/kruskal）
- **列联表**：全数值矩阵（行×列计数）→ chi2/fisher
- 首行含非数值单元格视为表头（列名），否则首行即数据

**stdin JSON 两种形态**：

```json
{"columns": [[1,2,3],[4,5,6]]}            // 宽格式
{"groups": {"A":[1,2,3], "B":[4,5,6]}}    // 长格式
```

**每检验的输入要求**（`--help` 全文给出）：样本量下限（如 `analyze` 各组 n≥4、`lilliefors` n≥4、t 系 n≥2）、等长要求、2×2 约束等；不满足时退出码 2 + `{"error":"..."}`。

## 输出

**`--report json|md|csv`**（默认 `json`），全部走 stdout（可重定向落盘），不生成文件：

| 格式 | 内容 |
|---|---|
| `json` | 单行结构化 JSON：`Test` / `Statistic` / `DoF` / `P` / `EffectSize` / `CI` / `EffectSizes` / `Stats` / `Checks` / `Note` |
| `md` | 论文格式 Markdown 报告：标准表述行（`t(38) = -3.093, p = 0.004`）+ 数值表 + 假设校验清单 |
| `csv` | 统计结果表（Excel/论文表格直接可用） |

失败时输出 `{"error":"..."}`。退出码：`0` 成功 / `2` 输入错误 / `3` 缺引擎 / `1` 内部错误。

## Go 库用法

```go
import "github.com/yn-lo/gostats/stats"

// 自动决策链：正态 → 独立 t，非正态 → Mann-Whitney U（降级原因写入 Note/Checks）
res, err := stats.Analyze(x, y)
if err != nil { /* 处理 ErrTooSmall / ErrEmpty 等 */ }

// 单检验
res, err = stats.OneWayANOVA(group1, group2, group3)
```

`litkit` 通过 `replace` 直连本仓进程内消费。

## 架构与算源

- `stats/`：纯计算层，无网络/文件/进程依赖（只准 math + 算源库）。
- `cmd/gostats/`：I/O 层（CSV/JSON 解析、渲染、退出码）。
- 算源归属（以 pkg.go.dev 实测为准）：t 系/MWU/Wilcoxon/ANOVA/Kruskal/相关 ← insyra；卡方/描述 ← gonum；Fisher ← fisherexact；Lilliefors/KS 的 p 为自写近似（已在 Note 中如实声明，教科书/R 对拍验证）。95%CI/效应量/组统计量按"算源透传"原则随上游保留（`CI`/`EffectSizes`/`Stats`）。
- 二期：R 引擎只走子进程 + JSON 协议，禁止 cgo 嵌 R。

## 测试与门禁

```powershell
go test ./stats/ ./cmd/gostats/          # 教科书已知数据对拍
.harness/constraints/gate.ps1            # Windows 全量门禁
bash .harness/constraints/gate.sh        # Linux/macOS
```

门禁：gofmt / build / lint / vet / test / cover / arch / vuln（+ R oracle 对拍，本机无 R 时自动跳过）。

## 测试数据集

`testdata/datasets/` 内置 8 个护理/临床真实形态数据集（详见 `testdata/README.md`），`testdata/results/` 为 CLI 真实运行输出（可人工审查）。

## 路线图（未实现）

- 二期 R 引擎：Shapiro-Wilk、生存分析（Cox/KM/竞争风险）、SEM/CFA、贝叶斯（brms/Stan）
- 双因素 ANOVA、重复测量 ANOVA、Friedman（insyra 有 API，未过 R oracle 对拍，按红线不暴露）
- 卡方拟合优度、描述统计置信区间
- 出版级统计图（ggplot2）

## 许可证

[MIT](LICENSE) &copy; 2026 yn-lo