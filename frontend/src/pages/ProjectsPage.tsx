import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Plus, FolderOpen, Loader2, ArrowRight, Sparkles } from 'lucide-react'
import { Navbar } from '@/components/Navbar'
import { getProjects, createProject } from '@/api/projects'

export function ProjectsPage() {
  const qc = useQueryClient()
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [nameError, setNameError] = useState('')

  const { data: projects, isLoading, isError } = useQuery({
    queryKey: ['projects'],
    queryFn: getProjects,
  })

  const createMutation = useMutation({
    mutationFn: () => createProject({ name, description: description || undefined }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      setShowForm(false)
      setName('')
      setDescription('')
    },
  })

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim()) { setNameError('Name is required'); return }
    setNameError('')
    createMutation.mutate()
  }

  const projectCount = projects?.length ?? 0

  return (
    <div className="min-h-screen bg-linear-to-br from-slate-50 via-white to-indigo-50/40">
      <Navbar />

      {/* Gradient header */}
      <div className="border-b border-gray-200/70 bg-white/60 backdrop-blur-sm">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 py-8">
          <div className="flex items-start justify-between gap-4 flex-wrap">
            <div>
              <div className="flex items-center gap-2 text-xs font-medium text-indigo-600 mb-2">
                <Sparkles size={14} />
                <span>Your workspace</span>
              </div>
              <h1 className="text-3xl font-bold bg-linear-to-r from-gray-900 to-indigo-700 bg-clip-text text-transparent">
                Projects
              </h1>
              <p className="text-sm text-gray-500 mt-1">
                {projectCount === 0
                  ? 'Create your first project to get started'
                  : `${projectCount} ${projectCount === 1 ? 'project' : 'projects'} available`}
              </p>
            </div>
            <button
              onClick={() => setShowForm((v) => !v)}
              className="flex items-center gap-2 px-4 py-2.5 bg-indigo-600 hover:bg-indigo-700 active:bg-indigo-800 text-white text-sm font-medium rounded-lg shadow-sm hover:shadow-md transition-all"
            >
              <Plus size={16} /> New Project
            </button>
          </div>
        </div>
      </div>

      <main className="max-w-5xl mx-auto px-4 sm:px-6 py-8">
        {/* Create project form */}
        {showForm && (
          <form
            onSubmit={handleCreate}
            className="mb-6 p-5 bg-white border border-gray-200 rounded-xl shadow-sm animate-in fade-in slide-in-from-top-2 duration-200"
          >
            <h2 className="text-base font-semibold text-gray-900 mb-4">New Project</h2>
            <div className="space-y-3">
              <div>
                <input
                  autoFocus
                  type="text"
                  value={name}
                  onChange={(e) => { setName(e.target.value); if (nameError) setNameError('') }}
                  placeholder="Project name"
                  className={`w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 transition-colors ${
                    nameError ? 'border-red-400 bg-red-50' : 'border-gray-300'
                  }`}
                />
                {nameError && <p className="mt-1 text-xs text-red-600">{nameError}</p>}
              </div>
              <input
                type="text"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Description (optional)"
                className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
            <div className="flex gap-2 mt-4">
              <button
                type="submit"
                disabled={createMutation.isPending}
                className="px-4 py-2 bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 text-white text-sm font-medium rounded-lg transition-colors"
              >
                {createMutation.isPending ? 'Creating…' : 'Create'}
              </button>
              <button
                type="button"
                onClick={() => { setShowForm(false); setName(''); setDescription(''); setNameError('') }}
                className="px-4 py-2 border border-gray-300 hover:bg-gray-50 text-gray-700 text-sm font-medium rounded-lg transition-colors"
              >
                Cancel
              </button>
            </div>
          </form>
        )}

        {/* Loading */}
        {isLoading && (
          <div className="flex items-center justify-center py-24">
            <Loader2 className="animate-spin text-indigo-600" size={28} />
          </div>
        )}

        {/* Error */}
        {isError && (
          <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
            Failed to load projects. Please try again.
          </div>
        )}

        {/* Empty state */}
        {!isLoading && !isError && projectCount === 0 && (
          <div className="flex flex-col items-center justify-center py-24 text-center">
            <div className="w-16 h-16 rounded-2xl bg-linear-to-br from-indigo-100 to-indigo-50 flex items-center justify-center mb-4 shadow-sm">
              <FolderOpen size={30} className="text-indigo-500" />
            </div>
            <h3 className="text-base font-semibold text-gray-900">No projects yet</h3>
            <p className="text-sm text-gray-500 mt-1 mb-5 max-w-sm">
              Projects help you organize tasks and collaborate with your team. Create one to get started.
            </p>
            <button
              onClick={() => setShowForm(true)}
              className="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium rounded-lg shadow-sm transition-all"
            >
              <Plus size={16} /> Create your first project
            </button>
          </div>
        )}

        {/* Project list */}
        {projects && projects.length > 0 && (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {projects.map((project) => (
              <Link
                key={project.id}
                to={`/projects/${project.id}`}
                className="group relative block p-5 bg-white border border-gray-200 rounded-xl hover:border-indigo-300 hover:shadow-lg hover:-translate-y-0.5 transition-all"
              >
                {/* Decorative accent bar */}
                <div className="absolute top-0 left-0 right-0 h-1 bg-linear-to-r from-indigo-500 to-purple-500 rounded-t-xl opacity-0 group-hover:opacity-100 transition-opacity" />

                <div className="flex items-start justify-between gap-2">
                  <h2 className="font-semibold text-gray-900 truncate group-hover:text-indigo-700 transition-colors">
                    {project.name}
                  </h2>
                  <ArrowRight
                    size={16}
                    className="text-gray-300 group-hover:text-indigo-500 group-hover:translate-x-0.5 transition-all shrink-0 mt-0.5"
                  />
                </div>

                {project.description ? (
                  <p className="text-sm text-gray-500 mt-1.5 line-clamp-2 min-h-10">
                    {project.description}
                  </p>
                ) : (
                  <p className="text-sm text-gray-300 italic mt-1.5 min-h-10">
                    No description
                  </p>
                )}

                <div className="flex items-center justify-between mt-4 pt-3 border-t border-gray-100">
                  <span className="text-xs text-gray-400">
                    Created {new Date(project.created_at).toLocaleDateString('en-US', {
                      month: 'short',
                      day: 'numeric',
                      year: 'numeric',
                    })}
                  </span>
                </div>
              </Link>
            ))}
          </div>
        )}
      </main>
    </div>
  )
}
