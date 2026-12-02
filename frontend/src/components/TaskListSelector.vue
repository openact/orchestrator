<script setup lang="ts">
import type { TasklistEntry } from '../types'
import { ref } from 'vue'
import { api } from '../api'
import { RotateCw, FolderOpen, File, Trash2, Undo2, Redo2 } from 'lucide-vue-next'

const props = defineProps<{
  lists: TasklistEntry[]
  active: string
  disabled: boolean
  canUndo: boolean
  canForward: boolean
}>()
const error = ref('')

const emit = defineEmits<{
  activate: [path: string]
  remove: [path: string]
  reload: []
  new: []
  undo: []
  forward: []
}>()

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
    <div class="file-head">
      <label class="eyebrow" for="tasklist">TASK LIST</label>
      <div class="file-actions">
        <button class="icon-btn" :disabled="disabled" title="Load task list…" aria-label="Load task list" @click="load()"><FolderOpen :size="15" /></button>
        <button class="icon-btn" :disabled="disabled" title="New task list" aria-label="New task list" @click="emit('new')"><span class="new-file-icon"><File :size="15" /><b>*</b></span></button>
      </div>
    </div>

    <div class="file-row">
      <select id="tasklist" :value="active" :disabled="disabled" :title="active" @change="emit('activate', ($event.target as HTMLSelectElement).value)">
        <option v-for="l in lists" :key="l.path" :value="l.path">{{ l.path }}</option>
        <option v-if="lists.length === 0" value="" disabled>No task lists loaded</option>
      </select>
      <button class="icon-btn" :disabled="disabled || !active" title="Reload" aria-label="Reload" @click="emit('reload')"><RotateCw :size="15" /></button>
      <button class="icon-btn danger" :disabled="disabled || !active" title="Remove from recent" aria-label="Remove task list" @click="emit('remove', active)"><Trash2 :size="15" /></button>
      <button class="icon-btn" :disabled="disabled || !canUndo" title="Undo last change" aria-label="Undo" @click="emit('undo')"><Undo2 :size="15" /></button>
      <button class="icon-btn" :disabled="disabled || !canForward" title="Redo" aria-label="Redo" @click="emit('forward')"><Redo2 :size="15" /></button>
    </div>

    <p v-if="!active" class="list-empty">No task list loaded — <b>Load</b> an existing CSV or create a <b>New</b> one.</p>
    <p v-if="error" class="field-error" role="alert">{{ error }}</p>
  </div>
</template>
