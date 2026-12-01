<script setup lang="ts">
import { reactive } from 'vue'
import type { Task } from '../types'

type StringField = 'id' | 'task_name' | 'app_path' | 'output_dir' | 'description' | 'extra_args' | 'config_dir' | 'input_dir' | 'data_dir' | 'config_file' | 'input_file' | 'output_file' | 'task_file'

const props = defineProps<{ task: Task }>()
const emit = defineEmits<{ save: [task: Task]; cancel: [] }>()

const form = reactive<Task>({ ...props.task })

const fields: { key: StringField; label: string }[] = [
  { key: 'id', label: 'ID *' },
  { key: 'task_name', label: 'Task Name *' },
  { key: 'app_path', label: 'App Path *' },
  { key: 'output_dir', label: 'Output Dir *' },
  { key: 'description', label: 'Description' },
  { key: 'extra_args', label: 'Extra Args' },
  { key: 'config_dir', label: 'Config Dir' },
  { key: 'input_dir', label: 'Input Dir' },
  { key: 'data_dir', label: 'Data Dir' },
  { key: 'config_file', label: 'Config File' },
  { key: 'input_file', label: 'Input File' },
  { key: 'output_file', label: 'Output File' },
  { key: 'task_file', label: 'Task File' },
]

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
        <label v-for="f in fields" :key="f.key" class="row">
          <span>{{ f.label }}</span>
          <input v-model="form[f.key]" />
        </label>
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
.modal { background: #fff; border-radius: 8px; width: 560px; max-width: 95vw; max-height: 90vh; display: flex; flex-direction: column; }
header { display: flex; align-items: center; justify-content: space-between; padding: 12px 16px; border-bottom: 1px solid var(--border); }
.body { padding: 12px 16px; overflow-y: auto; flex: 1; }
footer { display: flex; justify-content: flex-end; gap: 8px; padding: 10px 16px; border-top: 1px solid var(--border); }
.row { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.row span { width: 110px; text-align: right; color: var(--text2); font-size: 12px; }
.row input { flex: 1; padding: 4px 8px; border: 1px solid var(--border); border-radius: 4px; }
.chk { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; }
</style>
