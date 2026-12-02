# orchestrator 技术文档（tech）

面向维护者：架构、构建（编译）、发布（部署）与关键实现要点。

## 1. 概述

`orchestrator` 是一个轻量任务编排器：读取 CSV 任务表，顺序或并发地调用外部命令行程序（模型 exe），把输出实时流到 Web UI / 日志文件。目标平台为 Windows Server 2019，产物为**自包含单 exe**，运行时零依赖。

```mermaid
flowchart LR
    CSV[tasklist.csv] --> CORE[core<br/>parse / validate / BuildArgs]
    CORE --> RUNNER[runner<br/>RunDAG · RunStaged · RunAll]
    RUNNER --> EXE[(model exe)]
    EXE -- stdout/stderr --> EVENTS[events bus] --> WEB[web: REST + SSE] --> UI[Vue UI]
    EXE --> LOG[logfile 日志]
    RUNNER --> HIST[runlog 运行历史]
```

## 2. 目录结构

```
app/orchestrator/
├── build.ps1               一键构建（前端 + 后端）
├── cmd/orchestrator/main.go   入口：Web UI（默认）或 -headless（跑批）
├── frontend/               Vue3 + Vite + TypeScript（构建产物 → internal/web/static）
├── internal/
│   ├── core/               纯领域：Task / Tasklist / BuildArgs / CSV 读写（BOM + 原子写）
│   ├── runner/             进程生命周期 + 并发调度（Run / RunAll / RunStaged / RunDAG）
│   ├── events/             事件总线 + 环形缓冲回放
│   ├── logfile/            懒创建运行日志
│   ├── runlog/             运行历史记录（.work/runs/*.json，含 provenance）
│   ├── store/              任务表注册表（workspace.json）
│   └── web/                HTTP transport（REST + SSE）+ go:embed 静态资源
├── docs/                   技术文档（tech.md）与用户手册（manual.md）
└── go.mod / go.sum
```

分层原则：`core` 不 import `net/http` / `os/exec` / HTML；`runner` 负责进程、`store` 负责持久化、`events` 负责消息；`web` 与 `cmd` 只是薄适配层。

## 3. 技术栈

- 后端：Go（`go 1.26`+），依赖 `github.com/openact/kit`（CLI flags/路径解析）、`github.com/jszwec/csvutil`、`golang.org/x/sys/windows`（Job 对象）。
- 前端：Vue 3 + Vite + TypeScript，构建产物用 `go:embed` 打进 exe，运行时不需要 Node。
- 工作区：本仓库在 monorepo `C:\dev\openact\go.work` 内，`kit` 解析到本地源码。

## 4. 编译

### 4.1 前置

- Go 1.26+（`go version`）
- Node.js 18+ 与 npm（仅构建前端需要）

### 4.2 一键构建（推荐）

在项目根目录 `app/orchestrator/` 下运行（`build.ps1` 就位于该目录）：

```powershell
.\build.ps1
```

等价于：

```powershell
# 1) 前端：安装依赖并构建，产物写入 ../internal/web/static
cd frontend
npm install
npm run build
cd ..

# 2) 后端：注入版本号，编译单 exe
$version = (Get-Date -Format "yyyyMMdd")
go build -ldflags "-s -w -X main.version=$version" -o orchestrator.exe ./cmd/orchestrator
```

### 4.3 分步

- 只改后端：`go build ./cmd/orchestrator`
- 只改前端并热更新开发：`cd frontend; npm run dev`（Vite dev server，端口 34117，可配合后端代理）
- 版本号：`-X main.version=...` 注入到 `main.version`，用 `orchestrator.exe -version` 查看。

### 4.4 注意

- 前端产物 `internal/web/static/`（固定文件名 `assets/index.js` / `assets/index.css`）**已提交到仓库**，克隆后可直接 `go build` / `go test`，无需先装 npm。改前端后重跑 `build.ps1` 即可刷新它。
- `build.ps1` 使用 `npm install`（首次生成 `package-lock.json`）；CI 中可改用 `npm ci`。
- 构建前及前端构建后，脚本检查 GUI/CLI EXE 及各自的 `exe~` 是否可写。运行中的映像或其他文件锁会让构建提前失败，提示先退出程序；不会自动结束进程。各构建步骤失败时立即报错，并恢复原工作目录。

## 5. 发布 / 部署（发布模型）

### 5.1 产物形态

- `orchestrator.exe` 为**纯 Go 静态编译**（代码无 cgo），不依赖 VC++ 运行时、Node、WebView2 等任何运行时组件。
- 前端静态资源已 `go:embed` 进 exe，**无需额外分发 Web 文件**。
- 建议显式声明 `CGO_ENABLED=0` 以保证静态（当前代码天然无 cgo，显式声明更稳妥）：

```powershell
$env:CGO_ENABLED = "0"
go build -ldflags "-s -w -X main.version=$version" -o orchestrator.exe ./cmd/orchestrator
```

### 5.2 部署到 Windows Server 2019

1. 拷贝 `orchestrator.exe` 到目标机（任意目录）。
2. 准备输入目录：默认 `input/tasklist.csv`（可用 `-input-dir` 指定其它目录）。
3. 拷贝被调度的**模型 exe**（任务表里 `APP_PATH` 指向的程序）及其数据/配置目录到目标机。
4. 运行：
   - **Web UI（默认）**：`orchestrator.exe`（会启动浏览器；需目标机已装 Chrome）。
   - **无浏览器/批处理**：`orchestrator.exe -headless`。

目标机只需自带组件 + Chrome；headless 路径连浏览器都不需要。

### 5.3 关于浏览器（Server 2019）

Server 2019 默认浏览器可能是 IE11（跑不动 Vue SPA）。程序启动时 `openURL` 会**优先探测并启动 Chrome**（`ProgramFiles` / `ProgramFiles(x86)` / `LocalAppData` 下的 `Google\Chrome\Application\chrome.exe`），找不到才回退系统默认浏览器。若目标机无 Chrome，请用 headless 模式，或用 `-no-browser` 后手动在 Chrome 打开 `http://<addr>`。

### 5.4 GUI 无控制台变体（可选）

当前 `orchestrator.exe` 带控制台窗口（headless 输出需要）。若需要双击无黑框的 GUI 版本，可加 `-H windowsgui` 单独编译一个 GUI 变体；注意该变体看不到 headless 的 stdout，仅适合默认 Web UI 场景：

```powershell
go build -ldflags "-s -w -H windowsgui -X main.version=$version" -o orchestrator-gui.exe ./cmd/orchestrator
```

## 6. 关键实现要点

- **进程生命周期**（`internal/runner`）：`exec.Command` + `WaitDelay`（防止孙进程继承句柄导致 `Wait` 挂起）；取消/超时通过 `context`，`cancelProcess` 用 `taskkill /T /F` 杀整棵进程树（回退 `Process.Kill`）；Windows Job 对象 `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 保证本进程退出时清理子进程树。
- **并发**（`runner.RunAll`）：worker 池，`Options{Parallelism, FailFast, Timeout}`；`FailFast` 在首个失败时取消整个 run，手动取消（`context.Canceled`）不触发，超时（`context.DeadlineExceeded`）仍触发；DAG/stage 层间使用同一判断。结果按输入序返回；`Result.Skipped`（fail-fast 下未启动）与 `Result.Stopped`（被取消）区分。
- **分层调度**（`runner.RunStaged`）：按 `STAGE` 升序分组，同层内并发（复用 `RunAll`），一层全部结束才进下一层；`FailFast` 失败即取消共享上下文，更高层全部 `skipped`。`onStage` 回调在每层开始前触发，用于把该层任务从 `waiting` 转 `running`。空 `STAGE` 解码为 0（`core.Stage.UnmarshalText`）。
- **依赖调度**（`runner.RunDAG`）：任务可声明 `DEPENDS_ON`（`;` 分隔的任务 ID，见 `core.Task.DependsOnList`）。有 `DEPENDS_ON` 的任务只等这些任务；无 `DEPENDS_ON` 的按 stage 屏障（等所有更小 stage）。Kahn 拓扑排序 + 环检测，有环直接报错不执行；按 BFS 层（wave）逐层并发，复用 `runLevels`。`RunStaged` 也改为 `runLevels` 的薄封装。
- **运行历史 / provenance**（`internal/runlog`）：每次运行结束原子写一条 `.work/runs/<id>.json`，记录起止、每任务 status/start/end/耗时/error、`appPath`/`params`、`operator`（`USERNAME` 环境变量）、日志路径；目录内日志存储相对路径，读取时还原。兼容旧绝对路径：原文件不存在且属于同级旧 `output/` 时映射到 `.work/`，不改写目录外的绝对路径。`GET /api/runs` 列表、`GET /api/runs/log?id=` 回看日志。仅 Web UI 跑任务时记录（headless 不记）。
- **参数矩阵**（前端 `MatrixModal.vue`）：纯前端笛卡尔积展开——选基础任务 + 若干维度（名 + 逗号分隔值），按固定规则替换 `ID`/`OUTPUT_DIR`/`魔法参数` 生成一批任务，写回 `/api/tasks`。
- **事件总线**（`internal/events`）：带自增 `seq` + 环形缓冲回放；SSE 连接时先发 snapshot 再回放再 live，客户端可按 `seq` 去重。
- **多任务表**（`internal/store`）：注册表持久化到 `.work/workspace.json`（原子写）；启动扫描 `input/*.csv` 并 `Prune` 掉不存在的条目。`lists` 按 `openedAt` 排序（最近使用优先，上限 20 条，`Upsert` 保留最近时间），`active` 记录当前任务表。启动加载顺序：`active` → `input/tasklist.csv` → `input/` 中唯一的 CSV → 空（都没有时不报错，走空状态）。
- **任务表热重载**（`web.Server.watchLoop`）：`SetTasklist` 同时安装任务、活动路径、加载时的修改时间并清除旧错误；保存后立即加载落盘快照与时间戳，避免下一轮重复重载和广播。每 2 秒与该时间比较，不再用首次轮询时刻作为基线。轮询、保存、切表与开始运行使用同一状态锁，运行中不重载；失败保留旧任务、上报错误且不推进基线，后续轮询可重试。Reload / New / Readd 通过 `/api/lists/*` 暴露。
- **日志**（`internal/logfile`）：懒创建于 run 开始时，路径 `.work/YYYYMMDD/<tasklist>_HHMMSSmmm.log`，毫秒后缀防同秒碰撞。
- **任务身份**：`Task.Key()` = `SourceFile|ID` 复合键，跨任务表稳定。
- **原生浏览对话框**（`internal/web/os_windows.go`）：直接使用 Windows COM `IFileOpenDialog`，目录选择设置 `FOS_PICKFOLDERS`，不依赖 PowerShell/WinForms。COM 初始化、对话框调用及释放固定在同一 OS 线程；`SetFolder` 强制定位当前字段路径，空值和相对值以 exe 所在目录为基准。取消返回空路径，其余 HRESULT 错误通过 HTTP 和前端提示显示。
- **Web 生命周期**（`internal/web/serve.go`）：先检查指定端口起最多 21 个端口，保留最低空闲监听，并继续寻找较高端口的兼容实例；找到匹配时释放预留端口并复用，否则使用预留端口启动。端口 0 保持系统分配语义，范围不越过 65535。获取监听后才加载/保存工作区，防止第二次启动覆盖已有实例的任务表状态。通过 `/api/instance` 校验应用、协议、EXE 路径和输入/输出目录；探测超时为 1 秒，不使用代理、不跟随重定向。浏览器启动不等待浏览器进程退出。
- **任务编辑隔离**：详情按工作区/任务身份同步，任务数据变化时重置表单，未变化的刷新保留未保存编辑；组件卸载、任务切换或进入运行状态时，异步校验完成后不得提交旧表单。前端保存携带当前活动 `path`，后端在状态锁下检查路径与空闲状态，过期或运行中的写入返回 409。
- **显式退出**：`POST /api/shutdown` 在与启动任务相同的互斥锁下检查空闲状态，标记退出后拒绝新任务。退出通道让所有 SSE 返回 `shutdown` 事件并结束，`http.Server.Shutdown` 最多等待 5 秒；超时则关闭连接并返回错误。`Serve` 等待关闭完成后返回，主进程随之退出。前端收到退出事件或退出请求成功后停止 SSE 重连。关闭浏览器本身不触发退出。

## 7. HTTP API 速查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/tasks` | 当前任务表的所有任务 |
| POST | `/api/tasks?path=...` | 全量替换并保存到 CSV（body = Task[]）；path 用于防止过期保存，路径不匹配或运行中返回 409 |
| GET | `/api/state` | `{running}` |
| POST | `/api/run` | 运行（body：`ids`/`parallelism`/`failFast`/`timeoutSecs`） |
| POST | `/api/stop` | 停止当前 run |
| POST | `/api/shutdown` | 空闲时退出后台；运行中返回 409；需 `X-Orchestrator-Client: web`，有 Origin 时必须同源 |
| GET | `/api/instance` | 实例协议、EXE 路径和输入/输出目录；退出中返回 503 |
| GET | `/api/events` | SSE 事件流 |
| GET | `/api/lists` | `{active, lists}` |
| POST | `/api/lists/activate` | 加载并切换任务表（body：`{path}`） |
| POST | `/api/lists/reload` | 重新从磁盘读取当前任务表（运行中返回 409） |
| POST | `/api/lists/new` | UI 传 `{name}`，在输入目录创建命名 CSV，自动补 `.csv`；非法名称返回 400，重名返回 409，不覆盖文件。兼容旧 `{path}` 和空 body（默认名称自动加序号）；name/path 不可同时提供 |
| POST | `/api/lists/readd` | 把路径重新加入最近列表（撤销 Remove，body：`{path}`） |
| DELETE | `/api/lists/remove?path=` | 注销任务表（不删文件；若为当前表则同时清空队列） |
| GET | `/api/runs` | 运行历史列表（新→旧） |
| GET | `/api/runs/log?id=` | 某次运行的日志文本 |

SSE 事件类型：`snapshot`、`start`（含 `total`/`stages`）、`progress`、`taskStatus`（waiting/running/done/failed/stopped/skipped）、`log`、`logfile`、`done`、`csvReloaded`、`shutdown`。

## 8. 测试

```powershell
go test ./...          # 单元测试
go test -race ./...    # 含并发竞态检测
go vet ./...
```

前端编辑隔离回归测试：`cd frontend; npm test`；类型检查：`npx tsc --noEmit`。

测试覆盖：参数分词、任务校验、CSV 读写（含 BOM round-trip、STAGE 空值）、事件总线、日志路径、进程生命周期（含超时/杀树）、并发调度（含并行时序、fail-fast、超时、DAG 顺序/环/阶段回退）、运行历史（runlog round-trip + 端到端 run 记录）、注册表、HTTP handlers（tasks/lists/run/SSE/shutdown/runs）。
