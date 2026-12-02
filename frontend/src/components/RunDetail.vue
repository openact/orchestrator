<script setup lang="ts">
import { computed } from 'vue'
import type { RunRecord, RunTask } from '../types'

const props = defineProps<{ run: RunRecord; log: string }>()
const emit = defineEmits<{ back: [] }>()

const stageGroups = computed(() => {
  const map = new Map<number, RunTask[]>()
  for (const t of props.run.tasks) {
    if (!map.has(t.stage)) map.set(t.stage, [])
    map.get(t.stage)!.push(t)
  }
  return [...map.entries()].sort((a, b) => a[0] - b[0])
})

const totalMs = computed(() => Math.max(props.run.durationSecs * 1000, 1))
const runStart = computed(() => new Date(props.run.start).getTime())

function leftPct(t: RunTask): number {
  const s = new Date(t.start).getTime() - runStart.value
  return Math.max(0, (s / totalMs.value) * 100)
}
function widthPct(t: RunTask): number {
  const total = Math.max(props.run.durationSecs, 0.001)
  return Math.max((t.durationSecs / total) * 100, 0.6)
}
function dur(s: number): string {
  return s.toFixed(1) + 's'
}
function fmt(t: string): string {
  const d = new Date(t)
  return isNaN(d.getTime()) ? t : d.toLocaleString()
}
</script>

<template>
  <section class="card run-detail" aria-labelledby="detail-title">
    <div class="section-head">
      <div>
        <h1 id="detail-title">Run <span class="count">{{ run.total }}</span></h1>
        <p>{{ fmt(run.start) }} · {{ dur(run.durationSecs) }} · <b :class="{ fail: run.failed > 0 }">{{ run.failed }} failed</b><span v-if="run.operator"> · by {{ run.operator }}</span></p>
      </div>
      <button class="sm" @click="emit('back')">← Back to history</button>
    </div>
    <div class="timeline">
      <div v-for="[stage, tasks] in stageGroups" :key="stage" class="tl-stage">
        <div class="tl-stage-label">Stage {{ stage }}</div>
        <div v-for="t in tasks" :key="t.id" class="tl-row">
          <div class="tl-name" :title="t.name"><code>{{ t.id }}</code><span>{{ t.name }}</span></div>
          <div class="tl-track">
            <div class="tl-bar" :class="t.status" :style="{ left: leftPct(t) + '%', width: widthPct(t) + '%' }" :title="`${t.id} · ${t.status} · ${dur(t.durationSecs)}`"></div>
          </div>
          <div class="tl-dur">{{ dur(t.durationSecs) }}</div>
        </div>
      </div>
    </div>
    <div class="log run-log">
      <div class="log-bar"><h2>Log</h2></div>
      <pre class="run-log-pre">{{ log }}</pre>
    </div>
  </section>
</template>
