import { useState } from 'react'
import { OffersExplorer } from './pages/OffersExplorer'
import { StudentDashboard } from './pages/StudentDashboard'
import { NotificationSettings } from './pages/NotificationSettings'
import type { Student } from './types/api'
import './index.css'

type Page = 'offers' | 'dashboard' | 'settings'

function App() {
  const [page, setPage] = useState<Page>('offers')
  const [student, setStudent] = useState<Student | null>(null)

  return (
    <div className="min-h-screen bg-[#0f1117] text-white">
      {/* Top nav */}
      <nav className="flex h-13 items-center gap-4 border-b border-white/10 bg-surface px-6">
        <span className="text-base font-extrabold tracking-tight mr-2">🎓 Polymove</span>

        <NavTab active={page === 'offers'} onClick={() => setPage('offers')}>
          🔍 Offers Explorer
        </NavTab>
        <NavTab active={page === 'dashboard'} onClick={() => setPage('dashboard')}>
          👤 My Dashboard
        </NavTab>
        <NavTab active={page === 'settings'} onClick={() => setPage('settings')}>
          ⚙️ Preferences
        </NavTab>

        {student && (
          <div className="ml-auto flex items-center gap-2 text-sm">
            <span className="text-muted">Logged in as</span>
            <span className="font-semibold text-accent">{student.firstname} {student.name}</span>
          </div>
        )}
      </nav>

      <main>
        {page === 'offers' && <OffersExplorer studentId={student?.id} />}
        {page === 'dashboard' && (
          <StudentDashboard
            initialStudent={student}
            onStudentChange={setStudent}
          />
        )}
        {page === 'settings' && (
          <NotificationSettings
            initialStudent={student}
            onStudentChange={setStudent}
          />
        )}
      </main>
    </div>
  )
}

function NavTab({ active, onClick, children }: { active: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button
      onClick={onClick}
      className={[
        'relative h-13 px-1 text-sm font-medium transition-colors',
        active ? 'text-white' : 'text-muted hover:text-white/70',
      ].join(' ')}
    >
      {children}
      {active && (
        <span className="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-accent" />
      )}
    </button>
  )
}

export default App
