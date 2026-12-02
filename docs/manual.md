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

3. 浏览器打开后，在页面上勾选/运行任务、看实时日志。没有任务表也能打开，页面会显示空状态引导——点 `📂 Load` 选一个 CSV，或点 `📄* New` 新建一个空任务表即可。

### 关闭与再次打开

- **关闭浏览器不等于退出程序**：后台服务和正在运行的任务会继续执行。
- 再次运行同一路径的 exe、使用相同输入/输出目录和监听地址时，会打开已有服务页面，新进程立即退出，不会重新加载任务表或覆盖已有工作区。`-no-browser` 时只确认已有服务，不打开页面。
- 真正退出请点击页面右上角 **Exit program** 并确认。运行任务时该按钮不可用，需先点击 **Stop**，等任务完全停止后再退出。退出会通知所有已打开的页面，并释放端口和 EXE 文件占用。
- 启动时会检查指定端口及其后最多 20 个端口，优先复用相同 EXE、输入/输出目录的已有实例；即使较低端口后来空闲，也不会忽略较高端口的已有实例。未找到匹配实例时使用最低可用端口，不同工作区可并行运行；范围内没有可用端口时会报错，可通过 `-addr` 换一个范围。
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
| `-output-dir` | `.work` | 输出目录（日志 `.work/YYYYMMDD/`、`.work/workspace.json`） |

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
| `CONFIG_FILE` / `INPUT_FILE` / `OUTPUT_FILE` |  | 作为对应 flag 传入 |

示例：

```csv
ENABLED,STAGE,ID,TASK_NAME,DEPENDS_ON,APP_PATH,CONFIG_DIR,INPUT_DIR,DATA_DIR,OUTPUT_DIR,魔法参数,CONFIG_FILE,INPUT_FILE,OUTPUT_FILE
true,0,T01,ALM 模型,,C:\app\modelALM.exe,C:\cfg\alm,C:\in,,C:\out\v1,,,,
false,1,T02,EV 模型,T01,C:\app\modelValuationEV.exe,,,,C:\out\ev1,,,,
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

- **顶部标签**：**Tasks**（任务表）/ **Log**（实时日志）/ **History**（运行历史）。
- **任务表管理**（Tasks 页顶部卡片）：
  - 下拉 = **最近使用**的任务表，按最近打开排序；自动剔除已删除的文件，最多保留 20 条。悬停可看完整路径。
  - `📂 Load`：浏览选择一个 CSV 并载入。
  - `📄* New`：先输入任务表名称，再在当前配置的输入目录（默认 `input/`）下创建只含表头的 CSV。名称可含中文和空格，未带 `.csv` 时自动补齐；取消不创建文件，空名称或非法文件名会提示错误，同名文件不会覆盖。
  - `⟳ Reload`：重新从磁盘读取当前任务表（CSV 在外部改过时用）。
  - `🗑 Remove`：把任务表从最近列表移除（**不删文件**）。
  - `↶ Undo`：撤销上一步任务表操作——切回上一个表，或把 Remove 掉的条目加回来。
  - 没有任务表时显示空状态引导（不再报错）。
  - 启动加载顺序：**上次活动的任务表 → `input/tasklist.csv` → `input/` 里唯一的 CSV → 空**；`input/` 只有一个 CSV 时会自动加载。
  - 当前 CSV 在外部被修改后约 2 秒自动重载，包括启动后首次轮询之前的修改；运行中暂缓，空闲后再加载。重载失败会在状态栏提示并保留上次成功加载的任务，文件修复后自动重试。
- **视图切换**：Task queue 卡片上方的 `List | Graph` 标签页。
  - **List**：表格视图——启用勾选、Stage、ID、名称、依赖、应用、状态、耗时；行内 `▶` 单跑、`■` 单停、`🗑` 删除。列宽按表头和实际内容自动收缩、展开，不强制铺满窗口；任务名、应用、ID 和依赖的长文本设有显示上限，超长部分省略，悬停可查看完整内容；窄屏可横向滚动。
  - **Graph**：把 `DEPENDS_ON` 画成箭头图（左→右），按拓扑层级着色；依赖成环会报错。
- **任务队列**：`↶ Undo`（撤销一次任务编辑：新增/编辑/删除/矩阵展开）、`⊞ Matrix` 批量展开、`＋ Add Task` 新增。
- **详情/编辑面板**：点击表格行或图节点，下方展开**始终可编辑**的详情面板（无弹窗）：
  - `Identity`：Enabled / Stage / ID / Task Name / Depends On / 魔法参数。
  - `Paths`：App Path 单行；`Dirs`（Config/Input/Data/Output）；`Files`（Config/Input/Output）。
  - 改动后点 `Save` 写回 CSV；草稿任务（Add Task）用 `Add task` 追加 / `Cancel` 放弃。
  - 运行期间面板只读，禁止保存；切换任务表会关闭旧详情，Undo 或重载会同步表单内容。旧页面未完成的校验、浏览或保存不会写入新任务表。
  - 路径自动校验（不存在/类型不符标红），支持 Windows 原生浏览对话框。
- **Matrix 批量展开**：点 `⊞ Matrix`，选一个基础任务，加若干维度（如 `场景` = Base,Bull,Bear、`产品` = A,B,C），一键展开成所有组合的任务（自动填 ID、输出目录、魔法参数）。

```mermaid
flowchart LR
    S["场景<br/>Base / Bull / Bear"] --> X{笛卡尔积}
    P["产品<br/>A / B / C"] --> X
    X --> G["生成任务<br/>T01_Base_A · T01_Base_B · T01_Base_C · ..."]
```

- **运行栏**：`▶ Run` 运行所有启用任务，`Parallel jobs` 设置并发数，`Stop on failure` 开启失败即停，`■ Stop` 停止整个运行；执行期间禁止修改任务和切换任务表。运行中标题栏会显示"● N running · M queued"。
- **单独停止任务**：运行中，任务行 Actions 列的 `■` 只停止这一个任务，其它任务继续。**Running** 的立即终止进程树并记为 `stopped`；**Waiting**（还没排到）的立刻标记为 `skipped`，并在轮到时跳过不执行。即使启用 **Stop on failure**，手动单停也不触发全局停止；真正的执行失败和超时仍会触发。
- **History 运行历史**：每次 Web UI 跑完会记一条历史（时间、任务表名、N tasks · M failed、耗时）；点开看**横向时间线**（按 stage 分组、每任务一条横条、颜色表状态）+ 该次日志回看。
- **日志面板**：深色日志区实时滚动，错误行红色高亮，事件行蓝色；支持仅看错误、自动滚动、复制和清空。
- **底部状态栏**：warning / error 提示显示在页面底部，不再挤占内容区。
- **Browse 浏览**：使用 Windows 原生资源管理器样式的文件/目录选择器。字段为空时从 orchestrator.exe 所在目录打开；已有目录值时定位到该目录，已有文件值时定位到文件所在目录并预填文件名。相对路径以 orchestrator.exe 所在目录为基准；路径尚不存在时定位到最近的已存在父目录。取消不改变原值。

## 7. 并发与失败策略

- `jobs`（或 UI 的 jobs 输入）> 1 时并行跑，上限建议 ≤ CPU 核数。
- **fail-fast** 勾选后，任一任务失败即取消整个 run：未启动的标记 `skipped`，在跑的被取消标记 `stopped`。
- 注意：并发时两个任务若共用同一 `OUTPUT_DIR`/`OUTPUT_FILE` 会互相覆盖，请为并行任务分配不同输出目录。

## 8. 日志与运行历史

- `.work/` 是 **orchestrator 自己的运行数据目录**（隐藏目录）：`workspace.json`（任务表状态）、`runs/`（运行历史）、`YYYYMMDD/`（日志）。它**不是**模型输出目录——模型产物写在各任务 CSV 的 `OUTPUT_DIR` 里。
- 每次运行在 `.work/YYYYMMDD/<任务表名>_HHMMSSmmm.log` 生成一个日志文件（只在真正开始跑时才创建）。
- 日志文件与 Web 界面内容一致；headless 模式下 stdout 与日志文件同时输出。
- Web UI 每次运行还会在 `.work/runs/` 留一条结构化运行记录（时间、状态、耗时、操作人、每任务起止），用于页面里的 **History** 历史回看；headless 跑批不生成这条记录。
- 升级到 `.work` 后的首次启动会自动把旧的 `output/` 目录整体重命名为 `.work/`（保留任务表列表、历史与日志）；显式传 `-output-dir` 时以参数为准。
- 旧历史中指向 `output/` 的日志绝对路径会兼容映射到迁移后的 `.work/`；新历史使用运行目录内的相对日志路径保存，移动运行数据目录后仍可回看。

## 9. 常见问题

| 现象 | 处理 |
|------|------|
| 双击没反应 / 打开的是 IE11 | 目标机需装 Chrome；程序会优先用 Chrome 打开。无 Chrome 时用 `-no-browser` + 手动浏览器，或用 `orchestrator-cli.exe -headless` 跑批 |
| 提示 `invalid task: task "T01": app not found` | `APP_PATH` 路径不存在或拼写错误 |
| 任务一直"running" | 程序可能卡死；加 `-timeout` 限制，或 `⏹ Stop` |
| `魔法参数` 里带空格的路径被拆开 | 用双引号包裹，如 `-path "C:\My Data\a.csv"` |
| 并发任务输出互相覆盖 | 给每个任务分配不同的 `OUTPUT_DIR` |
