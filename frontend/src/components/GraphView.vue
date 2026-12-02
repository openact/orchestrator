<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Task } from '../types'
import TaskDetail from './TaskDetail.vue'

const props = defineProps<{ tasks: Task[]; statuses: Record<string, string>; disabled?: boolean }>()
const emit = defineEmits<{ run: [id: string]; edit: [id: string]; remove: [id: string] }>()

const NODE_W = 170
const NODE_H = 34
const COL_W = 220
const ROW_H = 56

// Topological levels: a task without depends_on sits in the level after its
// smallest-stage prerequisites; a task with depends_on sits after those tasks.
const levels = computed(() => {
  const byID = new Map(props.tasks.map((t) => [t.id, t]))
  const indegree = new Map<string, number>()
  const dependents = new Map<string, string[]>()
  for (const t of props.tasks) {
    const deps = (t.depends_on || '').split(';').map((s) => s.trim()).filter((id) => id && byID.has(id))
    indegree.set(t.id, deps.length)
    for (const d of deps) {
      if (!dependents.has(d)) dependents.set(d, [])
      dependents.get(d)!.push(t.id)
    }
  }
  const level = new Map<string, number>()
  let frontier = props.tasks.filter((t) => (indegree.get(t.id) || 0) === 0).map((t) => t.id)
  let li = 0
  while (frontier.length) {
    for (const id of frontier) level.set(id, li)
    const next: string[] = []
    for (const id of frontier) {
      for (const d of dependents.get(id) || []) {
        indegree.set(d, (indegree.get(d) || 0) - 1)
        if (indegree.get(d) === 0) next.push(d)
      }
    }
    frontier = next
    li++
  }
  return level
})

const columns = computed(() => {
  const map = new Map<number, Task[]>()
  for (const t of props.tasks) {
    const lv = levels.value.get(t.id) ?? 0
    if (!map.has(lv)) map.set(lv, [])
    map.get(lv)!.push(t)
  }
  return [...map.entries()].sort((a, b) => a[0] - b[0])
})

const pos = computed(() => {
  const m = new Map<string, { x: number; y: number }>()
  columns.value.forEach(([, tasks], ci) => {
    tasks.forEach((t, ri) => m.set(t.id, { x: 20 + ci * COL_W, y: 24 + ri * ROW_H }))
  })
  return m
})

const edges = computed(() => {
  const es: { x1: number; y1: number; x2: number; y2: number }[] = []
  for (const t of props.tasks) {
    const to = pos.value.get(t.id)
    if (!to) continue
    for (const dep of (t.depends_on || '').split(';').map((s) => s.trim()).filter(Boolean)) {
      const from = pos.value.get(dep)
      if (!from) continue
      es.push({ x1: from.x + NODE_W, y1: from.y + NODE_H / 2, x2: to.x, y2: to.y + NODE_H / 2 })
    }
  }
  return es
})

const canvasW = computed(() => columns.value.length * COL_W + 20)
const canvasH = computed(() => {
  const rows = Math.max(...columns.value.map(([, ts]) => ts.length), 1)
  return rows * ROW_H + 24
})

const ACCENTS = ['var(--primary)', 'var(--accent-mauve)', 'var(--accent-teal)', 'var(--accent-peach)', 'var(--accent-pink)', 'var(--accent-sky)']
function accentFor(level: number | undefined): string {
  return ACCENTS[(level ?? 0) % ACCENTS.length]
}

const selectedId = ref<string | null>(null)
const selected = computed(() => props.tasks.find((t) => t.id === selectedId.value) || null)
</script>

<template>
  <section class="card graph-card" aria-labelledby="graph-title">
    <div class="section-head">
      <div><h1 id="graph-title">Workflow</h1><p>Flows left → right; an arrow points from a prerequisite to its dependent.</p></div>
    </div>
    <div class="graph-scroll">
      <div class="graph-canvas" :style="{ width: canvasW + 'px', height: canvasH + 'px' }">
        <svg class="graph-svg" :width="canvasW" :height="canvasH">
          <line v-for="(e, i) in edges" :key="'e' + i" :x1="e.x1" :y1="e.y1" :x2="e.x2" :y2="e.y2" class="graph-edge" />
        </svg>
        <div v-for="t in tasks" :key="t.id" class="graph-node" :class="{ off: !t.enabled, active: selectedId === t.id }" role="button" tabindex="0"
          :style="{ left: (pos.get(t.id)?.x || 0) + 'px', top: (pos.get(t.id)?.y || 0) + 'px', width: NODE_W + 'px', borderLeftColor: accentFor(levels.get(t.id)) }"
          @click="selectedId = t.id" @keydown.enter="selectedId = t.id" @keydown.space.prevent="selectedId = t.id">
          <code :style="{ color: accentFor(levels.get(t.id)) }">{{ t.id }}</code><span>{{ t.task_name }}</span>
        </div>
      </div>
    </div>

    <TaskDetail v-if="selected" :task="selected" :statuses="statuses" :disabled="disabled"
      @run="emit('run', $event)" @edit="emit('edit', $event)" @remove="emit('remove', $event)" @close="selectedId = null" />
  </section>
</template>
