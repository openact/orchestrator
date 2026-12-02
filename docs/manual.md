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

### 关闭与再次打开

- **关闭浏览器不等于退出程序**：后台服务和正在运行的任务会继续执行。
- 再次运行同一路径的 exe、使用相同输入/输出目录和监听地址时，会打开已有服务页面，新进程立即退出，不会重新加载任务表或覆盖已有工作区。`-no-browser` 时只确认已有服务，不打开页面。
- 真正退出请点击页面右上角 **Exit program** 并确认。运行任务时该按钮不可用，需先点击 **Stop**，等任务完全停止后再退出。退出会通知所有已打开的页面，并释放端口和 EXE 文件占用。
- 如果端口属于其他程序、不同工作区或不支持实例识别的旧版，启动会报错；请退出原程序或通过 `-addr` 换一个端口。
- Windows 下，运行中的旧 EXE 若被重新编译替换，可能留下被占用的 `orchestrator.exe~`。应先退出旧进程，再删除备份或重新构建，不要在程序运行时覆盖 EXE。首次从旧版升级时，没有 **Exit program** 按钮，需要在任务管理器结束旧进程一次（先确认任务已停止）。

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
| `STAGE` |  | 阶段号（整数）；越小越先执行，同阶段并发，上一阶段全部结束后才开始下一阶段；空 = `0` |
| `ID` | ✅ | 唯一标识，如 `T01` |
| `TASK_NAME` | ✅ | 界面显示的名称 |
| `DEPENDS_ON` |  | 依赖的任务 ID（`;` 分隔，如 `T01;T02`）；该任务会等这些任务跑完才跑；留空 = 按 STAGE 顺序 |
| `APP_PATH` | ✅ | 可执行文件完整路径 |
| `OUTPUT_DIR` |  | 作为 `-output-dir <值>` 传入程序；可留空，留空则不传该 flag |
| `魔法参数` |  | 额外命令行参数（支持带空格的引号，如 `-flag "a b"`） |
| `CONFIG_DIR` / `INPUT_DIR` / `DATA_DIR` |  | 作为 `-config-dir` / `-input-dir` / `-data-dir` 传入 |
| `CONFIG_FILE` / `INPUT_FILE` / `OUTPUT_FILE` / `TASK_FILE` |  | 作为对应 flag 传入 |

示例：

```csv
ENABLED,STAGE,ID,TASK_NAME,DEPENDS_ON,APP_PATH,CONFIG_DIR,INPUT_DIR,DATA_DIR,OUTPUT_DIR,魔法参数,CONFIG_FILE,INPUT_FILE,OUTPUT_FILE,TASK_FILE
true,0,T01,ALM 模型,,C:\app\modelALM.exe,C:\cfg\alm,C:\in,,C:\out\v1,,,,,
false,1,T02,EV 模型,T01,C:\app\modelValuationEV.exe,,,,C:\out\ev1,,,,,
```

> 字段 flag 会追加在 `魔法参数` 之后；`魔法参数` 用双引号包裹带空格的值。

### 依赖关系（DEPENDS_ON）

`STAGE` 表示"分层"（一层全跑完才进下一层）。如果要更细的控制——某个任务**只等特定任务**、不等整层——就用 `DEPENDS_ON` 列出它依赖的任务 ID（`;` 分隔）：

```mermaid
flowchart LR
    EF[extract_fac] --> RP[run_prophet]
    PA[prep_assume] --> RP
    PA --> RA[run_alm]
    RP --> BR[build_report]
    RA --> BR
```

- `run_prophet` 依赖 `extract_fac` 和 `prep_assume`；
- `run_alm` 只依赖 `prep_assume`（不等 `extract_fac`）；
- `build_report` 依赖 `run_prophet` 和 `run_alm`。

页面的 **Workflow** 标签页会把这张依赖图画出来；依赖成环（A 依赖 B、B 又依赖 A）会直接报错不运行。

## 6. Web UI

- **顶部标签**：**Tasks**（任务表）/ **Workflow**（工作流）/ **History**（运行历史）三个标签切换。
- **Task List 下拉**：切换/移除任务表（自动扫描 `input/*.csv` 并登记）；下方显示完整 CSV 路径，同名文件可按路径区分。
- **概览**：显示任务总数、启用数、本次已完成数和失败数。
- **任务表**：启用勾选、阶段（Stage）、ID、名称、应用、状态、耗时；`＋ Add Task` 新增、`⊞ Matrix` 批量展开、行内 `✎` 编辑、`✕` 删除、`▶` 单跑（改动即时保存回 CSV）。阶段号在编辑弹窗中设置；应用名和路径分行显示，长路径截断，悬停查看完整内容；表格独立滚动。
- **Matrix 批量展开**：点 `⊞ Matrix`，选一个基础任务，加若干维度（如 `场景` = Base,Bull,Bear、`产品` = A,B,C），一键展开成所有组合的任务（自动填 ID、输出目录、魔法参数）。

```mermaid
flowchart LR
    S["场景<br/>Base / Bull / Bear"] --> X{笛卡尔积}
    P["产品<br/>A / B / C"] --> X
    X --> G["生成任务<br/>T01_Base_A · T01_Base_B · T01_Base_C · ..."]
```

- **Workflow 工作流**：把任务的 `DEPENDS_ON` 画成箭头图（左→右），一眼看清先后依赖；依赖成环会报错。
- **History 运行历史**：每次 Web UI 跑完会记一条历史（时间、任务表名、N tasks · M failed、耗时、操作人）；点开看**横向时间线**（按 stage 分组、每任务一条横条、颜色表状态）+ 该次日志回看。
- **运行栏**：`▶ Run enabled` 运行所有启用任务，`Parallel jobs` 设置并发数，`Stop on failure` 开启失败即停，`■ Stop` 停止运行；执行期间禁止修改任务和切换任务表。运行中标题栏会显示"● N running · M queued"。
- **日志面板**：深色日志区实时滚动，错误行红色高亮，事件行蓝色；支持仅看错误、自动滚动、复制和清空。桌面窗口可拖动任务表与日志间的分隔条调节高度，也可聚焦分隔条后按上下方向键调整；窄屏或低高度窗口使用上下滚动布局。
- **编辑弹窗**：依次显示 Config Dir、Input Dir、Data Dir、Output Dir，再显示魔法参数、Depends On；目录字段直接可见，可选文件字段放在 `Advanced files` 中。必填校验、路径自动校验（不存在/类型不符标红）、文件浏览和 Esc 关闭均可用。
- **Browse 浏览**：使用 Windows 原生资源管理器样式的文件/目录选择器。字段为空时从 orchestrator.exe 所在目录打开；已有目录值时定位到该目录，已有文件值时定位到文件所在目录并预填文件名。相对路径以 orchestrator.exe 所在目录为基准；路径尚不存在时定位到最近的已存在父目录。取消不改变原值。

## 7. 并发与失败策略

- `jobs`（或 UI 的 jobs 输入）> 1 时并行跑，上限建议 ≤ CPU 核数。
- **fail-fast** 勾选后，任一任务失败即取消整个 run：未启动的标记 `skipped`，在跑的被取消标记 `stopped`。
- 注意：并发时两个任务若共用同一 `OUTPUT_DIR`/`OUTPUT_FILE` 会互相覆盖，请为并行任务分配不同输出目录。

## 8. 日志与运行历史

- 每次运行在 `output/YYYYMMDD/<任务表名>_HHMMSSmmm.log` 生成一个日志文件（只在真正开始跑时才创建）。
- 日志文件与 Web 界面内容一致；headless 模式下 stdout 与日志文件同时输出。
- Web UI 每次运行还会在 `output/runs/` 留一条结构化运行记录（时间、状态、耗时、操作人、每任务起止），用于页面里的 **History** 历史回看；headless 跑批不生成这条记录。

## 9. 常见问题

| 现象 | 处理 |
|------|------|
| 双击没反应 / 打开的是 IE11 | 目标机需装 Chrome；程序会优先用 Chrome 打开。无 Chrome 时用 `-no-browser` + 手动浏览器，或用 `orchestrator-cli.exe -headless` 跑批 |
| 提示 `invalid task: task "T01": app not found` | `APP_PATH` 路径不存在或拼写错误 |
| 任务一直"running" | 程序可能卡死；加 `-timeout` 限制，或 `⏹ Stop` |
| `魔法参数` 里带空格的路径被拆开 | 用双引号包裹，如 `-path "C:\My Data\a.csv"` |
| 并发任务输出互相覆盖 | 给每个任务分配不同的 `OUTPUT_DIR` |
