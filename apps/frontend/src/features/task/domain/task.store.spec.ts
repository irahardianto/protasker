import { setActivePinia, createPinia } from 'pinia'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { useTaskStore } from './task.store'
import type { Task } from './task.types'

vi.mock('../api/task.api', () => ({
    createTask: vi.fn((params) => Promise.resolve({ 
        id: 'real-id', 
        title: params.title, 
        status: 'TODO',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
    })),
    updateTask: vi.fn(),
    listTasks: vi.fn()
}))

describe('Task Store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('adds task optimistically', async () => {
    const store = useTaskStore()
    
    await store.addTask('New Task')
    expect(store.tasks).toHaveLength(1)
    expect(store.tasks[0]!.title).toBe('New Task')
    expect(store.tasks[0]!.status).toBe('TODO')
  })

  it('toggles task status optimistically', async () => {
    const store = useTaskStore()
    const task: Task = {
        id: '1', title: 'Test', status: 'TODO', 
        createdAt: new Date().toISOString(), updatedAt: new Date().toISOString(), 
        priority: 0, description: ''
    }
    store.tasks.push(task)
    
    await store.toggleTask('1')
    expect(store.tasks[0]!.status).toBe('DONE')
  })
})
