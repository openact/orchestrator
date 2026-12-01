# orchestrator 用户手册（manual）

面向使用者：如何准备任务表、如何运行、如何看日志。

## 1. 是什么

`orchestrator` 按任务表（CSV）里的配置，顺序或并发地调用你的一批命令行程序（模型 exe），把它们的输出实时显示在网页上并写进日志文件。适合"跑批托管"：配置好任务 → 一键运行 → 跑完看结果。

## 2. 快速开始

使用者拿到的是**编译好的 `orchestrator.exe`**——无需自己编译，也无需安装任何运行时，直接运行即可。

1. 把 `orchestrator.exe` 放到任意目录，准备任务表 `input/tasklist.csv`（格式见 §4）。
2. 双击或运行 `orchestrator.exe`，自动打开网页界面：

```powershell
.\orchestrator.exe
```

3. 浏览器打开后，在页面上勾选/运行任务、看实时日志。没有任务表也能打开，页面会提示错误；把 `tasklist.csv` 放进 `input/` 后重启即可。

无浏览器环境跑批（headless，用 CLI 版）：

```powershell
.\orchestrator-cli.exe -headless
```

> **两个 exe**：`orchestrator.exe` 是 GUI 版（双击打开网页、无黑框）；`orchestrator-cli.exe` 是命令行版（`-headless` 跑批输出到控制台）。

> **运行环境**：Windows（含 Server 2019）。Web UI 需要已装 Chrome；headless 跑批不需要浏览器。exe 为自包含，不依赖 VC++ / Node / WebView2 等任何运行时，拷过去就能用。

## 3. 两种运行模式

| 模式 | 命令 | 说明 |
|------|------|------|
| Web UI | `orchestrator.exe`（默认） | 双击即打开浏览器，地址 `127.0.0.1:8765`，无控制台窗口 |
| headless | `orchestrator-cli.exe -headless` | 命令行一次性跑完所有启用任务，打印结果后退出，适合脚本/CI/定时任务 |

## 4. 命令行参数

| 参数 | 默认 | 说明 |
|------|------|------|
| `-headless` | 关 | 跑批模式（不打开网页，跑完退出） |
| `-addr` | `127.0.0.1:8765` | Web 监听地址 |
| `-no-browser` | 关 | 不自动打开浏览器 |
| `-run` | 空 | 只跑指定任务 ID（逗号分隔），空 = 全部启用 |
| `-tasklist` | 空 | 指定任务表 CSV 路径，空 = `<input-dir>/tasklist.csv` |
| `-jobs` | `1` | 并发任务数（1 = 顺序） |
| `-timeout` | `0` | 每任务超时（如 `30s`、`5m`），0 = 不限制 |
| `-version` | — | 打印版本号 |
| `-input-dir` | `input` | 输入目录（默认任务表所在地） |
| `-output-dir` | `output` | 输出目录（日志 `output/YYYYMMDD/`、`output/workspace.json`） |

示例：

```powershell
# 只跑 T01、T03
.\orchestrator-cli.exe -headless -run T01,T03

# 用别的任务表，4 路并发，每任务最多 10 分钟
.\orchestrator-cli.exe -headless -tasklist C:\tasks\batch2.csv -jobs 4 -timeout 10m
```

## 5. 任务表 CSV 格式

首行为表头，每行一个任务。

| 列 | 必填 | 说明 |
|----|------|------|
| `ENABLED` | ✅ | `true` / `false`，是否参与"全部运行" |
| `ID` | ✅ | 唯一标识，如 `T01` |
| `TASK_NAME` | ✅ | 界面显示的名称 |
| `APP_PATH` | ✅ | 可执行文件完整路径 |
| `OUTPUT_DIR` | ✅ | 作为 `-output-dir <值>` 传入程序 |
| `DESCRIPTION` |  | 备注 |
| `EXTRA_ARGS` |  | 额外命令行参数（支持带空格的引号，如 `-flag "a b"`） |
| `CONFIG_DIR` / `INPUT_DIR` / `DATA_DIR` |  | 作为 `-config-dir` / `-input-dir` / `-data-dir` 传入 |
| `CONFIG_FILE` / `INPUT_FILE` / `OUTPUT_FILE` / `TASK_FILE` |  | 作为对应 flag 传入 |

示例：

```csv
ENABLED,ID,TASK_NAME,DESCRIPTION,APP_PATH,CONFIG_DIR,INPUT_DIR,DATA_DIR,OUTPUT_DIR,CONFIG_FILE,INPUT_FILE,OUTPUT_FILE,TASK_FILE,EXTRA_ARGS
true,T01,ALM 模型,某产品估值,C:\app\modelALM.exe,C:\cfg\alm,C:\in,,,,C:\out\v1,,,,,
false,T02,EV 模型,,C:\app\modelValuationEV.exe,,,,,C:\out\ev1,,,,,
```

> 字段 flag 会追加在 `EXTRA_ARGS` 之后；`EXTRA_ARGS` 用双引号包裹带空格的值。

## 6. Web UI

- **Task List 下拉**：切换/移除任务表（自动扫描 `input/*.csv` 并登记）。
- **任务表**：勾选状态、ID、名称、App、状态、耗时；`＋ Add Task` 新增，行内 `✎` 编辑、`✕` 删除（改动即时保存回 CSV）。
- **运行栏**：`▶ Run`（可设 jobs 并发数、fail-fast 失败即停）、`⏹ Stop`、进度。
- **日志面板**：实时滚动，错误行红色高亮，事件行蓝色；顶部有日志文件路径提示。

## 7. 并发与失败策略

- `jobs`（或 UI 的 jobs 输入）> 1 时并行跑，上限建议 ≤ CPU 核数。
- **fail-fast** 勾选后，任一任务失败即取消整个 run：未启动的标记 `skipped`，在跑的被取消标记 `stopped`。
- 注意：并发时两个任务若共用同一 `OUTPUT_DIR`/`OUTPUT_FILE` 会互相覆盖，请为并行任务分配不同输出目录。

## 8. 日志

- 每次运行在 `output/YYYYMMDD/<任务表名>_HHMMSSmmm.log` 生成一个日志文件（只在真正开始跑时才创建）。
- 日志文件与 Web 界面内容一致；headless 模式下 stdout 与日志文件同时输出。

## 9. 常见问题

| 现象 | 处理 |
|------|------|
| 双击没反应 / 打开的是 IE11 | 目标机需装 Chrome；程序会优先用 Chrome 打开。无 Chrome 时用 `-no-browser` + 手动浏览器，或用 `orchestrator-cli.exe -headless` 跑批 |
| 提示 `invalid task: task "T01": app not found` | `APP_PATH` 路径不存在或拼写错误 |
| 任务一直"running" | 程序可能卡死；加 `-timeout` 限制，或 `⏹ Stop` |
| `EXTRA_ARGS` 里带空格的路径被拆开 | 用双引号包裹，如 `-path "C:\My Data\a.csv"` |
| 并发任务输出互相覆盖 | 给每个任务分配不同的 `OUTPUT_DIR` |
