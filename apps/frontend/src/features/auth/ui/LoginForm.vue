<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '../domain/auth.store'
const email = ref('')
const password = ref('')
const store = useAuthStore()
</script>
<template>
  <form @submit.prevent="store.login(email, password)">
    <input v-model="email" type="email" required />
    <input v-model="password" type="password" required />
    <button type="submit">Login</button>
  </form>
</template>
