<script setup lang="ts">
import { computed } from 'vue'
import type { Task } from '../types'
import { Play, Pencil, Trash2 } from 'lucide-vue-next'

const props = defineProps<{ task: Task; statuses: Record<string, string>; disabled?: boolean }>()
const emit = defineEmits<{ run: [id: string]; edit: [id: string]; remove: [id: string]; close: [] }>()

const LABELS: Record<string, string> = { waiting: 'Waiting', running: 'Running', done: 'Completed', failed: 'Failed', stopped: 'Stopped', skipped: 'Skipped' }
function statusLabel(s: string): string {
  return LABELS[s] || s
}

const rows = computed<[string, string][]>(() => [
  ['Enabled', props.task.enabled ? 'Yes' : 'No'],
  ['Stage', String(props.task.stage)],
  ['ID', props.task.id],
  ['Task Name', props.task.task_name],
  ['Depends On', props.task.depends_on],
  ['App Path', props.task.app_path],
  ['Config Dir', props.task.config_dir],
  ['Input Dir', props.task.input_dir],
  ['Data Dir', props.task.data_dir],
  ['Output Dir', props.task.output_dir],
  ['魔法参数', props.task.extra_args],
  ['Config File', props.task.config_file],
  ['Input File', props.task.input_file],
  ['Output File', props.task.output_file],
  ['Task File', props.task.task_file],
])
const mid = computed(() => Math.ceil(rows.value.length / 2))
const leftRows = computed(() => rows.value.slice(0, mid.value))
const rightRows = computed(() => rows.value.slice(mid.value))
</script>

<template>
  <div class="graph-detail" aria-live="polite">
    <div class="graph-detail-head">
      <div class="graph-detail-title">
        <strong>{{ task.id }}</strong><span>{{ task.task_name }}</span>
        <span v-if="statuses[task.id]" class="badge" :class="'badge-' + statuses[task.id]">{{ statusLabel(statuses[task.id]) }}</span>
      </div>
      <div class="graph-detail-actions">
        <button type="button" class="sm" :disabled="disabled" @click="emit('run', task.id)"><Play :size="13" /> Run</button>
        <button type="button" class="sm" :disabled="disabled" @click="emit('edit', task.id)"><Pencil :size="13" /> Edit</button>
        <button type="button" class="sm danger" :disabled="disabled" @click="emit('remove', task.id)"><Trash2 :size="13" /> Delete</button>
        <button type="button" class="sm" @click="emit('close')">Close</button>
      </div>
    </div>
    <div class="graph-detail-grid">
      <div class="graph-detail-col">
        <template v-for="[label, value] in leftRows" :key="label">
          <span class="graph-detail-label">{{ label }}</span>
          <span class="graph-detail-value" :class="{ empty: !value }">{{ value || '—' }}</span>
        </template>
      </div>
      <div class="graph-detail-col">
        <template v-for="[label, value] in rightRows" :key="label">
          <span class="graph-detail-label">{{ label }}</span>
          <span class="graph-detail-value" :class="{ empty: !value }">{{ value || '—' }}</span>
        </template>
      </div>
    </div>
  </div>
</template>
