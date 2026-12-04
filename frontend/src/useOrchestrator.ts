import { computed, ref } from 'vue'
import type { Task, TasklistEntry, ServerEvent, LogLine, RunRecord } from './types'
import { api } from './api'

const MAX_LOG = 5000

export function useOrchestrator() {
  const tasks = ref<Task[]>([])
  const lists = ref<TasklistEntry[]>([])
  const activeList = ref('')
  const running = ref(false)
  const statuses = ref<Record<string, string>>({})
  const durations = ref<Record<string, string>>({})
  const logs = ref<LogLine[]>([])
  const progress = ref('')
  const notice = ref('')
  const loadError = ref('')
  const exiting = ref(false)
  const exited = ref(false)
  const runs = ref<RunRecord[]>([])
  const viewingRun = ref<RunRecord | null>(null)
  const runLogText = ref('')
  type ListOp =
    | { kind: 'switch'; from: string; to: string }
    | { kind: 'remove'; path: string; wasActive: boolean }
  const undoStack = ref<ListOp[]>([])
  const redoStack = ref<ListOp[]>([])
  const canUndo = computed(() => undoStack.value.length > 0)
  const canForward = computed(() => redoStack.value.length > 0)
  const taskUndoStack = ref<Task[][]>([])
  const taskRedoStack = ref<Task[][]>([])
  const canUndoTask = computed(() => taskUndoStack.value.length > 0)
  const canForwardTask = computed(() => taskRedoStack.value.length > 0)

  function pushLog(id: string, text: string, level: LogLine['level']) {
    logs.value.push({ id, text, level })
    if (logs.value.length > MAX_LOG) {
      logs.value.splice(0, logs.value.length - MAX_LOG)
    }
  }

  async function refresh() {
    try {
      const [t, l, s] = await Promise.all([api.tasks(), api.lists(), api.state()])
      tasks.value = Array.isArray(t) ? t : []
      lists.value = Array.isArray(l.lists) ? l.lists : []
      activeList.value = l.active
      loadError.value = s.error || ''
    } catch (e) {
      notice.value = 'load failed: ' + (e as Error).message
    }
  }

  async function run(parallelism: number, failFast: boolean, ids?: string[]) {
    if (running.value) return
    logs.value = []
    statuses.value = {}
    durations.value = {}
    try {
      await api.run(parallelism, failFast, ids)
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function stop() {
    try {
      await api.stop()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function stopOne(id: string) {
    try {
      await api.stopTask(id)
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function shutdown() {
    if (running.value || exiting.value || exited.value) return
    if (!window.confirm('Exit Orchestrator? This stops the background service for all open tabs.')) return
    exiting.value = true
    try {
      await api.shutdown()
      exited.value = true
    } catch (e) {
      const msg = (e as Error).message || ''
      // A network error means the server already stopped; a message from a
      // real refusal (running tasks / forbidden) should stay visible instead.
      if (/fetch|network|load failed/i.test(msg)) {
        exited.value = true
      } else {
        notice.value = msg
      }
    } finally {
      exiting.value = false
    }
  }

  async function activate(path: string) {
    if (!path) return
    const prev = activeList.value
    notice.value = ''
    taskUndoStack.value = []
    taskRedoStack.value = []
    try {
      await api.activate(path)
      if (prev && prev !== path) {
        undoStack.value.push({ kind: 'switch', from: prev, to: path })
        redoStack.value = []
      }
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function remove(path: string) {
    if (!path) return
    const wasActive = activeList.value === path
    notice.value = ''
    taskUndoStack.value = []
    taskRedoStack.value = []
    try {
      await api.remove(path)
      undoStack.value.push({ kind: 'remove', path, wasActive })
      redoStack.value = []
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function reload() {
    notice.value = ''
    taskUndoStack.value = []
    taskRedoStack.value = []
    try {
      await api.reloadList()
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function newList() {
    if (running.value || exiting.value || exited.value) return
    const entered = window.prompt('New task list name (.csv is optional):', '')
    if (entered === null) return
    const name = entered.trim()
    if (!name) {
      notice.value = 'Task list name is required.'
      return
    }
    const prev = activeList.value
    notice.value = ''
    try {
      await api.newList(name)
      taskUndoStack.value = []
      taskRedoStack.value = []
      await refresh()
      const to = activeList.value
      if (prev && to && prev !== to) {
        undoStack.value.push({ kind: 'switch', from: prev, to })
        redoStack.value = []
      }
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function save() {
    try {
      await api.saveTasks(tasks.value, activeList.value)
    } catch (e) {
      notice.value = 'save failed: ' + (e as Error).message
    }
  }

  function snapshotTasks() {
    taskUndoStack.value.push(tasks.value.map((t) => ({ ...t })))
    if (taskUndoStack.value.length > 30) taskUndoStack.value.shift()
    taskRedoStack.value = []
  }

  function addTask(task: Task) {
    snapshotTasks()
    tasks.value.push({ ...task, source: activeList.value })
    void save()
  }
  function addTasks(newTasks: Task[]) {
    snapshotTasks()
    tasks.value.push(...newTasks.map((task) => ({ ...task, source: activeList.value })))
    void save()
  }
  function updateTask(index: number, task: Task) {
    snapshotTasks()
    tasks.value[index] = task
    void save()
  }
  function removeTask(index: number) {
    snapshotTasks()
    tasks.value.splice(index, 1)
    void save()
  }

  // Undo the last in-list task change (add / edit / delete / matrix expand).
  function undoTask() {
    const prev = taskUndoStack.value.pop()
    if (!prev) return
    taskRedoStack.value.push(tasks.value.map((t) => ({ ...t })))
    tasks.value = prev
    void save()
  }

  function forwardTask() {
    const next = taskRedoStack.value.pop()
    if (!next) return
    taskUndoStack.value.push(tasks.value.map((t) => ({ ...t })))
    tasks.value = next
    void save()
  }

  // Undo/forward over tasklist operations (switch or remove-from-recent).
  async function undo() {
    const op = undoStack.value.pop()
    if (!op) return
    notice.value = ''
    taskUndoStack.value = []
    taskRedoStack.value = []
    try {
      if (op.kind === 'switch') {
        await api.activate(op.from)
      } else if (op.wasActive) {
        await api.activate(op.path)
      } else {
        await api.readdList(op.path)
      }
      redoStack.value.push(op)
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function forward() {
    const op = redoStack.value.pop()
    if (!op) return
    notice.value = ''
    taskUndoStack.value = []
    taskRedoStack.value = []
    try {
      if (op.kind === 'switch') {
        await api.activate(op.to)
      } else {
        await api.remove(op.path)
      }
      undoStack.value.push(op)
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  function clearLogs() {
    logs.value = []
  }

  async function loadRuns() {
    try {
      runs.value = await api.runs()
    } catch (e) {
      notice.value = 'load runs failed: ' + (e as Error).message
    }
  }

  async function deleteRun(id: string) {
    try {
      await api.runDelete(id)
      await loadRuns()
    } catch (e) {
      notice.value = 'delete run failed: ' + (e as Error).message
    }
  }

  async function openRun(rec: RunRecord) {
    viewingRun.value = rec
    runLogText.value = ''
    try {
      runLogText.value = await api.runLog(rec.id)
    } catch (e) {
      runLogText.value = 'log unavailable: ' + (e as Error).message
    }
  }

  function closeRun() {
    viewingRun.value = null
    runLogText.value = ''
  }

  function onEvent(ev: ServerEvent) {
    const d = ev.data ?? {}
    switch (ev.type) {
      case 'snapshot':
        running.value = !!d.running
        break
      case 'start':
        running.value = true
        progress.value = `0 / ${d.total}`
        break
      case 'progress':
        progress.value = `${d.current} / ${d.total}`
        break
      case 'taskStatus': {
        const id = d.id
        statuses.value[id] = d.status
        if (d.duration) durations.value[id] = d.duration
        const name = tasks.value.find((t) => t.id === id)?.task_name
        const label = name ? `${id} (${name})` : id
        if (d.status === 'running') pushLog(id, `▶ ${label}`, 'event')
        else if (d.status === 'done') pushLog(id, `✅ ${label} done${d.duration ? ' (' + d.duration + ')' : ''}`, 'event')
        else if (d.status === 'failed') pushLog(id, `❌ ${label} failed: ${d.error || ''}`, 'error')
        else if (d.status === 'stopped') pushLog(id, `⏹ ${label} stopped`, 'event')
        else if (d.status === 'skipped') pushLog(id, `⏭ ${label} skipped`, 'event')
        break
      }
      case 'log':
        pushLog(d.id, d.text ?? '', /(error|failed|panic|fatal)/i.test(d.text ?? '') ? 'error' : 'info')
        break
      case 'logfile':
        pushLog('', '📝 log: ' + (d.path ?? ''), 'event')
        break
      case 'done':
        running.value = false
        progress.value = ''
        break
      case 'csvReloaded':
        void refresh()
        break
      case 'shutdown':
        exited.value = true
        break
    }
  }

  return {
    tasks, lists, activeList, running, statuses, durations, logs, progress, notice, loadError, exiting, exited,
    runs, viewingRun, runLogText,
    refresh, run, stop, stopOne, shutdown, activate, remove, reload, newList, save, addTask, addTasks, updateTask, removeTask, undo, forward, undoTask, forwardTask, canUndo, canForward, canUndoTask, canForwardTask, clearLogs, onEvent,
    loadRuns, openRun, closeRun, deleteRun,
  }
}
