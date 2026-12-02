<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import type { Task } from '../types'
import { X, Plus } from 'lucide-vue-next'

const props = defineProps<{ tasks: Task[] }>()
const emit = defineEmits<{ expand: [tasks: Task[]]; cancel: [] }>()

const dialog = ref<HTMLDialogElement | null>(null)
const error = ref('')
const baseId = ref('')
const dims = reactive<{ name: string; values: string }[]>([])

onMounted(() => dialog.value?.showModal())

const base = computed(() => props.tasks.find((t) => t.id === baseId.value) || null)

function addDim() {
  dims.push({ name: '', values: '' })
}
function removeDim(i: number) {
  dims.splice(i, 1)
}

const parsed = computed(() =>
  dims
    .map((d) => ({ name: d.name.trim(), values: d.values.split(/[,;，；]/).map((s) => s.trim()).filter(Boolean) }))
    .filter((d) => d.name && d.values.length > 0),
)

const count = computed(() => parsed.value.reduce((a, d) => a * d.values.length, 1))

function cartesian(arrays: string[][]): string[][] {
  return arrays.reduce<string[][]>((acc, arr) => {
    const out: string[][] = []
    for (const a of acc) for (const v of arr) out.push([...a, v])
    return out
  }, [[]])
}

function expand() {
  if (!base.value) {
    error.value = 'Pick a base task first.'
    return
  }
  if (parsed.value.length === 0) {
    error.value = 'Add at least one dimension with values.'
    return
  }
  const combos = cartesian(parsed.value.map((d) => d.values))
  const generated: Task[] = combos.map((combo) => {
    const suffix = combo.join('_')
    const magic = parsed.value.map((d, i) => ` --${d.name} ${combo[i]}`).join('')
    const b = base.value!
    return {
      ...b,
      id: `${b.id}_${suffix}`,
      output_dir: b.output_dir ? `${b.output_dir}\\${combo.join('\\')}` : '',
      extra_args: ((b.extra_args || '') + magic).trim(),
      enabled: true,
    }
  })
  emit('expand', generated)
}
</script>

<template>
  <dialog ref="dialog" class="matrix-modal" aria-labelledby="matrix-title" @cancel.prevent="emit('cancel')" @click.self="emit('cancel')">
    <form @submit.prevent="expand">
      <header>
        <div><h2 id="matrix-title">Expand matrix</h2><p>Generate tasks from every combination of dimension values.</p></div>
        <button type="button" class="icon-btn quiet" aria-label="Close" @click="emit('cancel')"><X :size="16" /></button>
      </header>
      <div class="body">
        <div class="field">
          <label for="matrix-base">Base task</label>
          <select id="matrix-base" v-model="baseId">
            <option value="" disabled>Pick a task…</option>
            <option v-for="t in tasks" :key="t.id" :value="t.id">{{ t.id }} — {{ t.task_name }}</option>
          </select>
        </div>

        <div class="dims">
          <div v-for="(d, i) in dims" :key="i" class="dim-row">
            <input v-model="d.name" placeholder="dimension (e.g. scenario)" :aria-label="'Dimension name ' + (i + 1)" />
            <input v-model="d.values" placeholder="values, comma separated (e.g. Base, Bull, Bear)" :aria-label="'Dimension values ' + (i + 1)" />
            <button type="button" class="icon-btn quiet" aria-label="Remove dimension" @click="removeDim(i)"><X :size="14" /></button>
          </div>
        </div>
        <button type="button" class="sm" @click="addDim()"><Plus :size="14" /> Add dimension</button>

        <p class="preview">Will generate <b>{{ count }}</b> task(s): <code v-if="base">{{ base.id }}_…</code></p>
        <p v-if="error" class="field-error" role="alert">{{ error }}</p>
      </div>
      <footer>
        <button type="button" @click="emit('cancel')">Cancel</button>
        <button class="primary" type="submit" :disabled="count === 0">Expand {{ count }}</button>
      </footer>
    </form>
  </dialog>
</template>

<style scoped>
.matrix-modal { margin: auto; padding: 0; border: 1px solid var(--border); border-radius: 12px; width: 560px; max-width: calc(100vw - 32px); max-height: 90vh; box-shadow: 0 24px 80px #10204240; background: #fff; overflow: hidden; }
.matrix-modal::backdrop { background: #14213b80; }
form { display: flex; flex-direction: column; max-height: 90vh; }
header { display: flex; align-items: center; justify-content: space-between; padding: 20px 24px; border-bottom: 1px solid var(--border); }
header h2 { font-size: 17px; }
header p { color: var(--text2); margin-top: 5px; font-size: 12px; }
.body { padding: 20px 24px; overflow-y: auto; }
footer { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 24px; background: #f8fafd; border-top: 1px solid var(--border); }
.field { margin-bottom: 16px; }
.field label { display: block; color: var(--text2); font-size: 12px; font-weight: 500; margin-bottom: 6px; }
.field select { width: 100%; }
.dims { display: flex; flex-direction: column; gap: 8px; margin-bottom: 10px; }
.dim-row { display: flex; gap: 8px; }
.dim-row input:first-child { flex: 0 0 140px; }
.dim-row input:nth-child(2) { flex: 1; }
.preview { margin-top: 16px; color: var(--text2); font-size: 12px; }
.preview b { color: var(--text); }
.field-error { margin-top: 12px; color: var(--error); font-size: 12px; }
</style>
