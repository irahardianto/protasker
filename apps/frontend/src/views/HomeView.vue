<script setup lang="ts">
import TaskInput from '@/features/task/ui/TaskInput.vue'
import TaskList from '@/features/task/ui/TaskList.vue'
import { useRouter } from 'vue-router'

const router = useRouter()
function logout() {
    localStorage.removeItem('token')
    router.push('/login')
}
</script>

<template>
    <div class="container mx-auto p-4 max-w-3xl">
      <header class="flex justify-between items-end mb-12 border-b border-cyan-900/30 pb-4 mt-8">
        <div>
            <h1 class="font-['Teko'] text-6xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-cyan-400 to-cyan-700 uppercase tracking-wider leading-none">ProTasker</h1>
            <p class="font-['Barlow'] text-cyan-800 tracking-[0.3em] text-xs mt-1">TACTICAL OPERATION INTERFACE v2.0</p>
        </div>
        <button @click="logout" class="font-['Teko'] text-cyan-700 hover:text-cyan-400 uppercase tracking-widest text-lg transition-colors mb-1">
            [ Terminate Session ]
        </button>
      </header>
      
      <div class="mb-12">
        <TaskInput />
      </div>

      <div class="border-t border-cyan-900/30 pt-4">
          <TaskList />
      </div>
    </div>
</template>
