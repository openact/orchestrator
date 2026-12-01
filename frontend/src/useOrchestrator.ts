import { ref } from 'vue'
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

  function pushLog(id: string, text: string, level: LogLine['level']) {
    logs.value.push({ id, text, level })
    if (logs.value.length > MAX_LOG) {
      logs.value.splice(0, logs.value.length - MAX_LOG)
    }
  }

  async function refresh() {
    try {
      const [t, l, s] = await Promise.all([api.tasks(), api.lists(), api.state()])
      tasks.value = t
      lists.value = l.lists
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

  async function shutdown() {
    if (running.value || exiting.value || exited.value) return
    if (!window.confirm('Exit Orchestrator? This stops the background service for all open tabs.')) return
    exiting.value = true
    try {
      await api.shutdown()
      exited.value = true
    } catch (e) {
      notice.value = (e as Error).message
    } finally {
      exiting.value = false
    }
  }

  async function activate(path: string) {
    if (!path) return
    try {
      await api.activate(path)
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function remove(path: string) {
    if (!path) return
    try {
      await api.remove(path)
      await refresh()
    } catch (e) {
      notice.value = (e as Error).message
    }
  }

  async function save() {
    try {
      await api.saveTasks(tasks.value)
    } catch (e) {
      notice.value = 'save failed: ' + (e as Error).message
    }
  }

  function addTask(task: Task) {
    tasks.value.push(task)
    void save()
  }
  function addTasks(newTasks: Task[]) {
    tasks.value.push(...newTasks)
    void save()
  }
  function updateTask(index: number, task: Task) {
    tasks.value[index] = task
    void save()
  }
  function removeTask(index: number) {
    tasks.value.splice(index, 1)
    void save()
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
    refresh, run, stop, shutdown, activate, remove, save, addTask, addTasks, updateTask, removeTask, clearLogs, onEvent,
    loadRuns, openRun, closeRun,
  }
}
