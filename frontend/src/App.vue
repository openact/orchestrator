<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import type { RunRecord, Task } from './types'
import { useOrchestrator } from './useOrchestrator'
import { useSSE } from './sse'
import TaskListSelector from './components/TaskListSelector.vue'
import TaskTable from './components/TaskTable.vue'
import LogPanel from './components/LogPanel.vue'
import RunList from './components/RunList.vue'
import RunDetail from './components/RunDetail.vue'
import GraphView from './components/GraphView.vue'
import TaskDetail from './components/TaskDetail.vue'
import ViewSwitch from './components/ViewSwitch.vue'
import MatrixModal from './components/MatrixModal.vue'
import { Play, Square, Plus, LayoutGrid, Power, History, ScrollText, Undo2, Redo2 } from 'lucide-vue-next'

const orch = useOrchestrator()
const { running, tasks, lists, activeList, statuses, durations, logs, progress, notice, loadError, exiting, exited, runs, viewingRun, runLogText, refresh, run, stop, stopOne, shutdown, activate, remove, reload, newList, undo, forward, undoTask, forwardTask, canUndo, canForward, canUndoTask, canForwardTask, addTask, addTasks, updateTask, removeTask, clearLogs, onEvent, loadRuns, openRun, closeRun, deleteRun } = orch
const busy = computed(() => running.value || exiting.value || exited.value)

const parallelism = ref(1)
const failFast = ref(false)
const matrixOpen = ref(false)
const draftTask = ref<Task | null>(null)
const enabledCount = computed(() => tasks.value.filter((task) => task.enabled).length)
const view = ref<'tasks' | 'history' | 'run-detail' | 'log'>('tasks')
const taskMode = ref<'list' | 'graph'>('list')
const runningCount = computed(() => Object.values(statuses.value).filter((s) => s === 'running').length)
const waitingCount = computed(() => Object.values(statuses.value).filter((s) => s === 'waiting').length)

function emptyTask(): Task {
  return {
    enabled: true, id: '', task_name: '', app_path: '',
    config_dir: '', input_dir: '', data_dir: '', output_dir: '',
    config_file: '', input_file: '', output_file: '', extra_args: '', stage: 0, depends_on: '', source: '',
  }
}
function runOne(index: number) {
  const t = tasks.value[index]
  if (!t) return
  run(1, false, [t.id])
}
function stopTaskAt(index: number) {
  const t = tasks.value[index]
  if (t) void stopOne(t.id)
}

function indexOfId(id: string): number {
  return tasks.value.findIndex((t) => t.id === id)
}
const listSelectedId = ref<string | null>(null)
const listOpenSeq = ref(0)
const listSelected = computed(() => tasks.value.find((t) => t.id === listSelectedId.value) || null)

function onTaskSave(originalId: string, updated: Task) {
  if (busy.value) return
  if (updated.source !== activeList.value) {
    notice.value = 'The active task list changed. Reload before saving.'
    return
  }
  const i = indexOfId(originalId)
  if (i >= 0) updateTask(i, updated)
  if (listSelectedId.value === originalId) listSelectedId.value = updated.id
}

function openSelect(index: number) {
  const t = tasks.value[index]
  if (!t) return
  if (listSelectedId.value === t.id) return
  listSelectedId.value = t.id
  listOpenSeq.value++
}
function openAdd() {
  draftTask.value = emptyTask()
}
function onAddSave(_id: string, task: Task) {
  if (busy.value || !draftTask.value) return
  addTask(task)
  draftTask.value = null
  listSelectedId.value = task.id
  listOpenSeq.value++
}
function onAddCancel() {
  draftTask.value = null
}

watch(activeList, () => {
  listSelectedId.value = null
  draftTask.value = null
  matrixOpen.value = false
}, { flush: 'sync' })

function goHistory() {
  view.value = 'history'
  void loadRuns()
}
function viewRun(rec: RunRecord) {
  view.value = 'run-detail'
  void openRun(rec)
}
function deleteRunRec(rec: RunRecord) {
  if (!window.confirm('Delete this run? Its record and log will be removed.')) return
  void deleteRun(rec.id)
}
function backToHistory() {
  closeRun()
  view.value = 'history'
}

function onExpand(newTasks: Task[]) {
  addTasks(newTasks)
  matrixOpen.value = false
}

const disconnect = useSSE(onEvent)
watch(exited, (value) => {
  if (value) {
    disconnect()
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
        <button :class="{ active: view === 'log' }" @click="view = 'log'"><ScrollText :size="14" /> Log</button>
        <button :class="{ active: view === 'history' }" @click="goHistory()"><History :size="14" /> History</button>
      </nav>
      <span v-if="running" class="in-flight" title="Tasks running or queued">● {{ runningCount }} running · {{ waitingCount }} queued</span>
      <span class="session-state" :class="{ active: running }"><i></i>{{ exited ? 'Exited' : exiting ? 'Exiting' : running ? 'Run in progress' : 'Ready' }}</span>
      <button class="danger" :disabled="busy" :title="running ? 'Stop the running tasks before exiting' : 'Stop the background service'" @click="shutdown()"><Power :size="14" /> Exit program</button>
    </header>

    <main v-if="exited" class="content">
      <div class="notice" role="status">Orchestrator is shutting down. You can close this tab.</div>
    </main>
    <main v-else-if="view === 'history'" class="content">
      <RunList :runs="runs" @open="viewRun" @remove="deleteRunRec" @refresh="loadRuns" />
    </main>
    <main v-else-if="view === 'run-detail' && viewingRun" class="content">
      <RunDetail :run="viewingRun" :log="runLogText" @back="backToHistory" />
    </main>
    <main v-else-if="view === 'log'" class="content content-log">
      <LogPanel :logs="logs" :running="running" @clear="clearLogs" />
    </main>
    <main v-else class="content">
      <section class="card card-file">
        <TaskListSelector :lists="lists" :active="activeList" :disabled="busy" :can-undo="canUndo" :can-forward="canForward" @activate="activate" @remove="remove" @reload="reload" @new="newList" @undo="undo" @forward="forward" />
      </section>

      <section class="card run-card">
        <form class="runbar" @submit.prevent="run(parallelism, failFast)">
          <button class="primary" type="submit" :disabled="busy || enabledCount === 0 || !!loadError"><Play :size="14" /> Run</button>
          <button class="stop-btn" type="button" :disabled="!running" @click="stop()"><Square :size="12" fill="currentColor" /> Stop</button>
          <span class="toolbar-divider" aria-hidden="true"></span>
          <label class="ctl">Parallel jobs <input type="number" v-model.number="parallelism" min="1" max="64" required :disabled="busy" /></label>
          <label class="ctl" title="Stop the run when a task fails"><input type="checkbox" v-model="failFast" :disabled="busy" /> Stop on failure</label>
          <span class="progress" role="status">{{ progress || (running ? 'Running…' : 'All set to run') }}</span>
        </form>
      </section>

      <div class="task-toolbar">
        <ViewSwitch :model="taskMode" @select="taskMode = $event" />
      </div>

      <template v-if="taskMode === 'list'">
        <section class="queue card" aria-labelledby="queue-title">
          <div class="section-head">
            <div><h1 id="queue-title">Task queue <span class="count">{{ tasks.length }}</span></h1><p>Configure your tasks, then run all enabled models.</p></div>
            <div class="head-btns">
              <button :disabled="busy || !canUndoTask" title="Undo last task change" @click="undoTask()"><Undo2 :size="14" /> Undo</button>
              <button :disabled="busy || !canForwardTask" title="Redo task change" @click="forwardTask()"><Redo2 :size="14" /> Redo</button>
              <button :disabled="busy" @click="matrixOpen = true"><LayoutGrid :size="14" /> Matrix</button>
              <button :disabled="busy" @click="openAdd()"><Plus :size="14" /> Add Task</button>
            </div>
          </div>
          <TaskTable :tasks="tasks" :statuses="statuses" :durations="durations" :disabled="busy"
            @select="openSelect"
            @remove="removeTask" @run="runOne" @stop="stopTaskAt" @toggle="(index) => updateTask(index, { ...tasks[index], enabled: !tasks[index].enabled })" />
          <TaskDetail v-if="draftTask" :key="'draft'" :task="draftTask" :statuses="statuses" :disabled="busy" draft
            @save="onAddSave" @close="onAddCancel" />
          <TaskDetail v-else-if="listSelected" :key="activeList + ':' + listOpenSeq" :task="listSelected" :statuses="statuses" :disabled="busy"
            @save="onTaskSave" @close="listSelectedId = null" />
        </section>
      </template>
      <template v-else>
        <GraphView :key="activeList" :tasks="tasks" :statuses="statuses" :disabled="busy" @save="onTaskSave" />
      </template>
    </main>

    <footer v-if="loadError || notice" class="statusbar" role="status">
      <span v-if="loadError" class="status-error" role="alert">{{ loadError }}</span>
      <span v-if="notice" class="status-notice">{{ notice }}</span>
    </footer>

    <MatrixModal v-if="matrixOpen" :tasks="tasks" @expand="onExpand" @cancel="matrixOpen = false" />
  </div>
</template>
