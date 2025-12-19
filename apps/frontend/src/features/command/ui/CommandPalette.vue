<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Combobox,
  ComboboxInput,
  ComboboxOptions,
  ComboboxOption,
  Dialog,
  DialogPanel,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { useMagicKeys } from '@vueuse/core'
import { useCommandRegistry } from '../composables/useCommandRegistry'

const isOpen = ref(false)
const query = ref('')

const { commands } = useCommandRegistry()

const filteredCommands = computed(() =>
  query.value === ''
    ? commands.value
    : commands.value.filter((command) => {
        return command.name.toLowerCase().includes(query.value.toLowerCase())
      })
)

const { Meta_K, Ctrl_K } = useMagicKeys()

watch([Meta_K, Ctrl_K], ([meta, ctrl]) => {
  if (meta || ctrl) {
    isOpen.value = true
  }
})

function onSelect(command: any) {
  isOpen.value = false
  if (command && typeof command.action === 'function') {
    command.action()
  }
}
</script>

<template>
  <TransitionRoot :show="isOpen" as="template" @after-leave="query = ''">
    <Dialog as="div" class="relative z-50" @close="isOpen = false">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-900/80 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto p-4 sm:p-6 md:p-20">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0 scale-95"
          enter-to="opacity-100 scale-100"
          leave="ease-in duration-200"
          leave-from="opacity-100 scale-100"
          leave-to="opacity-0 scale-95"
        >
          <DialogPanel class="mx-auto max-w-xl transform divide-y divide-gray-100 overflow-hidden rounded-xl bg-gray-800 shadow-2xl ring-1 ring-black/5 transition-all border border-gray-700">
            <Combobox @update:modelValue="onSelect">
              <div class="relative">
                <!-- Search Icon -->
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                   <svg class="h-5 w-5 text-gray-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path fill-rule="evenodd" d="M9 3.5a5.5 5.5 0 100 11 5.5 5.5 0 000-11zM2 9a7 7 0 1112.452 4.391l3.328 3.329a.75.75 0 11-1.06 1.06l-3.329-3.328A7 7 0 012 9z" clip-rule="evenodd" />
                  </svg>
                </div>
                <ComboboxInput
                  class="h-12 w-full border-0 bg-transparent pl-11 pr-4 text-white placeholder:text-gray-400 focus:ring-0 sm:text-sm"
                  placeholder="Type a command or search..."
                  @change="query = $event.target.value"
                  auto-focus
                />
              </div>

              <ComboboxOptions v-if="filteredCommands.length > 0" static class="max-h-72 scroll-py-2 overflow-y-auto py-2 text-sm text-gray-200">
                <ComboboxOption
                  v-for="command in filteredCommands"
                  :key="command.id"
                  :value="command"
                  as="template"
                  v-slot="{ active }"
                >
                  <li :class="['cursor-default select-none px-4 py-2 flex justify-between', active && 'bg-cyan-900/50 text-white']">
                    <span>{{ command.name }}</span>
                    <span v-if="command.shortcut" class="text-xs text-gray-500">{{ command.shortcut.join('+') }}</span>
                  </li>
                </ComboboxOption>
              </ComboboxOptions>

              <p v-if="query !== '' && filteredCommands.length === 0" class="p-4 text-sm text-gray-500">
                No commands found.
              </p>
            </Combobox>
          </DialogPanel>
        </TransitionChild>
      </div>
    </Dialog>
  </TransitionRoot>
</template>
