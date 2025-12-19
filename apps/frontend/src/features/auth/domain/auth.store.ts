import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as apiLogin } from '../api/auth.api'

export const useAuthStore = defineStore('auth', () => {
  const isAuthenticated = ref(false)
  async function login(e: string, p: string) {
    await apiLogin(e, p)
    isAuthenticated.value = true
  }
  return { isAuthenticated, login }
})
