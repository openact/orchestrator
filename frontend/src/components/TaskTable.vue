<script setup lang="ts">
import type { Task } from '../types'

defineProps<{
  tasks: Task[]
  statuses: Record<string, string>
  durations: Record<string, string>
}>()

const emit = defineEmits<{
  edit: [index: number]
  remove: [index: number]
}>()

const LABELS: Record<string, string> = {
  running: '⏳ Running',
  done: '✅ Done',
  failed: '❌ Failed',
  stopped: '⏹ Stopped',
  skipped: '⏭ Skipped',
}
function label(status: string): string {
  return LABELS[status] || status
}
</script>

<template>
  <table>
    <thead>
      <tr>
        <th>Enabled</th>
        <th>ID</th>
        <th>Task Name</th>
        <th>App</th>
        <th>Status</th>
        <th>Duration</th>
        <th>Actions</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(t, i) in tasks" :key="i" :class="{ off: !t.enabled }">
        <td><input type="checkbox" :checked="t.enabled" disabled /></td>
        <td><code>{{ t.id }}</code></td>
        <td class="name">{{ t.task_name }}</td>
        <td><code>{{ t.app_path }}</code></td>
        <td>
          <span v-if="statuses[t.id]" :class="['badge', 'badge-' + statuses[t.id]]">{{ label(statuses[t.id]) }}</span>
          <span v-else class="muted">—</span>
        </td>
        <td class="dur">{{ durations[t.id] || '—' }}</td>
        <td class="actions">
          <button class="sm" title="Edit" @click="emit('edit', i)">✎</button>
          <button class="sm danger" title="Delete" @click="emit('remove', i)">✕</button>
        </td>
      </tr>
      <tr v-if="tasks.length === 0">
        <td colspan="7" class="empty">No tasks loaded</td>
      </tr>
    </tbody>
  </table>
</template>
