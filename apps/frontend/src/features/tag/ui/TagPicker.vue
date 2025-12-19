<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Combobox,
  ComboboxInput,
  ComboboxOptions,
  ComboboxOption,
} from '@headlessui/vue'
import { useTagStore } from '../domain/tag.store'

const props = defineProps<{
  modelValue: string[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string[]): void
}>()

const store = useTagStore()
const query = ref('')

onMounted(() => {
    if (store.tags.length === 0) store.fetchTags()
})

const filteredTags = computed(() =>
  query.value === ''
    ? store.tags
    : store.tags.filter((tag) =>
        tag.name.toLowerCase().includes(query.value.toLowerCase())
      )
)

async function onSelect(value: any) {
    // Value will be the selected Tag object or new string if we allowed custom
    // But Combobox v-model usually handles the array if multiple=true
}

function toggleTag(tagId: string) {
    const newTags = props.modelValue.includes(tagId)
        ? props.modelValue.filter(id => id !== tagId)
        : [...props.modelValue, tagId]
    emit('update:modelValue', newTags)
}

function createTag() {
    if (!query.value) return
    store.addTag(query.value).then((newTag) => {
        emit('update:modelValue', [...props.modelValue, newTag.id])
        query.value = ''
    })
}
</script>

<template>
  <div class="relative w-full">
    <Combobox :modelValue="modelValue" multiple>
      <div class="relative w-full cursor-default overflow-hidden rounded bg-[#0f0f0f] text-left border border-gray-800 focus-within:border-cyan-500/50 sm:text-sm">
        <ComboboxInput
          class="w-full border-none py-2 pl-3 pr-10 text-sm leading-5 text-gray-100 bg-transparent focus:ring-0 placeholder-gray-600"
          :displayValue="(tags: any) => tags.length + ' tags selected'"
          @change="query = $event.target.value"
          placeholder="Add tags..."
          @keyup.enter="createTag"
        />
      </div>
      <ComboboxOptions 
        v-if="filteredTags.length > 0 || query.length > 0"
        class="absolute mt-1 max-h-60 w-full overflow-auto rounded-md bg-[#1a1a1a] py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm z-50 border border-gray-700"
      >
        <ComboboxOption
          v-if="query.length > 0 && !filteredTags.some(t => t.name.toLowerCase() === query.toLowerCase())"
          :value="{ id: 'new', name: query }"
          class="relative cursor-pointer select-none py-2 pl-4 pr-4 text-cyan-400 hover:bg-cyan-900/20"
          @click="createTag"
        >
            Create "{{ query }}"
        </ComboboxOption>

        <ComboboxOption
          v-for="tag in filteredTags"
          as="template"
          :key="tag.id"
          :value="tag"
          v-slot="{ selected, active }"
        >
          <li
            class="relative cursor-pointer select-none py-2 pl-10 pr-4"
            :class="{
              'bg-cyan-900/20 text-white': active,
              'text-gray-300': !active,
            }"
            @click="toggleTag(tag.id)"
          >
            <span
              class="block truncate"
              :class="{ 'font-medium': selected, 'font-normal': !selected }"
            >
              {{ tag.name }}
            </span>
            <span
              v-if="modelValue.includes(tag.id)"
              class="absolute inset-y-0 left-0 flex items-center pl-3 text-cyan-400"
            >
              ✓
            </span>
          </li>
        </ComboboxOption>
      </ComboboxOptions>
    </Combobox>
    
    <!-- Selected Tags Display -->
    <div class="flex flex-wrap gap-2 mt-2">
        <span 
            v-for="tagId in modelValue" 
            :key="tagId"
            class="px-2 py-0.5 text-xs rounded bg-cyan-900/30 text-cyan-200 border border-cyan-900/50 flex items-center gap-1"
        >
            {{ store.tags.find(t => t.id === tagId)?.name || 'Unknown' }}
            <button @click="toggleTag(tagId)" class="hover:text-white">&times;</button>
        </span>
    </div>
  </div>
</template>
