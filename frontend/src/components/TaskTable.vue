<script setup lang="ts">
import type { Task } from '../types'
import { Play, Square, Trash2 } from 'lucide-vue-next'

defineProps<{
  tasks: Task[]
  statuses: Record<string, string>
  durations: Record<string, string>
  disabled: boolean
}>()

const emit = defineEmits<{
  remove: [index: number]
  toggle: [index: number]
  run: [index: number]
  stop: [index: number]
  select: [index: number]
}>()

const LABELS: Record<string, string> = {
  waiting: 'Waiting',
  running: 'Running',
  done: 'Completed',
  failed: 'Failed',
  stopped: 'Stopped',
  skipped: 'Skipped',
}
function label(status: string): string {
  return LABELS[status] || status
}

function basename(path: string): string {
  return path.split(/[\\/]/).pop() || path
}
</script>

<template>
  <div class="table-scroll">
  <table class="task-table" aria-label="Tasks">
    <colgroup><col class="col-enabled" /><col class="col-stage" /><col class="col-id" /><col class="col-name" /><col class="col-deps" /><col class="col-app" /><col class="col-status" /><col class="col-duration" /><col class="col-actions" /></colgroup>
    <thead>
      <tr>
        <th scope="col" class="center">Enabled</th>
        <th scope="col" class="center">Stage</th>
        <th scope="col">ID</th>
        <th scope="col">Task name</th>
        <th scope="col">Depends On</th>
        <th scope="col">Application</th>
        <th scope="col">Status</th>
        <th scope="col" class="dur">Duration</th>
        <th scope="col" class="center">Actions</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(t, i) in tasks" :key="i" :class="{ off: !t.enabled }" @click="emit('select', i)">
        <td class="center"><input type="checkbox" :checked="t.enabled" :disabled="disabled" :aria-label="'Enable ' + t.task_name" @change="emit('toggle', i)" /></td>
        <td class="stage center" :title="'Stage ' + t.stage"><code>{{ t.stage }}</code></td>
        <td class="task-id" :title="t.id"><code>{{ t.id }}</code></td>
        <td class="name" :title="t.task_name"><span class="cell-title">{{ t.task_name }}</span></td>
        <td class="deps" :title="t.depends_on"><code>{{ t.depends_on || '—' }}</code></td>
        <td :title="t.app_path"><span class="cell-title app-name">{{ basename(t.app_path) }}</span><code class="cell-detail">{{ t.app_path }}</code></td>
        <td>
          <span v-if="statuses[t.id]" :class="['badge', 'badge-' + statuses[t.id]]">{{ label(statuses[t.id]) }}</span>
          <span v-else class="badge" :class="t.enabled ? 'badge-ready' : 'badge-disabled'">{{ t.enabled ? 'Ready' : 'Disabled' }}</span>
        </td>
        <td class="dur">{{ durations[t.id] || '—' }}</td>
        <td class="actions" @click.stop>
          <div class="action-group">
            <button class="icon-btn run" title="Run this task" :aria-label="'Run ' + t.task_name" :disabled="disabled" @click="emit('run', i)"><Play :size="14" /></button>
            <button class="icon-btn danger" title="Stop this task" :aria-label="'Stop ' + t.task_name" :disabled="statuses[t.id] !== 'running' && statuses[t.id] !== 'waiting'" @click="emit('stop', i)"><Square :size="13" fill="currentColor" /></button>
            <button class="icon-btn danger" title="Delete task" :aria-label="'Delete ' + t.task_name" :disabled="disabled" @click="emit('remove', i)"><Trash2 :size="14" /></button>
          </div>
        </td>
      </tr>
      <tr v-if="tasks.length === 0">
        <td colspan="9" class="empty"><strong>Your task queue is empty</strong><span>Load a task list above or choose Add Task to get started.</span></td>
      </tr>
    </tbody>
  </table>
  </div>
</template>
