# 架构概览 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

## 技术栈

- Go 1.26（module `github.com/<owner>/gostats`）
- 算源五库：gonum/stat(+distuv) · aclements/go-moremath/stats · montanaflynn/stats · HazelnutParadise/insyra/stats · glycerine/fisherexact
- CLI：cobra，JSON stdin/stdout
- 对拍：R（`stats`/`rstatix`/`lavaan`/`survival`）作 oracle（二期建设，本期不依赖）

## 产物划分

| 产物 | 路径 | 消费者 | I/O |
|---|---|---|---|
| 公共统计库 | `stats/` | litkit 等 Go 工具进程内 import | 无（纯计算） |
| CLI 可执行 | `cmd/gostats/` | 非 Go 工具 / AI agent / 人类 | 有（读数据、出 JSON） |

## 模块职责

- **stats**：`Analyze` 统一入口、各组检验封装、`Result` 契约定义、假设校验决策链。纯计算，零 I/O。
- **cmd/gostats**：参数解析、数据读入、调用 stats、`--engine`/`--version` 旗标、JSON 输出、退出码。唯一 I/O 层。
- **oracle/**：R 对拍脚本与标准答案，不上线到主二进制，供测试门禁调用。

## 部署拓扑

单二进制 CLI（纯 Go）。未来 R 引擎以子进程方式可选附加，不链接进主二进制（禁止 cgo 嵌 R）。