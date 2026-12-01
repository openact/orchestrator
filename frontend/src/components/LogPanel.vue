<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import type { LogLine } from '../types'

const props = defineProps<{ logs: LogLine[] }>()
const pane = ref<HTMLElement | null>(null)

watch(
  () => props.logs.length,
  async () => {
    await nextTick()
    if (pane.value) pane.value.scrollTop = pane.value.scrollHeight
  },
)
</script>

<template>
  <div ref="pane" class="log-pane">
    <div v-for="(l, i) in logs" :key="i" :class="['log-line', l.level]">
      <template v-if="l.level === 'event'">{{ l.text }}</template>
      <template v-else><span class="task">[{{ l.id }}]</span>{{ l.text }}</template>
    </div>
  </div>
</template>
