<script setup lang="ts">
import type { TasklistEntry } from '../types'
import { ref } from 'vue'
import { api } from '../api'

const props = defineProps<{
  lists: TasklistEntry[]
  active: string
  disabled: boolean
}>()
const error = ref('')

const emit = defineEmits<{
  activate: [path: string]
  remove: [path: string]
}>()

function basename(p: string): string {
  return p.split(/[\\/]/).pop() || p
}

async function load() {
  error.value = ''
  try {
    const d = await api.browseFile('Select Task List CSV', props.active)
    if (d.path) emit('activate', d.path)
  } catch (e) {
    error.value = 'Could not open task list: ' + (e as Error).message
  }
}
</script>

<template>
  <div class="file-workspace">
    <div class="selector">
      <label class="eyebrow" for="tasklist">TASK LIST</label>
      <select id="tasklist" :value="active" :disabled="disabled" @change="emit('activate', ($event.target as HTMLSelectElement).value)">
        <option v-for="l in lists" :key="l.path" :value="l.path">{{ basename(l.path) }} — {{ l.path }}</option>
        <option v-if="lists.length === 0" value="" disabled>No task lists loaded</option>
      </select>
      <div class="file-actions">
        <button :disabled="disabled" @click="load()">Load task list…</button>
        <button class="quiet" :disabled="disabled || !active" @click="emit('remove', active)">Remove</button>
      </div>
    </div>
    <div class="file-path"><span>CSV</span><code :title="active">{{ active || 'Choose a CSV file to configure your workspace' }}</code></div>
    <p v-if="error" class="field-error" role="alert">{{ error }}</p>
  </div>
</template>
