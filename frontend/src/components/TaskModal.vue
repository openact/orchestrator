<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { Task } from '../types'
import { api } from '../api'
import { X, FolderOpen } from 'lucide-vue-next'

type StringField = 'id' | 'task_name' | 'app_path' | 'output_dir' | 'extra_args' | 'depends_on' | 'config_dir' | 'input_dir' | 'data_dir' | 'config_file' | 'input_file' | 'output_file' | 'task_file'
type FieldKind = 'text' | 'file' | 'dir'

const props = defineProps<{ task: Task }>()
const emit = defineEmits<{ save: [task: Task]; cancel: [] }>()

const form = reactive<Task>({ ...props.task })
const dialog = ref<HTMLDialogElement | null>(null)
const error = ref('')
const title = props.task.id ? 'Edit task' : 'Add task'
const fieldErrors = reactive<Record<string, string>>({})
const timers: Record<string, ReturnType<typeof setTimeout>> = {}

const fields: { key: StringField; label: string; kind: FieldKind; allowMissing?: boolean }[] = [
  { key: 'id', label: 'ID *', kind: 'text' },
  { key: 'task_name', label: 'Task Name *', kind: 'text' },
  { key: 'depends_on', label: 'Depends On (; separated)', kind: 'text' },
  { key: 'app_path', label: 'App Path *', kind: 'file' },
  { key: 'config_dir', label: 'Config Dir', kind: 'dir' },
  { key: 'input_dir', label: 'Input Dir', kind: 'dir' },
  { key: 'data_dir', label: 'Data Dir', kind: 'dir' },
  { key: 'output_dir', label: 'Output Dir', kind: 'dir', allowMissing: true },
  { key: 'extra_args', label: '魔法参数', kind: 'text' },
  { key: 'config_file', label: 'Config File', kind: 'file' },
  { key: 'input_file', label: 'Input File', kind: 'file' },
  { key: 'output_file', label: 'Output File', kind: 'file', allowMissing: true },
  { key: 'task_file', label: 'Task File', kind: 'file' },
]
const basicFields = fields.slice(0, 9)
const advancedFields = fields.slice(9)

async function checkField(f: { key: StringField; kind: FieldKind }): Promise<boolean> {
  const val = (form[f.key] || '').trim()
  if (!val) {
    fieldErrors[f.key] = ''
    return true
  }
  try {
    const r = await api.validatePath(val, f.kind === 'dir' ? 'dir' : 'file', !f.allowMissing)
    fieldErrors[f.key] = r.ok ? '' : r.error
    return r.ok
  } catch {
    fieldErrors[f.key] = ''
    return true
  }
}

function onInput(f: { key: StringField; kind: FieldKind }) {
  if (f.kind === 'text') return
  clearTimeout(timers[f.key])
  timers[f.key] = setTimeout(() => { void checkField(f) }, 350)
}

onMounted(() => {
  dialog.value?.showModal()
  for (const f of fields) {
    if (f.kind !== 'text') void checkField(f)
  }
})

async function browse(field: StringField) {
  const f = fields.find((x) => x.key === field)
  if (!f) return
  const title = 'Select ' + f.label.replace(' *', '')
  error.value = ''
  try {
    const d = f.kind === 'dir'
      ? await api.browseDir(title, form[field])
      : await api.browseFile(title, form[field])
    if (d.path) {
      form[field] = d.path
      void checkField(f)
    }
  } catch (e) {
    error.value = 'Could not open file picker: ' + (e as Error).message
  }
}

async function submit() {
  if ([form.id, form.task_name, form.app_path].some((value) => !value.trim())) {
    error.value = 'ID, task name and application are required.'
    return
  }
  form.stage = Number(form.stage) || 0
  const invalid: string[] = []
  for (const f of fields) {
    if (f.kind === 'text') continue
    if (!(await checkField(f))) invalid.push(f.label.replace(' *', ''))
  }
  if (invalid.length) {
    error.value = 'Invalid paths: ' + invalid.join(', ')
    return
  }
  emit('save', { ...form })
}
</script>

<template>
  <dialog ref="dialog" class="modal" aria-labelledby="modal-title" @cancel.prevent="emit('cancel')" @click.self="emit('cancel')">
    <form @submit.prevent="submit">
      <header>
        <div><h2 id="modal-title">{{ title }}</h2><p>Changes are saved to the active task list.</p></div>
        <button type="button" class="icon-btn quiet" aria-label="Close dialog" @click="emit('cancel')"><X :size="16" /></button>
      </header>
      <div class="body">
        <label class="chk"><input type="checkbox" v-model="form.enabled" /> Include this task in runs</label>
        <div class="stage-row">
          <label for="task-stage">Stage</label>
          <input id="task-stage" type="number" v-model.number="form.stage" min="0" step="1" />
          <span class="hint">Lower stages run first; same stage runs in parallel.</span>
        </div>
        <div class="field-grid">
          <div v-for="f in basicFields" :key="f.key" class="field" :class="{ wide: f.key !== 'id' && f.key !== 'task_name' }">
            <label :for="'task-' + f.key">{{ f.label }}</label>
            <div class="input-row">
              <input :id="'task-' + f.key" v-model="form[f.key]" :required="f.label.endsWith('*')" :spellcheck="false" :class="{ path: f.kind !== 'text', invalid: !!fieldErrors[f.key] }" @input="onInput(f)" />
              <button v-if="f.kind !== 'text'" type="button" :aria-label="'Browse ' + f.label.replace(' *', '')" @click="browse(f.key)"><FolderOpen :size="13" /> Browse…</button>
            </div>
            <span v-if="fieldErrors[f.key]" class="field-hint-error">{{ fieldErrors[f.key] }}</span>
          </div>
        </div>
        <details :open="advancedFields.some((f) => !!form[f.key])">
          <summary>Advanced files <span>Optional command-line inputs</span></summary>
          <div class="field-grid advanced-fields">
            <div v-for="f in advancedFields" :key="f.key" class="field wide">
              <label :for="'task-' + f.key">{{ f.label }}</label>
              <div class="input-row">
                <input :id="'task-' + f.key" v-model="form[f.key]" :spellcheck="false" :class="{ path: true, invalid: !!fieldErrors[f.key] }" @input="onInput(f)" />
                <button v-if="f.kind !== 'text'" type="button" :aria-label="'Browse ' + f.label" @click="browse(f.key)"><FolderOpen :size="13" /> Browse…</button>
              </div>
              <span v-if="fieldErrors[f.key]" class="field-hint-error">{{ fieldErrors[f.key] }}</span>
            </div>
          </div>
        </details>
        <p v-if="error" class="field-error" role="alert">{{ error }}</p>
        <p class="required-note">* Required fields</p>
      </div>
      <footer>
        <button type="button" @click="emit('cancel')">Cancel</button>
        <button class="primary" type="submit">Save task</button>
      </footer>
    </form>
  </dialog>
</template>

<style scoped>
.modal { margin: auto; padding: 0; border: 1px solid var(--border); border-radius: 12px; width: 660px; max-width: calc(100vw - 32px); max-height: 90vh; box-shadow: 0 24px 80px #10204240; background: #fff; overflow: hidden; }
.modal::backdrop { background: #14213b80; }
form { display: flex; flex-direction: column; max-height: 90vh; }
header { display: flex; align-items: center; justify-content: space-between; padding: 20px 24px; border-bottom: 1px solid var(--border); flex-shrink: 0; }
header h2 { font-size: 17px; }
header p { color: var(--text2); margin-top: 5px; font-size: 12px; }
.body { padding: 20px 24px; overflow-y: auto; min-height: 0; }
footer { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 24px; background: #f8fafd; border-top: 1px solid var(--border); flex-shrink: 0; }
.field-grid { display: grid; grid-template-columns: 1fr 2fr; gap: 14px; }
.field { min-width: 0; }
.wide { grid-column: 1 / -1; }
.field > label { display: block; color: var(--text2); font-size: 12px; font-weight: 500; margin-bottom: 6px; }
.input-row { display: flex; align-items: center; gap: 8px; }
.input-row input { flex: 1; width: 100%; min-width: 0; }
.input-row input.invalid { border-color: var(--error); }
.field-hint-error { display: block; color: var(--error); font-size: 11px; margin-top: 4px; }
.path { font-family: Consolas, monospace; font-size: 12px; }
.chk { display: flex; align-items: center; gap: 8px; margin-bottom: 20px; font-size: 12px; }
.stage-row { display: flex; align-items: center; gap: 10px; margin-bottom: 20px; font-size: 12px; }
.stage-row label { color: var(--text2); font-weight: 500; }
.stage-row input { width: 72px; }
.stage-row .hint { color: var(--text2); font-size: 11px; }
details { border-top: 1px solid var(--border); margin-top: 20px; padding-top: 16px; }
summary { cursor: pointer; font-weight: 600; font-size: 12px; }
summary span { color: var(--text2); font-weight: 400; font-size: 11px; margin-left: 10px; }
.advanced-fields { margin-top: 16px; }
.required-note { color: var(--text2); font-size: 11px; margin-top: 16px; }
.field-error { margin-top: 14px; color: var(--error); }
@media (max-width: 520px) {
  header, .body { padding: 16px; }
  .field-grid { grid-template-columns: 1fr; }
  summary span { display: block; margin: 6px 0 0 14px; }
}
</style>
