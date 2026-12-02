<script setup lang="ts">
import { ListTodo, Workflow } from 'lucide-vue-next'

defineProps<{ model: 'list' | 'graph' }>()
const emit = defineEmits<{ select: [mode: 'list' | 'graph'] }>()
</script>

<template>
  <div class="view-switch" role="tablist" aria-label="Task view">
    <button type="button" :class="{ active: model === 'list' }" @click="emit('select', 'list')"><ListTodo :size="13" /> List</button>
    <button type="button" :class="{ active: model === 'graph' }" @click="emit('select', 'graph')"><Workflow :size="13" /> Graph</button>
  </div>
</template>
