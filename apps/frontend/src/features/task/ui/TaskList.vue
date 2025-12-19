<template>
  <draggable 
    v-model="store.tasks" 
    item-key="id" 
    class="flex flex-col space-y-2"
    ghost-class="opacity-50"
    @change="onChange"
  >
    <template #item="{ element }">
        <TaskItem 
          :task="element" 
          :is-selected="selectedId === element.id"
          :id="`task-${element.id}`"
          @select="store.selectTask(element.id)"
        />
    </template>
  </draggable>
</template>

<script setup lang="ts">
import { useTaskStore } from '../domain/task.store'
import TaskItem from './TaskItem.vue'
import draggable from 'vuedraggable'
import { useKeyboardNavigation } from '../composables/useKeyboardNavigation'
import { computed, watch, nextTick } from 'vue'

const store = useTaskStore()

const taskIds = computed(() => store.tasks.map(t => t.id))
const { selectedId } = useKeyboardNavigation(taskIds, (id) => {
  store.selectTask(id)
})

watch(selectedId, async (id) => {
  if (id) {
    await nextTick()
    const el = document.getElementById(`task-${id}`)
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
    }
  }
})

// eslint-disable-next-line @typescript-eslint/no-unused-vars
const onChange = (_evt: unknown) => {
    // Persist order logic here
    // store.updateOrder()
}
</script>
