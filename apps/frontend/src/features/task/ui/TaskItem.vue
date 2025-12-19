<template>
  <div 
    class="flex items-center gap-4 py-4 px-4 border border-transparent transition-all duration-300 group"
    :class="{
      'hover:border-cyan-900/50 hover:bg-cyan-950/10': !isSelected,
      'ring-1 ring-cyan-500 bg-cyan-950/20': isSelected
    }"
    @click="$emit('select')"
  >
    <div class="relative" @click.stop>
        <input 
        type="checkbox" 
        :checked="task.status === 'DONE'"
        @change="toggle"
        class="peer appearance-none w-5 h-5 border border-gray-600 bg-transparent cursor-pointer checked:border-cyan-500 checked:bg-cyan-500/20 transition-all"
        />
        <div class="absolute inset-0 pointer-events-none opacity-0 peer-checked:opacity-100 flex items-center justify-center text-cyan-400 text-xs">
            ✓
        </div>
    </div>
    
    <span 
        class="font-['Barlow'] tracking-wide text-lg flex-1 transition-all duration-300"
        :class="{'line-through text-gray-600 decoration-cyan-900': task.status === 'DONE', 'text-gray-200 group-hover:text-cyan-100': task.status !== 'DONE'}"
    >
      {{ task.title }}
    </span>

    <div class="opacity-0 group-hover:opacity-100 transition-opacity">
        <span class="font-['Teko'] text-cyan-800 text-sm tracking-widest uppercase border border-cyan-900/30 px-2 py-0.5 rounded-sm">
            ID-{{ task.id.slice(-4) }}
        </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Task } from '../domain/task.types'
import { useTaskStore } from '../domain/task.store'

const props = defineProps<{ task: Task; isSelected?: boolean }>()
const emit = defineEmits<{ (e: 'select'): void }>()
const store = useTaskStore()

function toggle() {
  store.toggleTask(props.task.id)
}
</script>
