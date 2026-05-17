import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Loader2, ArrowLeft, Settings } from 'lucide-react'
import {
  DndContext,
  DragOverlay,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from '@dnd-kit/core'
import { Navbar } from '@/components/Navbar'
import { KanbanColumn } from '@/components/KanbanColumn'
import { TaskCard } from '@/components/TaskCard'
import { TaskModal } from '@/components/TaskModal'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { getProject, deleteProject } from '@/api/projects'
import { deleteTask, updateTask } from '@/api/tasks'
import { getUsers } from '@/api/users'
import { useAuthContext } from '@/hooks/AuthContext'
import type { Task, TaskStatus } from '@/types'

const STATUSES: TaskStatus[] = ['todo', 'in_progress', 'done']

export function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const qc = useQueryClient()
  const { user } = useAuthContext()

  const [showTaskModal, setShowTaskModal] = useState(false)
  const [editingTask, setEditingTask] = useState<Task | null>(null)
  const [initialStatus, setInitialStatus] = useState<TaskStatus>('todo')
  const [activeTask, setActiveTask] = useState<Task | null>(null)
  const [taskToDelete, setTaskToDelete] = useState<Task | null>(null)
  const [showDeleteProject, setShowDeleteProject] = useState(false)
  const [assigneeFilter, setAssigneeFilter] = useState<string>('')

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 5 } })
  )

  const { data: project, isLoading, isError } = useQuery({
    queryKey: ['project', id],
    queryFn: () => getProject(id!),
    enabled: !!id,
  })

  const { data: users } = useQuery({
    queryKey: ['users'],
    queryFn: getUsers,
  })

  const deleteProjMutation = useMutation({
    mutationFn: () => deleteProject(id!),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate('/projects')
    },
  })

  const deleteTaskMutation = useMutation({
    mutationFn: (taskId: string) => deleteTask(taskId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['project', id] }),
  })

  const updateStatusMutation = useMutation<Task, unknown, { taskId: string; status: TaskStatus }>({
    mutationFn: ({ taskId, status }) =>
      updateTask(taskId, { status }),
    onMutate: async ({ taskId, status }) => {
      await qc.cancelQueries({ queryKey: ['project', id] })
      const prev = qc.getQueryData(['project', id])
      qc.setQueryData(['project', id], (old: any) => ({
        ...old,
        tasks: old.tasks.map((t: Task) => t.id === taskId ? { ...t, status } : t),
      }))
      return { prev }
    },
    onError: (_err: unknown, _vars: unknown, ctx: any) => {
      qc.setQueryData(['project', id], ctx.prev)
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ['project', id] }),
  })

  const projectMembers = users ?? (user ? [user] : [])

  const assigneeMap: Record<string, string> = {}
  for (const m of projectMembers) assigneeMap[m.id] = m.name

  const filteredTasks = (project?.tasks ?? []).filter((t) => {
    if (!assigneeFilter) return true
    if (assigneeFilter === 'unassigned') return !t.assignee_id
    return t.assignee_id === assigneeFilter
  })

  const tasksByStatus = STATUSES.reduce<Record<TaskStatus, Task[]>>(
    (acc, s) => {
      acc[s] = filteredTasks.filter((t) => t.status === s)
      return acc
    },
    { todo: [], in_progress: [], done: [] }
  )

  const handleDragStart = (event: DragStartEvent) => {
    const task = project?.tasks.find((t) => t.id === event.active.id)
    if (task) setActiveTask(task)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveTask(null)
    const { active, over } = event
    if (!over) return
    const taskId = active.id as string
    const newStatus = over.id as TaskStatus
    if (!STATUSES.includes(newStatus)) return
    const task = project?.tasks.find((t) => t.id === taskId)
    if (task && task.status !== newStatus) {
      updateStatusMutation.mutate({ taskId, status: newStatus })
    }
  }

  const openCreateModal = (status: TaskStatus = 'todo') => {
    setEditingTask(null)
    setInitialStatus(status)
    setShowTaskModal(true)
  }

  const openEditModal = (task: Task) => {
    setEditingTask(task)
    setShowTaskModal(true)
  }

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Navbar />
        <div className="flex items-center justify-center py-32">
          <Loader2 className="animate-spin text-indigo-600" size={32} />
        </div>
      </div>
    )
  }

  if (isError || !project) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Navbar />
        <div className="max-w-5xl mx-auto px-4 py-8">
          <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
            Failed to load project. Please go back and try again.
          </div>
        </div>
      </div>
    )
  }

  const isOwner = project.owner_id === user?.id

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      <Navbar />

      {/* Project header */}
      <div className="bg-white border-b border-gray-200 px-6 py-4">
        <div className="max-w-7xl mx-auto">
          <button
            onClick={() => navigate('/projects')}
            className="flex items-center gap-1.5 text-xs text-gray-400 hover:text-gray-600 mb-2 transition-colors"
          >
            <ArrowLeft size={13} /> All Projects
          </button>
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-xl font-bold text-gray-900">{project.name}</h1>
              {project.description && (
                <p className="text-sm text-gray-500 mt-0.5">{project.description}</p>
              )}
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={() => openCreateModal('todo')}
                className="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium rounded-lg transition-colors"
              >
                <Plus size={15} /> Create Task
              </button>
              {isOwner && (
                <button
                  onClick={() => setShowDeleteProject(true)}
                  className="flex items-center gap-1.5 px-3 py-2 text-sm text-gray-500 hover:text-red-600 border border-gray-200 hover:border-red-200 hover:bg-red-50 rounded-lg transition-colors"
                >
                  <Settings size={15} />
                  <span className="hidden sm:inline">Delete Project</span>
                </button>
              )}
            </div>
          </div>

          {/* Board stats + filters */}
          <div className="flex items-center justify-between gap-4 mt-3 flex-wrap">
            <div className="flex items-center gap-4">
              {STATUSES.map((s) => (
                <span key={s} className="text-xs text-gray-400">
                  <span className="font-semibold text-gray-600">{tasksByStatus[s].length}</span>{' '}
                  {s === 'todo' ? 'to do' : s === 'in_progress' ? 'in progress' : 'done'}
                </span>
              ))}
              <span className="text-xs text-gray-300">·</span>
              <span className="text-xs text-gray-400">
                <span className="font-semibold text-gray-600">{filteredTasks.length}</span>
                {assigneeFilter ? ' shown' : ' total'}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <label htmlFor="assignee-filter" className="text-xs font-medium text-gray-500">
                Assignee:
              </label>
              <select
                id="assignee-filter"
                value={assigneeFilter}
                onChange={(e) => setAssigneeFilter(e.target.value)}
                className="text-xs bg-white border border-gray-300 rounded-md px-2 py-1 focus:outline-none focus:ring-2 focus:ring-indigo-500"
              >
                <option value="">All</option>
                <option value="unassigned">Unassigned</option>
                {projectMembers.map((m) => (
                  <option key={m.id} value={m.id}>{m.name}</option>
                ))}
              </select>
              {assigneeFilter && (
                <button
                  onClick={() => setAssigneeFilter('')}
                  className="text-xs text-indigo-600 hover:text-indigo-800 hover:underline"
                >
                  Clear
                </button>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Kanban board */}
      <div className="flex-1 overflow-x-auto px-6 py-6">
        <div className="max-w-7xl mx-auto">
          <DndContext
            sensors={sensors}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          >
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-5 min-w-[700px]">
              {STATUSES.map((status) => (
                <KanbanColumn
                  key={status}
                  status={status}
                  tasks={tasksByStatus[status]}
                  assigneeMap={assigneeMap}
                  onAddTask={openCreateModal}
                  onEditTask={openEditModal}
                  onDeleteTask={(taskId) => {
                    const t = project.tasks.find((x) => x.id === taskId)
                    if (t) setTaskToDelete(t)
                  }}
                  canDeleteTask={(task) =>
                    isOwner || (!!user && task.created_by === user.id)
                  }
                />
              ))}
            </div>

            <DragOverlay>
              {activeTask && (
                <TaskCard
                  task={activeTask}
                  assigneeName={activeTask.assignee_id ? assigneeMap[activeTask.assignee_id] : undefined}
                  onEdit={() => {}}
                  onDelete={() => {}}
                />
              )}
            </DragOverlay>
          </DndContext>
        </div>
      </div>

      {showTaskModal && (
        <TaskModal
          projectId={id!}
          task={editingTask}
          initialStatus={initialStatus}
          projectMembers={projectMembers}
          onClose={() => { setShowTaskModal(false); setEditingTask(null) }}
          onSuccess={() => {
            qc.invalidateQueries({ queryKey: ['project', id] })
            setShowTaskModal(false)
            setEditingTask(null)
          }}
        />
      )}

      <ConfirmDialog
        open={!!taskToDelete}
        title="Delete task"
        message={`Are you sure you want to delete "${taskToDelete?.title ?? ''}"? This action cannot be undone.`}
        onCancel={() => setTaskToDelete(null)}
        onConfirm={() => {
          if (taskToDelete) deleteTaskMutation.mutate(taskToDelete.id)
          setTaskToDelete(null)
        }}
      />

      <ConfirmDialog
        open={showDeleteProject}
        title="Delete project"
        message="This will permanently delete the project and all its tasks. This action cannot be undone."
        confirmLabel="Delete Project"
        onCancel={() => setShowDeleteProject(false)}
        onConfirm={() => {
          deleteProjMutation.mutate()
          setShowDeleteProject(false)
        }}
      />
    </div>
  )
}
