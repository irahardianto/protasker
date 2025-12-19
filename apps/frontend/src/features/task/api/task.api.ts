import type { Task, CreateTaskParams } from '../domain/task.types'

const BASE_URL = 'http://localhost:4000'

const getToken = () => localStorage.getItem('token') || 'dummy-token'

export async function createTask(params: CreateTaskParams): Promise<Task> {
  const res = await fetch(`${BASE_URL}/tasks`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${getToken()}`
    },
    body: JSON.stringify(params)
  })
  if (!res.ok) throw new Error('Failed to create task')
  const data = await res.json()
  return mapTask(data)
}

export async function listTasks(): Promise<{tasks: Task[]}> {
    const res = await fetch(`${BASE_URL}/tasks`, {
      headers: {
        'Authorization': `Bearer ${getToken()}`
      }
    })
    if (!res.ok) throw new Error('Failed to list tasks')
    const data = await res.json()
    return { tasks: data.tasks.map(mapTask) }
}

export async function searchTasks(query: string): Promise<{tasks: Task[]}> {
    const res = await fetch(`${BASE_URL}/tasks/search?q=${encodeURIComponent(query)}`, {
      headers: {
        'Authorization': `Bearer ${getToken()}`
      }
    })
    if (!res.ok) throw new Error('Failed to search tasks')
    const data = await res.json()
    return { tasks: data.tasks.map(mapTask) }
}

function mapTask(data: Record<string, unknown>): Task {
    return {
        ...(data as unknown as Task),
        listId: data.list_id as string | undefined,
        dueDate: data.due_date as string | undefined,
        tagIds: data.tag_ids as string[] | undefined
    }
}

export async function updateTask(id: string, patch: Partial<Task>): Promise<Task> {
    const payload: any = { ...patch }
    if (patch.tagIds) {
        payload.tag_ids = patch.tagIds
        delete payload.tagIds
    }
    
    const res = await fetch(`${BASE_URL}/tasks/${id}`, {
        method: 'PATCH',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${getToken()}`
        },
        body: JSON.stringify(payload)
    })
    if (!res.ok) throw new Error('Failed to update task')
    return Promise.resolve({ ...patch, id } as Task)
}
