<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import type { RunRecord, Task } from './types'
import { useOrchestrator } from './useOrchestrator'
import { useSSE } from './sse'
import TaskListSelector from './components/TaskListSelector.vue'
import TaskTable from './components/TaskTable.vue'
import LogPanel from './components/LogPanel.vue'
import TaskModal from './components/TaskModal.vue'
import RunList from './components/RunList.vue'
import RunDetail from './components/RunDetail.vue'
import GraphView from './components/GraphView.vue'
import MatrixModal from './components/MatrixModal.vue'
import { Play, Square, Plus, LayoutGrid, Power, ListTodo, Workflow, History } from 'lucide-vue-next'

const orch = useOrchestrator()
const { running, tasks, lists, activeList, statuses, durations, logs, progress, notice, loadError, exiting, exited, runs, viewingRun, runLogText, refresh, run, stop, shutdown, activate, remove, addTask, addTasks, updateTask, removeTask, clearLogs, onEvent, loadRuns, openRun, closeRun } = orch
const busy = computed(() => running.value || exiting.value || exited.value)

const parallelism = ref(1)
const failFast = ref(false)
const editing = ref<{ index: number; task: Task } | null>(null)
const matrixOpen = ref(false)
const enabledCount = computed(() => tasks.value.filter((task) => task.enabled).length)
const doneCount = computed(() => Object.values(statuses.value).filter((status) => status === 'done').length)
const failedCount = computed(() => Object.values(statuses.value).filter((status) => status === 'failed').length)
const workspace = ref<HTMLElement | null>(null)
const logSize = ref(38)
const resizing = ref(false)
const view = ref<'tasks' | 'runs' | 'run-detail' | 'graph'>('tasks')
const runningCount = computed(() => Object.values(statuses.value).filter((s) => s === 'running').length)
const waitingCount = computed(() => Object.values(statuses.value).filter((s) => s === 'waiting').length)

function resizeLogs(event: PointerEvent) {
  if (!resizing.value || !workspace.value) return
  const bounds = workspace.value.getBoundingClientRect()
  logSize.value = Math.max(20, Math.min(65, (bounds.bottom - event.clientY) / bounds.height * 100))
}

function startResize(event: PointerEvent) {
  if (event.button !== 0) return
  const handle = event.currentTarget as HTMLElement
  handle.setPointerCapture(event.pointerId)
  resizing.value = true
}

function resizeWithKeyboard(event: KeyboardEvent) {
  if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return
  event.preventDefault()
  logSize.value = Math.max(20, Math.min(65, logSize.value + (event.key === 'ArrowUp' ? 5 : -5)))
}

function emptyTask(): Task {
  return {
    enabled: true, id: '', task_name: '', app_path: '',
    config_dir: '', input_dir: '', data_dir: '', output_dir: '',
    config_file: '', input_file: '', output_file: '', task_file: '', extra_args: '', stage: 0, depends_on: '', source: '',
  }
}
function openAdd() {
  editing.value = { index: -1, task: emptyTask() }
}
function openEdit(index: number) {
  editing.value = { index, task: { ...tasks.value[index] } }
}
function onSave(task: Task) {
  if (!editing.value) return
  if (editing.value.index < 0) addTask(task)
  else updateTask(editing.value.index, task)
  editing.value = null
}

function runOne(index: number) {
  const t = tasks.value[index]
  if (!t) return
  run(1, false, [t.id])
}

function goRuns() {
  view.value = 'runs'
  void loadRuns()
}
function viewRun(rec: RunRecord) {
  view.value = 'run-detail'
  void openRun(rec)
}
function backToRuns() {
  closeRun()
  view.value = 'runs'
}

function onExpand(newTasks: Task[]) {
  addTasks(newTasks)
  matrixOpen.value = false
}

const disconnect = useSSE(onEvent)
watch(exited, (value) => {
  if (value) {
    disconnect()
    editing.value = null
  }
})
onUnmounted(disconnect)
onMounted(refresh)
</script>

<template>
  <div class="app">
    <header class="titlebar">
      <div class="brand-mark" aria-hidden="true"><i></i><i></i><i></i><i></i></div>
      <div class="brand"><strong>Orchestrator</strong><span>MODEL RUN WORKSPACE</span></div>
      <nav class="view-tabs" aria-label="View">
        <button :class="{ active: view === 'tasks' }" @click="view = 'tasks'"><ListTodo :size="14" /> Tasks</button>
        <button :class="{ active: view === 'graph' }" @click="view = 'graph'"><Workflow :size="14" /> Workflow</button>
        <button :class="{ active: view === 'runs' }" @click="goRuns()"><History :size="14" /> History</button>
      </nav>
      <span v-if="running" class="in-flight" title="Tasks running or queued">● {{ runningCount }} running · {{ waitingCount }} queued</span>
      <span class="session-state" :class="{ active: running }"><i></i>{{ exited ? 'Exited' : exiting ? 'Exiting' : running ? 'Run in progress' : 'Ready' }}</span>
      <button class="danger" :disabled="busy" :title="running ? 'Stop the running tasks before exiting' : 'Stop the background service'" @click="shutdown()"><Power :size="14" /> Exit program</button>
    </header>

    <main v-if="exited" class="content">
      <div class="notice" role="status">Orchestrator is shutting down. You can close this tab.</div>
    </main>
    <main v-else-if="view === 'graph'" class="content">
      <GraphView :tasks="tasks" />
    </main>
    <main v-else-if="view === 'runs'" class="content">
      <RunList :runs="runs" @open="viewRun" />
    </main>
    <main v-else-if="view === 'run-detail' && viewingRun" class="content">
      <RunDetail :run="viewingRun" :log="runLogText" @back="backToRuns" />
    </main>
    <main v-else class="content">
      <div v-if="loadError" class="load-error" role="alert">{{ loadError }}</div>
      <div v-if="notice" class="notice" role="status">{{ notice }}</div>

      <section class="card card-file">
        <TaskListSelector :lists="lists" :active="activeList" :disabled="busy" @activate="activate" @remove="remove" />
      </section>

      <section class="overview" aria-label="Task summary">
        <div><span class="metric-value">{{ tasks.length }}</span><span>Total tasks</span></div>
        <div><span class="metric-value">{{ enabledCount }}</span><span>Enabled</span></div>
        <div class="metric-success"><span class="metric-value">{{ doneCount }}</span><span>Completed</span></div>
        <div :class="{ 'metric-error': failedCount > 0 }"><span class="metric-value">{{ failedCount }}</span><span>Failed</span></div>
      </section>

      <div ref="workspace" class="workspace" :class="{ resizing }" :style="{ '--log-size': logSize + '%' }">
        <section class="queue card" aria-labelledby="queue-title">
          <div class="section-head">
            <div><h1 id="queue-title">Task queue <span class="count">{{ tasks.length }}</span></h1><p>Configure your tasks, then run all enabled models.</p></div>
            <div class="head-btns">
              <button :disabled="busy" @click="matrixOpen = true"><LayoutGrid :size="14" /> Matrix</button>
              <button :disabled="busy" @click="openAdd()"><Plus :size="14" /> Add Task</button>
            </div>
          </div>
          <form class="runbar" @submit.prevent="run(parallelism, failFast)">
            <button class="primary" type="submit" :disabled="busy || enabledCount === 0 || !!loadError"><Play :size="14" /> Run enabled</button>
            <button class="stop-btn" type="button" :disabled="!running" @click="stop()"><Square :size="12" fill="currentColor" /> Stop</button>
            <span class="toolbar-divider" aria-hidden="true"></span>
            <label class="ctl">Parallel jobs <input type="number" v-model.number="parallelism" min="1" max="64" required :disabled="busy" /></label>
            <label class="ctl" title="Stop the run when a task fails"><input type="checkbox" v-model="failFast" :disabled="busy" /> Stop on failure</label>
            <span class="progress" role="status">{{ progress || (running ? 'Running…' : 'All set to run') }}</span>
          </form>
          <TaskTable :tasks="tasks" :statuses="statuses" :durations="durations" :disabled="busy"
            @edit="openEdit" @remove="removeTask" @run="runOne" @toggle="(index) => updateTask(index, { ...tasks[index], enabled: !tasks[index].enabled })" />
        </section>
        <div class="resize-handle" :class="{ dragging: resizing }" role="separator" aria-label="Resize execution log"
          aria-orientation="horizontal" :aria-valuenow="Math.round(logSize)" :aria-valuemin="20" :aria-valuemax="65"
          tabindex="0" @pointerdown="startResize" @pointermove="resizeLogs" @pointerup="resizing = false"
          @lostpointercapture="resizing = false" @pointercancel="resizing = false" @keydown="resizeWithKeyboard"></div>
        <LogPanel :logs="logs" :running="running" @clear="clearLogs" />
      </div>
    </main>

    <TaskModal v-if="editing" :task="editing.task" @save="onSave" @cancel="editing = null" />
    <MatrixModal v-if="matrixOpen" :tasks="tasks" @expand="onExpand" @cancel="matrixOpen = false" />
  </div>
</template>
