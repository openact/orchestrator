<script setup lang="ts">
import type { RunRecord } from '../types'
import { RefreshCw, Trash2 } from 'lucide-vue-next'

defineProps<{ runs: RunRecord[] }>()
const emit = defineEmits<{ open: [run: RunRecord], remove: [run: RunRecord], refresh: [] }>()

function fmt(t: string): string {
  const d = new Date(t)
  return isNaN(d.getTime()) ? t : d.toLocaleString()
}
function dur(s: number): string {
  return s.toFixed(1) + 's'
}
function basename(p: string): string {
  return p.split(/[\\/]/).pop() || p
}
</script>

<template>
  <section class="card runs-card" aria-labelledby="runs-title">
    <div class="section-head">
      <div><h1 id="runs-title">Run history <span class="count">{{ runs.length }}</span></h1><p>Completed runs, newest first. Open one to see its timeline and log.</p></div>
      <button class="icon-btn" title="Refresh" @click="emit('refresh')"><RefreshCw :size="14" /></button>
    </div>
    <div v-if="runs.length === 0" class="runs-empty">No runs yet — start a run and it will appear here.</div>
    <div v-else class="run-list">
      <div v-for="r in runs" :key="r.id" class="run-row" role="button" tabindex="0" @click="emit('open', r)" @keydown.enter="emit('open', r)">
        <span class="run-dot" :class="{ failed: r.failed > 0 }" aria-hidden="true"></span>
        <span class="run-time">{{ fmt(r.start) }}</span>
        <span class="run-tasklist" :title="r.tasklist">{{ basename(r.tasklist) }}</span>
        <span class="run-counts"><b>{{ r.total }}</b> tasks · <b :class="{ fail: r.failed > 0 }">{{ r.failed }}</b> failed</span>
        <span class="run-dur">{{ dur(r.durationSecs) }}</span>
        <button class="icon-btn danger" title="Delete run" @click.stop="emit('remove', r)"><Trash2 :size="14" /></button>
      </div>
    </div>
  </section>
</template>
