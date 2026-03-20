import { useState, type FormEvent } from 'react'

interface StudentLoginProps {
  onLogin: (id: number) => void
  loading: boolean
  error: string | null
}

export function StudentLogin({ onLogin, loading, error }: StudentLoginProps) {
  const [raw, setRaw] = useState('')

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const id = parseInt(raw.trim(), 10)
    if (!isNaN(id) && id > 0) onLogin(id)
  }

  const invalid = raw.trim() !== '' && (isNaN(parseInt(raw, 10)) || parseInt(raw, 10) <= 0)

  return (
    <div className="flex min-h-[60vh] items-center justify-center px-4">
      <div className="w-full max-w-sm rounded-2xl border border-white/10 bg-surface p-8 flex flex-col gap-6">
        {/* Icon + title */}
        <div className="flex flex-col items-center gap-2 text-center">
          <div className="flex h-14 w-14 items-center justify-center rounded-full bg-accent/20 text-2xl">
            🎓
          </div>
          <h2 className="text-xl font-bold text-white">Student Login</h2>
          <p className="text-sm text-muted">Enter your student ID to access your dashboard.</p>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          <div className="flex flex-col gap-1">
            <label htmlFor="student-id" className="text-xs font-semibold uppercase tracking-wider text-muted">
              Student ID
            </label>
            <input
              id="student-id"
              type="number"
              min={1}
              placeholder="e.g. 1"
              value={raw}
              onChange={e => setRaw(e.target.value)}
              className="rounded-lg border border-white/10 bg-black/20 px-3 py-2.5 text-sm text-white placeholder-muted focus:border-accent focus:outline-none transition-colors [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
            />
            {invalid && (
              <p className="text-xs text-red-400">Please enter a valid positive number.</p>
            )}
          </div>

          <button
            type="submit"
            disabled={loading || !raw.trim() || invalid}
            className="rounded-lg bg-accent py-2.5 text-sm font-semibold text-white transition-opacity hover:opacity-85 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {loading ? 'Loading…' : 'View my dashboard'}
          </button>
        </form>

        {/* Error */}
        {error && (
          <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-400">
            {error}
          </div>
        )}
      </div>
    </div>
  )
}
