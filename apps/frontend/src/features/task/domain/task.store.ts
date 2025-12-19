import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Task } from './task.types'
import * as api from '../api/task.api'
import { useListStore } from '@/features/list/domain/list.store'

export const useTaskStore = defineStore('task', () => {
  const tasks = ref<Task[]>([])
  const selectedTaskId = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  
  const listStore = useListStore()

  // Filter tasks based on selected list
  const filteredTasks = computed(() => {
    if (!listStore.selectedListId) return tasks.value
    return tasks.value.filter(t => t.listId === listStore.selectedListId)
  })

  async function addTask(title: string, dueDate?: string) {
    const listId = listStore.selectedListId || undefined
    const tempId = 'temp-' + Date.now()
    const newTask: Task = {
        id: tempId,
        title,
        status: 'TODO',
        priority: 0,
        description: '',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        listId,
        dueDate
    }
    tasks.value.unshift(newTask)

    try {
        const created = await api.createTask({ title, list_id: listId, due_date: dueDate })
        const index = tasks.value.findIndex(t => t.id === tempId)
        if (index !== -1) {
            tasks.value[index] = { 
              ...created, 
              listId: (created as any).list_id ?? created.listId,
              dueDate: (created as any).due_date ?? created.dueDate 
            }
        }
    } catch (e) {
        tasks.value = tasks.value.filter(t => t.id !== tempId)
        error.value = 'Failed to create task'
        throw e
    }
  }

  async function updateTask(id: string, patch: Partial<Task>) {
    const task = tasks.value.find(t => t.id === id)
    if (!task) return

    // Optimistic update
    const original = { ...task }
    Object.assign(task, patch)

    try {
        await api.updateTask(id, patch)
    } catch (e) {
        Object.assign(task, original) // Revert
        error.value = 'Failed to update task'
        throw e
    }
  }

  async function toggleTask(id: string) {
    const task = tasks.value.find(t => t.id === id)
    if (!task) return
    const newStatus = task.status === 'TODO' ? 'DONE' : 'TODO'
    await updateTask(id, { status: newStatus })
  }

  async function searchTasks(query: string) {
    if (!query.trim()) {
        const res = await api.listTasks()
        tasks.value = res.tasks
        return
    }
    loading.value = true
    try {
        const res = await api.searchTasks(query)
        tasks.value = res.tasks
    } catch (e) {
        error.value = 'Failed to search tasks'
        throw e
    } finally {
        loading.value = false
    }
  }

  function selectTask(id: string | null) {
    selectedTaskId.value = id
  }

  const activeTask = computed(() => tasks.value.find(t => t.id === selectedTaskId.value))

  return { tasks: filteredTasks, allTasks: tasks, loading, error, selectedTaskId, activeTask, addTask, toggleTask, updateTask, searchTasks, selectTask }
})
