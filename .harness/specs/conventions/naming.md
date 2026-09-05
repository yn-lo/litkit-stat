# 命名规范 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

## 规则

| 标识符类型 | 约定 | 示例 |
|---|---|---|
| 导出标识符（类型/函数/字段） | PascalCase | `Analyze`、`Result`、`AssumptionCheck` |
| 非导出标识符 | camelCase | `normalityCheck`、`dropPaired` |
| 包名 | 单词小写，简短 | `stats`、`cmd` |
| 常量 | 按 Go 惯例（驼峰） | `defaultAlpha` |
| 接口名 | 名词/动词 + `er` | `TestProvider` |

## 背景与意图

- **驼峰而非 snake_case**：Go 标准库与算源五库惯例，工具链默认支持
- **命名跟随领域语言**：`Result` / `AssumptionCheck` / `Analyze` 与设计文档术语一一对应，AI 可直接对照实现
- **包名简短**：调用处 `stats.Analyze` 而非冗长前缀

## 具体规则由约束层执行

→ 见 `.harness/constraints/style/.golangci.yml`