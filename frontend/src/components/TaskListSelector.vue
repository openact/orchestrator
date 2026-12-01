<script setup lang="ts">
import type { TasklistEntry } from '../types'

defineProps<{
  lists: TasklistEntry[]
  active: string
}>()

const emit = defineEmits<{
  activate: [path: string]
  remove: [path: string]
}>()

function basename(p: string): string {
  return p.split(/[\\/]/).pop() || p
}
</script>

<template>
  <div class="selector">
    <label>Task List</label>
    <select :value="active" @change="emit('activate', ($event.target as HTMLSelectElement).value)">
      <option v-for="l in lists" :key="l.path" :value="l.path">{{ basename(l.path) }}</option>
      <option v-if="lists.length === 0" value="" disabled>No tasklists</option>
    </select>
    <button class="sm" :disabled="!active" @click="emit('remove', active)">✕ Remove</button>
  </div>
</template>
