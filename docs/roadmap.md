# Orchestrator Roadmap

> 演进方向记录，非当前功能清单。当前已实现的能力见 [tech.md](tech.md)。

## 定位与设计北极星

- **定位**：模型运行编排（对标 Alteryx One 的 execution orchestration）——调度、监控、留痕一组模型任务（prwReader / facReader / modelALM / modelValuationEV …）。
- **风格**：Apple 式简洁（对标 Linear / Things 3 / Prefect）——单一主界面、渐进披露、克制状态、留白。
- **设计系统落地手法**：MAOP 思路（design token + 间距"内紧外松"）。
- **核心可视化**：Prefect 思路（运行历史列表 + 运行时间线）。

## 设计原则

1. 单一主界面，别铺满卡片和指标。
2. 渐进披露：复杂项折叠，只露常用部分。
3. 状态克制：圆点/细线，少用大色块 badge。
4. 留白 + 字体层级（一粗一细）。
5. 自然语言替代表单（"每天 09:00 跑" 而非一堆 cron 下拉框）。

## 路线（分阶段）

### Phase 0 — 设计底座（MAOP 风格）· 工作量低

目标：让 UI 更简洁、更规范。

- 设计 token 规范化：颜色（品牌/状态/文字层级）、间距（`--sp-1~10`，内紧外松）、圆角、字体层级。
- 收掉冗余 chrome，任务表为主视图；overview 指标条收成一行小字。
- 状态表达克制化（圆点/细线）。
- 顶部 in-flight pill + flyout（hyperhive 思路）：标题栏"正在运行 N"，点开列出 running/queued + 耗时。
- 任务表按"启用/停用"或 stage 分组折叠（Optimizely 思路）。

### Phase 1 — 运行闭环（Prefect 风格）· 工作量中 ⭐

目标：让"运行"可回看、可理解。

- **运行历史（Runs）**：后端加结构化运行索引（现在日志只散在 `output/YYYYMMDD/`），前端加 Runs 列表（时间 / 状态 / 成功失败数 / 耗时），点开看该次日志。
- **运行时间线（Timeline）**：每任务一条横条（起止 / 耗时 / 状态色），同 stage 并排、跨 stage 上下错开；点击展开任务详情。
- **单次运行详情页**：元信息（状态 / 耗时 / 参数 / 标签）+ 时间线 + 日志。

### Phase 2 — 稳健性 · 工作量低-中

- 失败重试：每任务 retry 次数 + 间隔。
- 错误结构化 + 可操作建议。
- （可选）运行前 dry-run 校验汇总。

### Phase 3 — 依赖 + 自动化 · 工作量中-高

- **DEPENDS_ON（DAG）** + Graph 视图（Airflow / Dagster 的图）：从"层"进到"边"。
- **定时/周期运行**：cron 调度 + 句子式 UI（hermes 思路："每天 09:00 / 每周一 08:00"），服务端常驻按点触发。
- **参数矩阵/批量扫描**：同一模型多组输入（scenario × product）一键展开成一批任务。

### Phase 4 — 治理 + 精算领域化 · 工作量高

- **运行可追溯（provenance）**：记录模型版本 / 输入 / 魔法参数 / 输出，可复现 + regulator-ready 报告。
- **模型注册表（model registry）**：为每个模型定义标准输入/输出/参数，新建任务自动填字段。
- **输出 diff / 对比**：两次运行结果对比（对接 replicating-spreadsheet 方向）。

## 优先级与依赖

- 顺序：**Phase 0 → Phase 1 → Phase 2 → Phase 3/4 按需**。
- Phase 0（风格）与 Phase 1（功能）**可并行**，互不冲突。
- Phase 3 的 DEPENDS_ON 依赖 Phase 1 的运行时序数据；定时运行依赖 Phase 1 的运行历史。
- Phase 4 依赖 Phase 1 的 provenance 数据基础。
