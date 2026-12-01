# Orchestrator Roadmap

> 演进方向记录。当前已实现的能力见 [tech.md](tech.md)。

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

### Phase 0 — 设计底座（MAOP 风格）· ✅ 已完成（部分）

- ✅ 设计 token：补了 `--radius` / `--radius-sm` / `--sp-1~6`（颜色/字体 token 原本已有）。
- ✅ 标题栏 **Tasks / Runs** 视图切换 tab。
- ✅ 顶部 **in-flight pill**：运行中显示"● N running · M queued"。
- ⏸ 任务表按"启用/停用"或 stage 分组折叠（Optimizely 思路）——暂缓，Phase 1 时间线已按 stage 分组可视化。

### Phase 1 — 运行闭环（Prefect 风格）· ✅ 已完成

- ✅ **运行历史（Runs）**：`internal/runlog` 结构化索引（`output/runs/<id>.json`）+ `GET /api/runs` / `GET /api/runs/log?id=` + 前端 Runs 列表。
- ✅ **运行时间线（Timeline）**：每任务一条横条（起止 / 耗时 / 状态色），按 stage 分组、上下错开。
- ✅ **单次运行详情页**：元信息（时间 / 耗时 / 成功失败）+ 时间线 + 日志回看。
- 已知限制：① 只在 **Web UI** 跑任务时记录（headless CLI 不记录）；② 时间线在**运行结束后**才可看（记录是跑完落盘）；③ 时间线暂无"点击展开任务详情"（仅 tooltip）。

### Phase 2 — 稳健性 · 工作量低（按需，非优先）

- ~~失败重试~~（已确认不需要）。
- 错误结构化 + 可操作建议。
- （可选）运行前 dry-run 校验汇总。

### Phase 3 — 依赖 + 自动化 · 进行中

- ✅ **DEPENDS_ON（DAG）+ Graph 视图**：从"层"进到"边"，拓扑排序 + 环检测 + Graph tab。
- ✅ **参数矩阵/批量扫描**：Matrix 弹窗，笛卡尔积展开（固定替换规则：ID/OUTPUT_DIR/魔法参数）。
- ⏳ **定时/周期运行**：cron 调度 + 句子式 UI（hermes 思路："每天 09:00 / 每周一 08:00"），服务端常驻按点触发。

### Phase 4 — 治理 + 精算领域化 · 进行中

- ✅ **运行可追溯（provenance）最小版**：runlog 记录 operator / appPath / 魔法参数，详情页展示"by <operator>"。
- ⏳ **模型注册表（model registry）**：为每个模型定义标准输入/输出/参数，新建任务自动填字段。
- ⏳ **输出 diff / 对比**：两次运行结果对比（对接 replicating-spreadsheet 方向）。

## 优先级与依赖

- 已完成：**Phase 0（部分）+ Phase 1 + Phase 3.1/3.3 + Phase 4.1（provenance 最小版）**。
- 下一步：**Phase 3.2（定时运行）** 或 **Phase 4.2/4.3（模型注册表 / 输出 diff）**。
- Phase 4 的 provenance 数据基础（Phase 1 已具备）已扩展 operator/appPath/params。
