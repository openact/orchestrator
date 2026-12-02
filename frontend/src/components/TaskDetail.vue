<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import type { Task } from '../types'
import { api } from '../api'
import { FolderOpen } from 'lucide-vue-next'

type StringField = 'id' | 'task_name' | 'depends_on' | 'app_path' | 'config_dir' | 'input_dir' | 'data_dir' | 'output_dir' | 'extra_args' | 'config_file' | 'input_file' | 'output_file'
type Row =
  | { key: StringField; label: string; kind: 'text' | 'dir' | 'file' }
  | { key: 'enabled'; label: string; kind: 'bool' }
  | { key: 'stage'; label: string; kind: 'number' }

const props = defineProps<{ task: Task; statuses: Record<string, string>; disabled?: boolean; draft?: boolean }>()
const emit = defineEmits<{ close: []; save: [id: string, task: Task] }>()

const originalId = ref(props.task.id)
const form = reactive<Task>({ ...props.task })
const error = ref('')
const fieldErrors = reactive<Record<string, string>>({})
const saving = ref(false)
let revision = 0
let disposed = false
onBeforeUnmount(() => {
  disposed = true
  revision++
})

const LABELS: Record<string, string> = { waiting: 'Waiting', running: 'Running', done: 'Completed', failed: 'Failed', stopped: 'Stopped', skipped: 'Skipped' }
function statusLabel(s: string): string {
  return LABELS[s] || s
}

const IDENTITY: Row[] = [
  { key: 'enabled', label: 'Enabled', kind: 'bool' },
  { key: 'stage', label: 'Stage', kind: 'number' },
  { key: 'id', label: 'ID', kind: 'text' },
  { key: 'task_name', label: 'Task Name', kind: 'text' },
  { key: 'depends_on', label: 'Depends On', kind: 'text' },
  { key: 'extra_args', label: '魔法参数', kind: 'text' },
]

const APP_PATH: Row = { key: 'app_path', label: 'App Path', kind: 'file' }
const DIRS: Row[] = [
  { key: 'config_dir', label: 'Config Dir', kind: 'dir' },
  { key: 'input_dir', label: 'Input Dir', kind: 'dir' },
  { key: 'data_dir', label: 'Data Dir', kind: 'dir' },
  { key: 'output_dir', label: 'Output Dir', kind: 'dir' },
]
const FILES: Row[] = [
  { key: 'config_file', label: 'Config File', kind: 'file' },
  { key: 'input_file', label: 'Input File', kind: 'file' },
  { key: 'output_file', label: 'Output File', kind: 'file' },
]

const ALL_FIELDS = [...IDENTITY, APP_PATH, ...DIRS, ...FILES]

watch(() => props.task, (task, previous) => {
  if (JSON.stringify(task) === JSON.stringify(previous)) return
  revision++
  originalId.value = task.id
  form.enabled = task.enabled
  form.stage = task.stage
  form.source = task.source || ''
  for (const row of ALL_FIELDS) {
    if (row.kind !== 'bool' && row.kind !== 'number') form[row.key] = task[row.key] || ''
  }
  error.value = ''
  for (const key of Object.keys(fieldErrors)) delete fieldErrors[key]
}, { flush: 'sync' })

const dirty = computed(() => {
  return ALL_FIELDS.some(({ key }) => String(form[key] ?? '') !== String(props.task[key] ?? ''))
})
const canSave = computed(() => !props.disabled && !saving.value && (!!props.draft || dirty.value))

function str(key: Row['key']): string {
  return String(form[key] ?? '')
}
function onFieldInput(key: StringField, e: Event) {
  form[key] = (e.target as HTMLInputElement).value
}
function onEnabledChange(e: Event) {
  form.enabled = (e.target as HTMLInputElement).checked
}
function onStageInput(e: Event) {
  form.stage = Number((e.target as HTMLInputElement).value) || 0
}

function allowsMissing(key: string): boolean {
  return key === 'data_dir' || key === 'output_dir' || key === 'output_file'
}

async function checkField(row: Row): Promise<boolean> {
  if (row.kind !== 'dir' && row.kind !== 'file') {
    fieldErrors[row.key] = ''
    return true
  }
  const val = str(row.key).trim()
  const fieldRevision = revision
  if (!val) {
    fieldErrors[row.key] = ''
    return true
  }
  try {
    const r = await api.validatePath(val, row.kind === 'dir' ? 'dir' : 'file', !allowsMissing(row.key))
    if (disposed || fieldRevision !== revision || str(row.key).trim() !== val) return false
    fieldErrors[row.key] = r.ok ? '' : r.error
    return r.ok
  } catch (e) {
    if (!disposed && fieldRevision === revision) fieldErrors[row.key] = 'Validation failed: ' + (e as Error).message
    return false
  }
}

function onFieldBlur(row: Row) {
  void checkField(row)
}

async function browse(row: Row) {
  if (props.disabled || saving.value || (row.kind !== 'dir' && row.kind !== 'file')) return
  const browseRevision = revision
  error.value = ''
  try {
    const d = row.kind === 'dir'
      ? await api.browseDir('Select ' + row.label, str(row.key))
      : await api.browseFile('Select ' + row.label, str(row.key))
    if (d.path && !disposed && browseRevision === revision && !props.disabled) {
      form[row.key] = d.path
      void checkField(row)
    }
  } catch (e) {
    error.value = 'Could not open file picker: ' + (e as Error).message
  }
}

async function onSave() {
  if (!canSave.value || disposed) return
  error.value = ''
  if (!form.id.trim() || !form.task_name.trim() || !form.app_path.trim()) {
    error.value = 'ID, task name and application are required.'
    return
  }
  form.stage = Number(form.stage) || 0
  const saveRevision = revision
  saving.value = true
  try {
    const invalid: string[] = []
    for (const row of ALL_FIELDS) {
      if (!(await checkField(row))) invalid.push(row.label)
      if (disposed || saveRevision !== revision || props.disabled) return
    }
    if (invalid.length) {
      error.value = 'Invalid paths: ' + invalid.join(', ')
      return
    }
    emit('save', originalId.value, { ...form })
    originalId.value = form.id
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="graph-detail editing">
    <div class="graph-detail-head">
      <div class="graph-detail-title">
        <strong>{{ form.id || 'New task' }}</strong><span>{{ form.task_name }}</span>
        <span v-if="!draft && statuses[task.id]" class="badge" :class="'badge-' + statuses[task.id]">{{ statusLabel(statuses[task.id]) }}</span>
      </div>
      <div class="graph-detail-actions">
        <template v-if="draft">
          <button type="button" class="sm" @click="emit('close')">Cancel</button>
          <button type="button" class="sm primary" :disabled="!canSave" @click="onSave">Add task</button>
        </template>
        <template v-else>
          <button type="button" class="sm" @click="emit('close')">Close</button>
          <button type="button" class="sm primary" :disabled="!canSave" @click="onSave">Save</button>
        </template>
      </div>
    </div>

    <fieldset class="detail-body" :disabled="disabled || saving">
      <section class="detail-group">
        <h3 class="detail-group-title">Identity</h3>
        <div class="detail-fields identity">
          <div v-for="row in IDENTITY" :key="row.key" class="detail-field">
            <label>{{ row.label }}</label>
            <input v-if="row.kind === 'bool'" type="checkbox" :checked="form.enabled" @change="onEnabledChange" />
            <input v-else-if="row.kind === 'number'" class="detail-input" type="number" :value="form.stage" min="0" step="1" @input="onStageInput" />
            <input v-else class="detail-input" :class="{ invalid: !!fieldErrors[row.key] }" :value="str(row.key)" :spellcheck="false" @input="onFieldInput(row.key, $event)" @blur="onFieldBlur(row)" />
          </div>
        </div>
      </section>

      <section class="detail-group">
        <h3 class="detail-group-title">Paths</h3>
        <div class="detail-fields">
          <div class="detail-field">
            <label>{{ APP_PATH.label }}</label>
            <input class="detail-input" :class="{ invalid: !!fieldErrors[APP_PATH.key] }" :value="str(APP_PATH.key)" :spellcheck="false" @input="onFieldInput(APP_PATH.key, $event)" @blur="onFieldBlur(APP_PATH)" />
            <button type="button" class="detail-browse" title="Browse" @click="browse(APP_PATH)"><FolderOpen :size="12" /></button>
          </div>
        </div>

        <h4 class="detail-subtitle">Dirs</h4>
        <div class="detail-fields compact">
          <div v-for="row in DIRS" :key="row.key" class="detail-field">
            <label>{{ row.label }}</label>
            <input class="detail-input" :class="{ invalid: !!fieldErrors[row.key] }" :value="str(row.key)" :spellcheck="false" @input="onFieldInput(row.key, $event)" @blur="onFieldBlur(row)" />
            <button type="button" class="detail-browse" title="Browse" @click="browse(row)"><FolderOpen :size="12" /></button>
          </div>
        </div>

        <h4 class="detail-subtitle">Files</h4>
        <div class="detail-fields compact">
          <div v-for="row in FILES" :key="row.key" class="detail-field">
            <label>{{ row.label }}</label>
            <input class="detail-input" :class="{ invalid: !!fieldErrors[row.key] }" :value="str(row.key)" :spellcheck="false" @input="onFieldInput(row.key, $event)" @blur="onFieldBlur(row)" />
            <button type="button" class="detail-browse" title="Browse" @click="browse(row)"><FolderOpen :size="12" /></button>
          </div>
        </div>
      </section>
    </fieldset>

    <p v-if="error" class="detail-error" role="alert">{{ error }}</p>
  </div>
</template>
