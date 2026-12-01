<script setup lang="ts">
import { reactive } from 'vue'
import type { Task } from '../types'
import { api } from '../api'

type StringField = 'id' | 'task_name' | 'app_path' | 'output_dir' | 'description' | 'extra_args' | 'config_dir' | 'input_dir' | 'data_dir' | 'config_file' | 'input_file' | 'output_file' | 'task_file'
type FieldKind = 'text' | 'file' | 'dir'

const props = defineProps<{ task: Task }>()
const emit = defineEmits<{ save: [task: Task]; cancel: [] }>()

const form = reactive<Task>({ ...props.task })

const fields: { key: StringField; label: string; kind: FieldKind }[] = [
  { key: 'id', label: 'ID *', kind: 'text' },
  { key: 'task_name', label: 'Task Name *', kind: 'text' },
  { key: 'app_path', label: 'App Path *', kind: 'file' },
  { key: 'output_dir', label: 'Output Dir *', kind: 'dir' },
  { key: 'description', label: 'Description', kind: 'text' },
  { key: 'extra_args', label: 'Extra Args', kind: 'text' },
  { key: 'config_dir', label: 'Config Dir', kind: 'dir' },
  { key: 'input_dir', label: 'Input Dir', kind: 'dir' },
  { key: 'data_dir', label: 'Data Dir', kind: 'dir' },
  { key: 'config_file', label: 'Config File', kind: 'file' },
  { key: 'input_file', label: 'Input File', kind: 'file' },
  { key: 'output_file', label: 'Output File', kind: 'file' },
  { key: 'task_file', label: 'Task File', kind: 'file' },
]

async function browse(field: StringField) {
  const f = fields.find((x) => x.key === field)
  if (!f) return
  const title = 'Select ' + f.label.replace(' *', '')
  try {
    const d = f.kind === 'dir'
      ? await api.browseDir(title, form[field])
      : await api.browseFile(title, form[field])
    if (d.path) form[field] = d.path
  } catch {
    // dialog cancelled or unavailable
  }
}

function submit() {
  if (!form.id || !form.task_name || !form.app_path || !form.output_dir) return
  emit('save', { ...form })
}
</script>

<template>
  <div class="overlay" @click.self="emit('cancel')">
    <div class="modal">
      <header>
        <strong>{{ form.id ? 'Edit Task' : 'Add Task' }}</strong>
        <button class="sm" @click="emit('cancel')">✕</button>
      </header>
      <div class="body">
        <label class="chk"><input type="checkbox" v-model="form.enabled" /> Enabled</label>
        <div v-for="f in fields" :key="f.key" class="row">
          <span class="lbl">{{ f.label }}</span>
          <input v-model="form[f.key]" />
          <button v-if="f.kind !== 'text'" type="button" class="sm" title="Browse…" @click="browse(f.key)">📁</button>
        </div>
      </div>
      <footer>
        <button @click="emit('cancel')">Cancel</button>
        <button class="primary" @click="submit">💾 Save</button>
      </footer>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.45); display: flex; align-items: center; justify-content: center; z-index: 100; }
.modal { background: #fff; border-radius: 8px; width: 600px; max-width: 95vw; max-height: 90vh; display: flex; flex-direction: column; }
header { display: flex; align-items: center; justify-content: space-between; padding: 12px 16px; border-bottom: 1px solid var(--border); }
.body { padding: 12px 16px; overflow-y: auto; flex: 1; }
footer { display: flex; justify-content: flex-end; gap: 8px; padding: 10px 16px; border-top: 1px solid var(--border); }
.row { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.row .lbl { width: 110px; text-align: right; color: var(--text2); font-size: 12px; flex-shrink: 0; }
.row input { flex: 1; min-width: 0; padding: 4px 8px; border: 1px solid var(--border); border-radius: 4px; }
.chk { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; }
</style>
