<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import type { LogLine } from '../types'

const props = defineProps<{ logs: LogLine[] }>()
const emit = defineEmits<{ clear: [] }>()

const pane = ref<HTMLElement | null>(null)
const errorsOnly = ref(false)
const autoScroll = ref(true)

const visible = computed(() => {
  if (!errorsOnly.value) return props.logs
  return props.logs.filter((l) => l.level === 'error')
})

watch(
  () => props.logs.length,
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
  } catch {
    /* clipboard unavailable */
  }
}
</script>

<template>
  <div class="log">
    <div class="log-bar">
      <span class="title">Log</span>
      <label><input type="checkbox" v-model="errorsOnly" /> Errors only</label>
      <label><input type="checkbox" v-model="autoScroll" /> Auto-scroll</label>
      <button class="sm" @click="copyLog()">⧉ Copy</button>
      <button class="sm" @click="emit('clear')">✕ Clear</button>
    </div>
    <div ref="pane" class="log-pane">
      <div v-for="(l, i) in visible" :key="i" :class="['log-line', l.level]">
        <template v-if="l.level === 'event'">{{ l.text }}</template>
        <template v-else><span class="task">[{{ l.id }}]</span>{{ l.text }}</template>
      </div>
    </div>
  </div>
</template>
