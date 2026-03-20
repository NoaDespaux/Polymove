import type { Student } from '../types/api'

interface StudentProfileProps {
  student: Student
  onLogout: () => void
}

const DOMAIN_EMOJI: Record<string, string> = {
  Software:  '💻',
  Data:      '📊',
  DevOps:    '⚙️',
  Design:    '🎨',
  Hardware:  '🔧',
  Security:  '🔒',
}

export function StudentProfile({ student, onLogout }: StudentProfileProps) {
  const emoji = DOMAIN_EMOJI[student.domain] ?? '🏷️'

  return (
    <div className="flex items-center justify-between rounded-2xl border border-white/10 bg-surface px-5 py-4">
      <div className="flex items-center gap-4">
        {/* Avatar */}
        <div className="flex h-11 w-11 items-center justify-center rounded-full bg-accent/20 text-lg font-bold text-accent">
          {student.firstname[0]}{student.name[0]}
        </div>

        {/* Info */}
        <div className="flex flex-col gap-0.5">
          <span className="font-semibold text-white">
            {student.firstname} {student.name}
          </span>
          <div className="flex items-center gap-1.5">
            <span className="text-xs text-muted">ID #{student.id}</span>
            <span className="text-white/20">·</span>
            <span className="inline-flex items-center gap-1 rounded-md bg-chip px-2 py-0.5 text-xs text-muted">
              {emoji} {student.domain}
            </span>
          </div>
        </div>
      </div>

      <button
        onClick={onLogout}
        className="rounded-lg border border-white/10 px-3 py-1.5 text-xs font-medium text-muted transition-colors hover:border-white/30 hover:text-white"
      >
        Switch student
      </button>
    </div>
  )
}
