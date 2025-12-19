export interface Task {
  id: string
  listId?: string
  title: string
  description: string
  status: 'TODO' | 'DONE'
  priority: number
  dueDate?: string
  tagIds?: string[]
  createdAt: string
  updatedAt: string
}

export interface CreateTaskParams {
  title: string
  list_id?: string
  due_date?: string
}
