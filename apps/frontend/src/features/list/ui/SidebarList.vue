<script setup lang="ts">
import { useListStore } from '../domain/list.store';
import { ref } from 'vue';

const store = useListStore();
const newListName = ref('');
const isCreating = ref(false);

const handleCreate = async () => {
    if (!newListName.value) return;
    await store.addList(newListName.value);
    newListName.value = '';
    isCreating.value = false;
};
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between group px-2">
        <span class="font-['Teko'] text-cyan-800 text-lg tracking-widest uppercase">Projects</span>
        <button @click="isCreating = !isCreating" class="text-xs text-cyan-900 hover:text-cyan-400 font-['Barlow'] uppercase tracking-wider transition-colors">[+] New</button>
    </div>
    
    <div v-if="isCreating" class="mb-2 px-2">
        <input 
            v-model="newListName" 
            @keyup.enter="handleCreate"
            placeholder="PROJECT_NAME..."
            class="w-full bg-[#050505] text-cyan-400 rounded-sm px-3 py-2 text-sm border border-cyan-900/50 focus:outline-none focus:border-cyan-500 font-['Barlow'] tracking-wide placeholder-cyan-900/50"
            autofocus
        />
    </div>

    <ul class="space-y-0.5">
      <!-- All Tasks Option -->
      <li>
        <a href="#" 
           @click.prevent="store.selectList(null)"
           class="flex items-center px-3 py-2 rounded-sm hover:bg-cyan-950/20 text-gray-500 hover:text-cyan-400 transition-all group border-l-2"
           :class="store.selectedListId === null ? 'border-cyan-500 bg-cyan-950/20 text-cyan-400' : 'border-transparent'"
        >
            <span class="w-1.5 h-1.5 rounded-full inline-block mr-3 bg-gray-600 transition-shadow group-hover:shadow-[0_0_5px_gray]"></span>
            <span class="font-['Barlow'] text-sm tracking-wide uppercase">ALL TASKS</span>
        </a>
      </li>

      <li v-for="list in store.lists" :key="list.id">
        <a href="#" 
           @click.prevent="store.selectList(list.id)"
           class="flex items-center px-3 py-2 rounded-sm hover:bg-cyan-950/20 text-gray-500 hover:text-cyan-400 transition-all group border-l-2"
           :class="store.selectedListId === list.id ? 'border-cyan-500 bg-cyan-950/20 text-cyan-400' : 'border-transparent hover:border-cyan-500/50'"
        >
            <span class="w-1.5 h-1.5 rounded-full inline-block mr-3 transition-shadow group-hover:shadow-[0_0_5px_cyan]" :style="{ backgroundColor: list.color || '#0891b2' }"></span>
            <span class="font-['Barlow'] text-sm tracking-wide uppercase">{{ list.title }}</span>
        </a>
      </li>
    </ul>
  </div>
</template>
