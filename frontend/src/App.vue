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
const { running, tasks, lists, activeList, statuses, durations, logs, progress, notice, loadError, refresh, run, stop, activate, remove, addTask, updateTask, removeTask, clearLogs, onEvent } = orch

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
    <header class="titlebar">
      <span>📌</span><span>Model Run Orchestrator</span>
    </header>

    <main class="content">
      <div v-if="loadError" class="load-error">⚠️ {{ loadError }}</div>

      <section class="card card-file">
        <TaskListSelector :lists="lists" :active="activeList" @activate="activate" @remove="remove" />
      </section>

      <section class="card runbar">
        <button class="primary" :disabled="running" @click="run(parallelism, failFast)">▶ Run</button>
        <button class="stop-btn" :disabled="!running" @click="stop()">⏹ Stop Run</button>
        <label class="ctl">jobs <input type="number" v-model.number="parallelism" min="1" max="64" :disabled="running" /></label>
        <label class="ctl"><input type="checkbox" v-model="failFast" :disabled="running" /> fail-fast</label>
        <span class="progress">{{ progress }}</span>
        <span v-if="notice" class="notice">{{ notice }}</span>
      </section>

      <div class="table-head">
        <button class="sm" :disabled="running" @click="openAdd()">＋ Add Task</button>
      </div>

      <TaskTable class="table" :tasks="tasks" :statuses="statuses" :durations="durations" @edit="openEdit" @remove="removeTask" />

      <LogPanel :logs="logs" @clear="clearLogs" />
    </main>

    <TaskModal v-if="editing" :task="editing.task" @save="onSave" @cancel="editing = null" />
  </div>
</template>
