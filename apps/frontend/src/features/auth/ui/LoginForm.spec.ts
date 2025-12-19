import { mount } from '@vue/test-utils'
import LoginForm from './LoginForm.vue'
import { describe, it, expect, vi } from 'vitest'
import { createTestingPinia } from '@pinia/testing'
import { useAuthStore } from '../domain/auth.store'

describe('LoginForm', () => {
  it('calls login on submit', async () => {
    const wrapper = mount(LoginForm, {
        global: { plugins: [createTestingPinia({ createSpy: vi.fn })] } 
    })
    const store = useAuthStore()
    
    await wrapper.find('input[type="email"]').setValue('a@b.com')
    await wrapper.find('input[type="password"]').setValue('pass')
    await wrapper.find('form').trigger('submit')
    
    expect(store.login).toHaveBeenCalledWith('a@b.com', 'pass')
  })
})
