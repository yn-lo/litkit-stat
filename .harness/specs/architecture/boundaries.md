# 分层架构 — gostats

---
last_updated: 2026-09-04
status: active
owner: gostats-core
---

## 设计意图

1. **库与 CLI 解耦**：`stats/` 是纯计算库，`cmd/gostats/` 只做协议适配（读入数据、输出 JSON）。未来加新入口（如 gRPC/R 引擎壳）只增入口，不动计算逻辑。
2. **纯计算隔离 I/O**：`stats/` 禁止触碰网络/文件/系统——统计正确性不与环境耦合，任何消费者（进程内或子进程）得到一致结果，也便于在 CI 里确定性对拍。
3. **算源五库隔离在上游**：`stats/` 是唯一 import 五库的层；CLI 与外部消费者不感知 gonum/insyra 等，更换算源只改 `stats/`。

## 依赖方向

```
cmd/gostats（入口层）
   ↓  import
stats（库层）
   ↓  import（仅算源五库 + math 系）
（oracle/ 独立于主二进制，不进 go.mod 依赖链）
```

箭头单向。`stats/` 不得依赖 `cmd/`；`cmd/` 可依赖 `stats/`。

## 各层职责

### cmd/gostats（入口层）
- 参数解析、数据读入（CSV/JSON）、调用 stats、JSON 输出、退出码语义化
- 不承载统计算法，不做数据加工池外的统计分析
- 唯一允许出现网络/I/O/文件的层

### stats（库层）
- `Analyze` 统一入口（决策链 + 假设校验自动降级）
- 各检验封装、`Result` 契约、正态性判定、描述统计
- 纯计算：只 import math 系与算源五库，禁止 os/net/http/数据库/csv 等 I/O 依赖

### oracle（对拍基建，非运行依赖）
- R 脚本、标准答案、对拍工具；仅测试门禁引用，不打包进主二进制
- 是 insyra 等年轻算源函数"启用与否"的判定依据

## 关键规则（由约束层代码强制执行）

- `stats/` 禁止 import 网络/I/O 标准库与第三方 I/O 包：见 `.harness/constraints/arch/`
- `cmd/` 的 main 包视为入口层，允许依赖 `stats/`
- oracle/ 不进主模块依赖链

## 设计推理

- **为什么 stats 纯计算**：统计正确性是本项目立身之本，纯函数 + 确定性输入便于教科书/R oracle 对拍，也是对"AI 转述给人类"的可信前提。任何 I/O 都引入不确定性，不符合。
- **为什么接口都在 stats 定义**：`Result` 是所有消费者共享的契约，定义在库层最底层，天然成为稳定边界。