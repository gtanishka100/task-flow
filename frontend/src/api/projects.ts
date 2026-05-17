import client from './client'
import type { Project, ProjectWithTasks } from '@/types'

export const getProjects = () =>
  client.get<{ projects: Project[] }>('/projects').then((r) => r.data.projects)

export const getProject = (id: string) =>
  client.get<ProjectWithTasks>(`/projects/${id}`).then((r) => r.data)

export const createProject = (data: { name: string; description?: string }) =>
  client.post<Project>('/projects', data).then((r) => r.data)

export const updateProject = (id: string, data: { name?: string; description?: string }) =>
  client.patch<Project>(`/projects/${id}`, data).then((r) => r.data)

export const deleteProject = (id: string) =>
  client.delete(`/projects/${id}`)

export const getProjectStats = (id: string) =>
  client.get(`/projects/${id}/stats`).then((r) => r.data)
