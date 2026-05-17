import client from './client'
import type { Task, TaskStatus, TaskPriority } from '@/types'

export interface TaskFilter {
  status?: TaskStatus
  assignee?: string
}

export interface CreateTaskData {
  title: string
  description?: string
  priority?: TaskPriority
  assignee_id?: string
  due_date?: string
}

export interface UpdateTaskData {
  title?: string
  description?: string
  status?: TaskStatus
  priority?: TaskPriority
  assignee_id?: string | null
  due_date?: string | null
}

export const getTasks = (projectId: string, filter?: TaskFilter) => {
  const params = new URLSearchParams()
  if (filter?.status) params.set('status', filter.status)
  if (filter?.assignee) params.set('assignee', filter.assignee)
  return client
    .get<{ tasks: Task[] }>(`/projects/${projectId}/tasks`, { params })
    .then((r) => r.data.tasks)
}

export const createTask = (projectId: string, data: CreateTaskData) =>
  client.post<Task>(`/projects/${projectId}/tasks`, data).then((r) => r.data)

export const updateTask = (taskId: string, data: UpdateTaskData) =>
  client.patch<Task>(`/tasks/${taskId}`, data).then((r) => r.data)

export const deleteTask = (taskId: string) =>
  client.delete(`/tasks/${taskId}`)
