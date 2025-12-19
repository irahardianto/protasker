<template>
  <div class="relative">
    <div class="absolute inset-y-0 left-0 flex items-center pl-4 pointer-events-none">
        <span class="font-['Teko'] text-cyan-600 text-xl">></span>
    </div>
    <input 
        v-model="title" 
        @keyup.enter="submit"
        class="w-full bg-[#0a0a0a] border border-cyan-900/30 text-xl text-gray-100 px-10 py-4 outline-none placeholder-gray-700 font-['Barlow'] focus:border-cyan-500/50 focus:bg-[#0f0f0f] transition-all duration-300"
        placeholder="INPUT NEW DIRECTIVE..."
    />
    <div class="absolute inset-x-0 bottom-0 h-0.5 bg-gradient-to-r from-transparent via-cyan-900/0 to-transparent transition-all duration-500 opacity-0 input-glow"></div>
  </div>
</template>

<style scoped>
input:focus ~ .input-glow {
    opacity: 1;
    background: linear-gradient(90deg, transparent 0%, rgba(6, 182, 212, 0.5) 50%, transparent 100%);
}
</style>

<script setup lang="ts">
import { ref } from 'vue'
import { useTaskStore } from '../domain/task.store'
import * as chrono from 'chrono-node'

const store = useTaskStore()
const title = ref('')

function submit() {
  if (!title.value.trim()) return

  const results = chrono.parse(title.value)
  let cleanTitle = title.value
  let dueDate: string | undefined

  if (results.length > 0) {
    const result = results[0]
    dueDate = result.start.date().toISOString()
    cleanTitle = title.value.replace(result.text, '').trim()
  }

  store.addTask(cleanTitle, dueDate)
  title.value = ''
}
</script>
