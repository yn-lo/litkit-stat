---
last_updated: 2026-12-23
status: active
owner: gostats-core
---

# 架构概览

模块 `github.com/yn-lo/gostats`。Go 1.27.5，CLI 使用 Cobra。litkit 可直接 import 计算包，其他消费者通过标准输入输出对接。

## 数据流与交付边界

`CSV / JSON → 校验与分组 → 计算与假设决策 → Result → 显式请求的报告或图表`

| 职责 | 当前 | 计划 |
|---|---|---|
| 输入 | `cmd/gostats` 解析和校验，库复核形状和数值 | 用数据集描述变量、单位、受试者、重复测量和缺失策略 |
| 统计 | `stats` 封装[算源](../reference/stat-packages.md)，返回未舍入的 Result / Descriptives | 按变量绑定指标、方法和分析标识 |
| 表 | 单检验 Markdown / CSV | Table 保存层级行列、合并关系、指标引用、脚注；输出 HTML / DOCX |
| 图 | 尚无渲染接口 | Plot 绑定样本、图层、坐标轴和比较引用；输出 SVG / PNG |
| 接入 | `cmd/gostats` 负责 I/O、版本、CLI 格式及退出码 | litkit 与 CLI 共用声明式配置及渲染数据 |
| 验证 | 独立的 R 脚本、离线答案和 Go 测试 | 扩大随机及图表回归，验证正文、图、表的数值一致性 |

配置解析、统计计算、表图组织、排版分别演进。未来按实际交付引入 dataset、table、plot、render 包，避免提前创建空接口。模板只改变展示，不得反向触发重算。详细见[分层边界](boundaries.md)和[开发计划](../design/roadmap.md)。
