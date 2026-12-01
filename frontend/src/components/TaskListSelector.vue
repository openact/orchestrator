<script setup lang="ts">
import type { TasklistEntry } from '../types'
import { api } from '../api'

const props = defineProps<{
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

async function load() {
  try {
    const d = await api.browseFile('Select Task List CSV', props.active)
    if (d.path) emit('activate', d.path)
  } catch {
    // cancelled or unavailable
  }
}
</script>

<template>
  <div class="selector">
    <span class="title">📋 Task List</span>
    <select :value="active" @change="emit('activate', ($event.target as HTMLSelectElement).value)">
      <option v-for="l in lists" :key="l.path" :value="l.path">{{ basename(l.path) }}</option>
      <option v-if="lists.length === 0" value="" disabled>No tasklists</option>
    </select>
    <button class="sm" @click="load()">📂 Load Task…</button>
    <button class="sm" :disabled="!active" @click="emit('remove', active)">✕ Remove</button>
  </div>
</template>
