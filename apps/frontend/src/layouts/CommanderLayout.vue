<template>
  <div class="flex h-screen bg-[#050505] text-gray-100 overflow-hidden font-['Barlow']">
    <!-- Sidebar -->
    <aside class="w-64 border-r border-cyan-900/30 bg-[#0a0a0a]/95 hidden md:flex flex-col">
      <div class="p-4 border-b border-cyan-900/30">
        <h2 class="font-['Teko'] text-2xl text-cyan-500 tracking-widest uppercase">Command</h2>
      </div>
      <div class="flex-1 overflow-y-auto p-2">
        <slot name="sidebar"></slot>
      </div>
    </aside>
    
    <!-- Main Content -->
    <main class="flex-1 flex flex-col min-w-0 overflow-hidden relative">
      <!-- Background Grid (Moved from HomeView) -->
      <div class="absolute inset-0 bg-[linear-gradient(rgba(6,182,212,0.03)_1px,transparent_1px),linear-gradient(90deg,rgba(6,182,212,0.03)_1px,transparent_1px)] bg-[size:40px_40px] pointer-events-none z-0"></div>
      
      <div class="flex-1 overflow-y-auto relative z-10">
        <slot name="header"></slot>
        <slot></slot>
      </div>
    </main>
    
    <!-- Details Panel (Optional/Collapsible) -->
    <aside 
        class="border-l border-cyan-900/30 bg-[#0a0a0a]/95 hidden lg:block transition-all duration-300 ease-in-out overflow-hidden"
        :class="isDetailsOpen ? 'w-96 opacity-100 translate-x-0' : 'w-0 opacity-0 translate-x-10 border-none'"
    >
      <div class="w-96 h-full">
        <slot name="details"></slot>
      </div>
    </aside>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  isDetailsOpen?: boolean
}>()
</script>
