import { setActivePinia, createPinia } from 'pinia'
import { useAuthStore } from './auth.store'
import { describe, it, expect, vi } from 'vitest'

describe('Auth Store', () => {
  it('updates state on login', async () => {
    setActivePinia(createPinia())
    const store = useAuthStore()
    
    // Mock API
    vi.mock('../api/auth.api', () => ({
      login: vi.fn().mockResolvedValue({ token: '123' })
    }))

    await store.login('test@test.com', 'pass')
    expect(store.isAuthenticated).toBe(true)
  })
})
