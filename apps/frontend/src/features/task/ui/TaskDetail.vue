<script setup lang="ts">
import { useTaskStore } from '../domain/task.store'
import { computed, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import TagPicker from '../../tag/ui/TagPicker.vue'

const store = useTaskStore()
const task = computed(() => store.activeTask)

// Local state for edits to avoid jitter
const description = ref('')
const tagIds = ref<string[]>([])

// Sync local state when task changes
watch(task, (newTask) => {
    if (newTask) {
        description.value = newTask.description || ''
        tagIds.value = newTask.tagIds || []
    }
}, { immediate: true })

const saveDescription = useDebounceFn((val: string) => {
    if (task.value && val !== task.value.description) {
        store.updateTask(task.value.id, { description: val })
    }
}, 500)

const updateTags = (newTags: string[]) => {
    tagIds.value = newTags
    if (task.value) {
        store.updateTask(task.value.id, { tagIds: newTags })
    }
}

function close() {
  store.selectTask(null)
}
</script>

<template>
  <div v-if="task" class="h-full flex flex-col font-['Barlow'] text-gray-100">
    <!-- Header -->
    <div class="p-6 border-b border-cyan-900/30 flex justify-between items-start">
      <div>
        <h2 class="font-['Teko'] text-3xl text-cyan-400 tracking-wide uppercase leading-none">{{ task.title }}</h2>
        <div class="mt-2 flex items-center gap-2 text-sm text-gray-500 font-mono">
            <span>ID: {{ task.id }}</span>
            <span v-if="task.dueDate" class="text-cyan-600 px-2 py-0.5 border border-cyan-900/30 rounded">Due: {{ new Date(task.dueDate).toLocaleDateString() }}</span>
        </div>
      </div>
      <button @click="close" class="text-gray-500 hover:text-cyan-400 transition-colors text-xl leading-none">&times;</button>
    </div>

    <!-- Body -->
    <div class="flex-1 p-6 overflow-y-auto space-y-6">
      
      <!-- Status -->
      <div>
        <label class="text-xs uppercase tracking-widest text-gray-600 block mb-2">Status</label>
        <span 
            class="px-3 py-1 text-sm font-bold tracking-wide rounded border"
            :class="task.status === 'DONE' ? 'bg-green-900/20 text-green-400 border-green-900/50' : 'bg-cyan-900/20 text-cyan-400 border-cyan-900/50'"
        >
            {{ task.status }}
        </span>
      </div>

      <!-- Tags -->
      <div>
        <label class="text-xs uppercase tracking-widest text-gray-600 block mb-2">Tags</label>
        <TagPicker :model-value="tagIds" @update:model-value="updateTags" />
      </div>

      <!-- Description -->
      <div class="flex-1 flex flex-col min-h-0">
        <label class="text-xs uppercase tracking-widest text-gray-600 block mb-2">Description</label>
        <textarea 
            v-model="description"
            @input="saveDescription(description)"
            class="w-full flex-1 bg-[#0f0f0f] p-4 rounded border border-gray-800 text-gray-300 leading-relaxed resize-none focus:border-cyan-500/50 focus:outline-none transition-colors font-mono text-sm"
            placeholder="Add a description..."
        ></textarea>
      </div>
      
    </div>
  </div>
  <div v-else class="h-full flex items-center justify-center text-gray-600 italic">
    Select a task to view details.
  </div>
</template>
