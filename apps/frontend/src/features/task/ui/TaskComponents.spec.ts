import { mount } from '@vue/test-utils'
import { describe, it, expect, vi } from 'vitest'
import { createTestingPinia } from '@pinia/testing'
import TaskInput from './TaskInput.vue'
import TaskItem from './TaskItem.vue'
import { useTaskStore } from '../domain/task.store'
import type { Task } from '../domain/task.types'

describe('TaskInput', () => {
  it('emits submit event and calls store', async () => {
    const wrapper = mount(TaskInput, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn })]
      }
    })
    const store = useTaskStore()
    const input = wrapper.find('input')
    await input.setValue('New Task')
    await input.trigger('keyup.enter')

    expect(store.addTask).toHaveBeenCalledWith('New Task', undefined)
    expect(input.element.value).toBe('')
  })

  it('parses date from input', async () => {
    const wrapper = mount(TaskInput, {
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn })]
      }
    })
    const store = useTaskStore()
    const input = wrapper.find('input')
    
    await input.setValue('Call Mom tomorrow')
    await input.trigger('keyup.enter')

    // expect.any(String) because the exact ISO string depends on current time
    expect(store.addTask).toHaveBeenCalledWith('Call Mom', expect.any(String))
  })
})

describe('TaskItem', () => {
  it('toggles status on click', async () => {
    const task: Task = { 
        id: '1', title: 'Task', status: 'TODO',
        priority: 0, description: '',
        createdAt: '', updatedAt: ''
    }
    const wrapper = mount(TaskItem, {
      props: { task },
      global: {
        plugins: [createTestingPinia({ createSpy: vi.fn })]
      }
    })
    const store = useTaskStore()
    const checkbox = wrapper.find('input[type="checkbox"]')
    await checkbox.setValue(true)

    expect(store.toggleTask).toHaveBeenCalledWith('1')
  })
})
