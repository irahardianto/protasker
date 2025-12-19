<script setup lang="ts">
import { ref } from 'vue'
// Mock store or prop for now
const name = ref('Current Name')
function update() {
  // Call store update
}
</script>
<template>
  <form @submit.prevent="update">
    <input v-model="name" />
    <button>Save</button>
  </form>
</template>
