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
        <th></th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(t, i) in tasks" :key="i" :class="{ off: !t.enabled }">
        <td><input type="checkbox" :checked="t.enabled" disabled /></td>
        <td><code>{{ t.id }}</code></td>
        <td>{{ t.task_name }}</td>
        <td><code>{{ t.app_path }}</code></td>
        <td>{{ statuses[t.id] || '—' }}</td>
        <td>{{ durations[t.id] || '—' }}</td>
        <td class="actions">
          <button class="sm" title="Edit" @click="emit('edit', i)">✎</button>
          <button class="sm" title="Delete" @click="emit('remove', i)">✕</button>
        </td>
      </tr>
      <tr v-if="tasks.length === 0">
        <td colspan="7" class="empty">No tasks loaded</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.empty { text-align: center; color: #9e9e9e; padding: 20px; }
.actions { white-space: nowrap; }
</style>
