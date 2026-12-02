<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import type { LogLine } from '../types'
import { Copy, Trash2 } from 'lucide-vue-next'

const props = defineProps<{ logs: LogLine[]; running: boolean }>()
const emit = defineEmits<{ clear: [] }>()

const pane = ref<HTMLElement | null>(null)
const errorsOnly = ref(false)
const autoScroll = ref(true)
const copyStatus = ref('')

const visible = computed(() => {
  if (!errorsOnly.value) return props.logs
  return props.logs.filter((l) => l.level === 'error')
})

watch(
  () => [props.logs[props.logs.length - 1], errorsOnly.value, autoScroll.value],
  async () => {
    if (!autoScroll.value) return
    await nextTick()
    if (pane.value) pane.value.scrollTop = pane.value.scrollHeight
  },
)

async function copyLog() {
  const text = visible.value.map((l) => (l.level === 'event' ? l.text : `[${l.id}] ${l.text}`)).join('\n')
  try {
    await navigator.clipboard.writeText(text)
    copyStatus.value = 'Copied to clipboard'
  } catch (e) {
    copyStatus.value = 'Copy failed: ' + (e as Error).message
  }
}
</script>

<template>
  <section class="log" aria-labelledby="log-title">
    <div class="log-bar">
      <h2 id="log-title">Execution log <span class="count">{{ logs.length }}</span></h2>
      <span class="log-live" v-if="running">LIVE</span>
      <div class="log-controls">
        <label><input type="checkbox" v-model="errorsOnly" /> Errors only</label>
        <label><input type="checkbox" v-model="autoScroll" /> Auto-scroll</label>
        <button class="sm" :disabled="visible.length === 0" @click="copyLog()"><Copy :size="14" /> Copy</button>
        <button class="sm" :disabled="logs.length === 0" @click="emit('clear'); copyStatus = ''"><Trash2 :size="14" /> Clear</button>
      </div>
    </div>
    <p v-if="copyStatus" class="copy-status" role="status">{{ copyStatus }}</p>
    <div ref="pane" class="log-pane" tabindex="0" aria-label="Execution output">
      <div v-if="visible.length === 0" class="log-empty"><span class="terminal-prompt" aria-hidden="true">&gt;_</span><strong>{{ errorsOnly ? 'No errors to display' : 'Waiting for your next run' }}</strong><span>{{ errorsOnly ? 'Error output will appear here.' : 'Task output and run events will stream here in real time.' }}</span></div>
      <div v-for="(l, i) in visible" :key="i" :class="['log-line', l.level]">
        <template v-if="l.level === 'event'">{{ l.text }}</template>
        <template v-else><span class="task">[{{ l.id }}]</span>{{ l.text }}</template>
      </div>
    </div>
  </section>
</template>
