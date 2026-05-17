import { useNavigate } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { LogOut, CheckSquare } from 'lucide-react'
import { useAuthContext } from '@/hooks/AuthContext'

export function Navbar() {
  const { user, logout } = useAuthContext()
  const navigate = useNavigate()
  const qc = useQueryClient()

  const handleLogout = () => {
    logout()
    qc.clear()
    navigate('/login')
  }

  return (
    <header className="bg-white border-b border-gray-200">
      <div className="max-w-4xl mx-auto px-4 h-14 flex items-center justify-between">
        <div className="flex items-center gap-2 font-semibold text-gray-900">
          <CheckSquare size={20} className="text-indigo-600" />
          TaskFlow
        </div>
        <div className="flex items-center gap-3">
          <span className="text-sm text-gray-600 hidden sm:block">{user?.name}</span>
          <button
            onClick={handleLogout}
            className="flex items-center gap-1.5 text-sm text-gray-500 hover:text-gray-800 px-3 py-1.5 rounded-lg hover:bg-gray-100 transition-colors"
          >
            <LogOut size={15} />
            <span className="hidden sm:block">Logout</span>
          </button>
        </div>
      </div>
    </header>
  )
}
