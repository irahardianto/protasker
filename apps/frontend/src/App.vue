<script setup lang="ts">
import { RouterView, useRoute } from 'vue-router'
import CommanderLayout from './layouts/CommanderLayout.vue'
import SidebarList from './features/list/ui/SidebarList.vue'
import SearchBar from './features/search/ui/SearchBar.vue'
import CommandPalette from './features/command/ui/CommandPalette.vue'
import { useCommandRegistry } from './features/command/composables/useCommandRegistry'
import { onMounted, computed, watch } from 'vue'
import { useTaskStore } from './features/task/domain/task.store'
import { useListStore } from './features/list/domain/list.store'
import TaskDetail from './features/task/ui/TaskDetail.vue'

const { register } = useCommandRegistry()
const taskStore = useTaskStore()
const listStore = useListStore()
const route = useRoute()

const isPublicPage = computed(() => {
  return ['/login', '/register'].includes(route.path)
})

function onSearch(query: string) {
  taskStore.searchTasks(query)
}

async function fetchData() {
  if (!isPublicPage.value && localStorage.getItem('token')) {
    await Promise.all([
      listStore.fetchLists(),
      taskStore.searchTasks('')
    ])
  }
}

onMounted(() => {
  register({
    id: 'toggle-dark',
    name: 'Toggle Dark Mode',
    action: () => document.documentElement.classList.toggle('dark'),
    shortcut: ['Cmd', 'D']
  })
  fetchData()
})

watch(isPublicPage, (isPublic) => {
  if (!isPublic) {
    fetchData()
  }
})
</script>

<template>
  <CommandPalette />
  
  <div v-if="isPublicPage" class="bg-[#050505] min-h-screen text-gray-100 font-['Barlow']">
     <RouterView />
  </div>

  <CommanderLayout v-else :is-details-open="!!taskStore.selectedTaskId">
    <template #sidebar>
      <SidebarList />
    </template>

    <template #header>
      <div class="p-4 border-b border-cyan-900/30 sticky top-0 bg-[#0a0a0a]/95 backdrop-blur z-20">
        <SearchBar @search="onSearch" />
      </div>
    </template>
    
    <RouterView />
    
    <template #details>
      <TaskDetail />
    </template>
  </CommanderLayout>
</template>

<style>
</style>
