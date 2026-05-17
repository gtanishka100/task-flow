import { useDroppable } from '@dnd-kit/core'
import { SortableContext, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { Plus } from 'lucide-react'
import { TaskCard } from './TaskCard'
import type { Task, TaskStatus } from '@/types'

const COLUMN_STYLES: Record<TaskStatus, { header: string; dot: string; count: string }> = {
  todo: {
    header: 'text-gray-600',
    dot: 'bg-gray-400',
    count: 'bg-gray-100 text-gray-600',
  },
  in_progress: {
    header: 'text-blue-700',
    dot: 'bg-blue-500',
    count: 'bg-blue-100 text-blue-700',
  },
  done: {
    header: 'text-green-700',
    dot: 'bg-green-500',
    count: 'bg-green-100 text-green-700',
  },
}

const COLUMN_LABELS: Record<TaskStatus, string> = {
  todo: 'To Do',
  in_progress: 'In Progress',
  done: 'Done',
}

interface Props {
  status: TaskStatus
  tasks: Task[]
  assigneeMap: Record<string, string>
  onAddTask: (status: TaskStatus) => void
  onEditTask: (task: Task) => void
  onDeleteTask: (taskId: string) => void
  canDeleteTask: (task: Task) => boolean
}

export function KanbanColumn({ status, tasks, assigneeMap, onAddTask, onEditTask, onDeleteTask, canDeleteTask }: Props) {
  const { setNodeRef, isOver } = useDroppable({ id: status })
  const styles = COLUMN_STYLES[status]

  return (
    <div className="flex flex-col min-w-[280px] w-full">
      {/* Column header */}
      <div className="flex items-center justify-between mb-3 px-1">
        <div className="flex items-center gap-2">
          <span className={`w-2 h-2 rounded-full ${styles.dot}`} />
          <span className={`text-sm font-semibold ${styles.header}`}>
            {COLUMN_LABELS[status]}
          </span>
          <span className={`text-xs font-medium px-1.5 py-0.5 rounded-full ${styles.count}`}>
            {tasks.length}
          </span>
        </div>
        <button
          onClick={() => onAddTask(status)}
          className="p-1 text-gray-400 hover:text-indigo-600 hover:bg-indigo-50 rounded transition-colors cursor-pointer"
          title={`Add task to ${COLUMN_LABELS[status]}`}
        >
          <Plus size={15} />
        </button>
      </div>

      {/* Drop zone */}
      <div
        ref={setNodeRef}
        className={`flex-1 rounded-xl p-2 min-h-[200px] transition-colors ${
          isOver ? 'bg-indigo-50 border-2 border-dashed border-indigo-300' : 'bg-gray-100/70'
        }`}
      >
        <SortableContext items={tasks.map((t) => t.id)} strategy={verticalListSortingStrategy}>
          <div className="space-y-2">
            {tasks.map((task) => (
              <TaskCard
                key={task.id}
                task={task}
                assigneeName={task.assignee_id ? assigneeMap[task.assignee_id] : undefined}
                onEdit={onEditTask}
                onDelete={onDeleteTask}
                canDelete={canDeleteTask(task)}
              />
            ))}
          </div>
        </SortableContext>

        {tasks.length === 0 && (
          <div className="flex flex-col items-center justify-center py-8 text-center">
            <p className="text-xs text-gray-400">No tasks</p>
            <button
              onClick={() => onAddTask(status)}
              className="mt-2 text-xs text-indigo-500 hover:text-indigo-700 hover:underline cursor-pointer"
            >
              + Add task
            </button>
          </div>
        )}
      </div>
    </div>
  )
}
