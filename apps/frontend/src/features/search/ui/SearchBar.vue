<script setup lang="ts">
import { ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'

const emit = defineEmits<{
  (e: 'search', query: string): void
}>()

const query = ref('')

const debouncedSearch = useDebounceFn((q: string) => {
  emit('search', q)
}, 300)

watch(query, (newVal) => {
  debouncedSearch(newVal)
})
</script>

<template>
  <div class="relative">
    <div class="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none">
        <svg class="w-4 h-4 text-gray-500" aria-hidden="true" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 20 20">
            <path stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="m19 19-4-4m0-7A7 7 0 1 1 1 8a7 7 0 0 1 14 0Z"/>
        </svg>
    </div>
    <input 
      v-model="query" 
      type="search" 
      class="block w-full p-2 pl-10 text-sm text-gray-100 border border-cyan-900/30 rounded bg-gray-900/50 focus:ring-cyan-500 focus:border-cyan-500 placeholder-gray-500 transition-colors" 
      placeholder="SEARCH TASKS..." 
      required
    >
  </div>
</template>
