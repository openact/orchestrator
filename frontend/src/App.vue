<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { Task } from './types'
import { useOrchestrator } from './useOrchestrator'
import { useSSE } from './sse'
import TaskListSelector from './components/TaskListSelector.vue'
import TaskTable from './components/TaskTable.vue'
import LogPanel from './components/LogPanel.vue'
import TaskModal from './components/TaskModal.vue'

const orch = useOrchestrator()
const { running, tasks, lists, activeList, statuses, durations, logs, progress, notice, loadError, refresh, run, stop, activate, remove, addTask, updateTask, removeTask, onEvent } = orch

const parallelism = ref(1)
const failFast = ref(false)

const editing = ref<{ index: number; task: Task } | null>(null)

function emptyTask(): Task {
  return {
    enabled: true, id: '', task_name: '', description: '', app_path: '',
    config_dir: '', input_dir: '', data_dir: '', output_dir: '',
    config_file: '', input_file: '', output_file: '', task_file: '', extra_args: '', source: '',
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

useSSE(onEvent)
onMounted(refresh)
</script>

<template>
  <div class="app">
    <header class="titlebar">📌 orchestrator</header>
    <main class="content">
      <div v-if="loadError" class="load-error">⚠️ {{ loadError }}</div>
      <section class="card">
        <TaskListSelector :lists="lists" :active="activeList" @activate="activate" @remove="remove" />
      </section>

      <section class="runbar">
        <button class="primary" :disabled="running" @click="run(parallelism, failFast)">▶ Run</button>
        <button class="stop" :disabled="!running" @click="stop()">⏹ Stop</button>
        <label class="ctl">jobs <input type="number" v-model.number="parallelism" min="1" max="64" :disabled="running" /></label>
        <label class="ctl"><input type="checkbox" v-model="failFast" :disabled="running" /> fail-fast</label>
        <span class="progress">{{ progress }}</span>
        <span v-if="notice" class="notice">{{ notice }}</span>
      </section>

      <div class="table-head">
        <button class="sm" :disabled="running" @click="openAdd()">＋ Add Task</button>
      </div>
      <TaskTable class="table" :tasks="tasks" :statuses="statuses" :durations="durations" @edit="openEdit" @remove="removeTask" />

      <LogPanel class="log" :logs="logs" />
    </main>

    <TaskModal v-if="editing" :task="editing.task" @save="onSave" @cancel="editing = null" />
  </div>
</template>

<style scoped>
.notice { color: #a06a00; font-size: 12px; }
.load-error { background: #feefef; border: 1px solid #f2b8b8; color: #8f1d1d; padding: 8px 10px; border-radius: 6px; font-size: 13px; }
.ctl { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; color: var(--text2); }
.ctl input[type='number'] { width: 48px; padding: 3px 6px; border: 1px solid var(--border); border-radius: 4px; }
.table-head { display: flex; justify-content: flex-end; }
</style>
