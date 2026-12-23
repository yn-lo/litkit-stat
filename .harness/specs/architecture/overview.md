---
last_updated: 2026-12-23
status: active
owner: gostats-core
---

# 架构概览

模块 `github.com/yn-lo/gostats`。Go 1.27.5，CLI 使用 Cobra。litkit 可直接 import 计算包，其他消费者通过标准输入输出对接。

## 数据流与交付边界

- 单检验使用 `cmd/gostats → stats → Result`，显式请求后可输出 Markdown / CSV。
- 论文配置使用 `cmd/gostats → dataset.Analyze → stats`。同一次运行的 `dataset.Analysis` 同时提供原值、受试者对齐后的样本和检验结果，分别由 `table.Build` 与 `plot.Build` 消费。

| 职责 | 位置与约束 |
|---|---|
| 输入与输出 | `cmd/gostats` 负责 CSV、JSON、字体文件、输出路径、版本及错误码 |
| 样本和指标 | `dataset` 校验设计，处理分组、缺失及配对，绑定指标、显示模板与分析 ID |
| 统计 | `stats` 封装[算源](../reference/stat-packages.md)，返回未舍入的 Result / Descriptives |
| 表 | `table` 根据指标和列定义构建层级行、合并表头和脚注，共用单元格生成 HTML 和 DOCX |
| 图 | `plot` 绑定原始点、摘要及检验，生成以点为单位的版面，SVG 与 PNG 共用图元 |
| 回归验证 | 独立 R 脚本、离线答案、Go 用例与 [CLI 合成样例](../../../examples/) |

模板只改变展示。表图共用 `dataset.DisplayStyle` 和未舍入的统计量。不同进程的导出须使用相同输入、配置和版本。详细见[分层边界](boundaries.md)和[开发计划](../design/roadmap.md)。
