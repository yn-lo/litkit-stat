# R oracle 对拍 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

## 目的

统计正确性是本项目的立身之本。`insyra`（及未来新增的年轻算源）的数值正确性未经第三方背书，需先建立标准答案、通过验证后才允许暴露。R 在这里是"权威 oracle"，不是运行时依赖。

> **状态（2026-09-05）**：本目录为二期基建，本期未建设。本期 insyra 启用门槛 = 教科书已知数据双源核对 + 边界用例（见 [feature-stats.md](../../specs/design/feature-stats.md)）；本目录的大规模随机对拍是其升级路径。

## 目录约定

```
oracle/
├── scripts/       # R 脚本：对给定数据算各种检验的标准答案（t/ANOVA/Kruskal/Wilcoxon/…）
├── answers/       # 标准答案 JSON/CSV（R 输出），由 RunCommand 脚本生成并入库
└── compare_test.go 或规则     # 断言 Go 结果与标准答案一致（容差）
```

## 工作流（TDD 前提）

1. 写 `scripts/<test>.R`，用 `t.test()` / `kruskal.test()` / `wilcox.test()` / `aov()` 等 R 标准函数算答案
2. 在本机有 R 的环境跑 `.harness/constraints/gate.ps1`（含 oracle-check），输出写 `answers/`
3. 写 Go 侧测试：对同一数据跑 `stats` 库，断言结果与 `answers/` 在容差（如 1e-6）内
4. **未过对拍的 insyra 函数不得暴露** —— 由测试门禁保证

## 优雅降级

- 本机无 R：oracle-check 跳过并提示，不阻塞；仓库 commit 的 `answers/` 仍是回归基线（有 R 时生成）
- CI 服务器应安装 R，跑全量对拍

## 使用 R 函数对照

| 检验 | R 函数 （stats 包） |
|---|---|
| 独立/配对 t | `t.test()` |
| Mann-Whitney U | `wilcox.test()` |
| Wilcoxon 符号秩 | `wilcox.test(paired=TRUE)` |
| ANOVA | `oneway.test()` / `aov()` |
| Kruskal-Wallis | `kruskal.test()` |
| 卡方/Fisher | `chisq.test()` / `fisher.test()` |
| Shapiro-Wilk | `shapiro.test()` |