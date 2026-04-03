import { useEffect, useState } from 'react'
import { fetchSubscriberPreferences, unsubscribeSubscriber, updateSubscriberPreferences } from '../api/laposte'
import { fetchStudent, updateStudent } from '../api/student'
import { StudentLogin } from '../components/StudentLogin'
import type { Student, SubscriberChannel } from '../types/api'

interface NotificationSettingsProps {
  initialStudent?: Student | null
  onStudentChange?: (student: Student | null) => void
}

type PreferencesStatus = 'idle' | 'loading' | 'success' | 'error'

type FormState = {
  domain: string
  channel: SubscriberChannel
  contact: string
  enabled: boolean
}

const EMPTY_FORM: FormState = {
  domain: '',
  channel: 'email',
  contact: '',
  enabled: true,
}

export function NotificationSettings({ initialStudent, onStudentChange }: NotificationSettingsProps) {
  const [student, setStudent] = useState<Student | null>(initialStudent ?? null)

  const [loginLoading, setLoginLoading] = useState(false)
  const [loginError, setLoginError] = useState<string | null>(null)

  const [status, setStatus] = useState<PreferencesStatus>('idle')
  const [form, setForm] = useState<FormState>(EMPTY_FORM)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)

  useEffect(() => {
    setStudent(initialStudent ?? null)
  }, [initialStudent])

  useEffect(() => {
    onStudentChange?.(student)
  }, [student, onStudentChange])

  useEffect(() => {
    if (!student) {
      setStatus('idle')
      setForm(EMPTY_FORM)
      setError(null)
      setSuccess(null)
      return
    }
    loadPreferences(student.id)
  }, [student?.id])

  async function handleLogin(id: number) {
    setLoginLoading(true)
    setLoginError(null)

    try {
      const data = await fetchStudent(id)
      setStudent(data)
    } catch (err) {
      setLoginError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setLoginLoading(false)
    }
  }

  function handleLogout() {
    setStudent(null)
    setForm(EMPTY_FORM)
    setStatus('idle')
  }

  async function loadPreferences(studentId: number) {
    setStatus('loading')
    setError(null)
    setSuccess(null)

    try {
      const prefs = await fetchSubscriberPreferences(studentId)
      setForm({
        domain: prefs.domain,
        channel: prefs.channel,
        contact: prefs.contact,
        enabled: prefs.enabled,
      })
      setStatus('success')
    } catch (err) {
      setStatus('error')
      setError(err instanceof Error ? err.message : 'Unknown error')
    }
  }

  async function handleSave() {
    if (!student) return

    setSaving(true)
    setError(null)
    setSuccess(null)

    try {
      const nextDomain = form.domain.trim()

      const updated = await updateSubscriberPreferences(student.id, {
        domain: nextDomain,
        channel: form.channel,
        contact: form.contact,
        enabled: form.enabled,
      })

      let nextStudent = student
      if (nextDomain !== '' && nextDomain !== student.domain) {
        nextStudent = await updateStudent(student.id, { domain: nextDomain })
        setStudent(nextStudent)
      }

      setForm({
        domain: updated.domain,
        channel: updated.channel,
        contact: updated.contact,
        enabled: updated.enabled,
      })
      if (nextStudent.domain === updated.domain) {
        setSuccess('Preferences and recommendation domain updated successfully.')
      } else {
        setSuccess('Preferences saved successfully.')
      }
      setStatus('success')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setSaving(false)
    }
  }

  async function handleUnsubscribe() {
    if (!student) return

    setDeleting(true)
    setError(null)
    setSuccess(null)

    try {
      await unsubscribeSubscriber(student.id)
      setStatus('idle')
      setForm(EMPTY_FORM)
      setSuccess('You have been unsubscribed from La Poste notifications.')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setDeleting(false)
    }
  }

  if (!student) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-10 pb-20 flex flex-col gap-6">
        <header className="flex flex-col gap-1">
          <h1 className="text-3xl font-extrabold tracking-tight text-white">Notification Preferences</h1>
          <p className="text-sm text-muted">Sign in to manage your La Poste subscription settings.</p>
        </header>

        <StudentLogin onLogin={handleLogin} loading={loginLoading} error={loginError} />
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 pb-20 flex flex-col gap-6">
      <header className="flex flex-col gap-1">
        <h1 className="text-3xl font-extrabold tracking-tight text-white">La Poste Preferences</h1>
        <p className="text-sm text-muted">
          Configure how you receive notifications for offers in your domain.
        </p>
      </header>

      <div className="flex items-center justify-between rounded-2xl border border-white/10 bg-surface px-5 py-4">
        <div className="flex flex-col gap-0.5">
          <span className="font-semibold text-white">{student.firstname} {student.name}</span>
          <span className="text-xs text-muted">Student #{student.id}</span>
        </div>

        <button
          onClick={handleLogout}
          className="rounded-lg border border-white/10 px-3 py-1.5 text-xs font-medium text-muted transition-colors hover:border-white/30 hover:text-white"
        >
          Switch student
        </button>
      </div>

      <section className="rounded-2xl border border-white/10 bg-surface p-5 flex flex-col gap-4">
        {status === 'loading' && (
          <div className="flex items-center gap-3 py-3 text-sm text-muted">
            <div className="h-4 w-4 animate-spin rounded-full border-2 border-white/10 border-t-accent" />
            Loading your current preferences...
          </div>
        )}

        {status !== 'loading' && (
          <>
            <label className="flex flex-col gap-1 text-sm">
              <span className="text-xs font-semibold uppercase tracking-wider text-muted">Domain</span>
              <input
                type="text"
                value={form.domain}
                onChange={(event) => setForm((prev) => ({ ...prev, domain: event.target.value }))}
                className="rounded-lg border border-white/10 bg-black/20 px-3 py-2.5 text-sm text-white placeholder-muted focus:border-accent focus:outline-none transition-colors"
                placeholder="Software"
              />
            </label>

            <label className="flex flex-col gap-1 text-sm">
              <span className="text-xs font-semibold uppercase tracking-wider text-muted">Channel</span>
              <select
                value={form.channel}
                onChange={(event) => setForm((prev) => ({ ...prev, channel: event.target.value as SubscriberChannel }))}
                className="rounded-lg border border-white/10 bg-black/20 px-3 py-2.5 text-sm text-white focus:border-accent focus:outline-none transition-colors"
              >
                <option value="email">Email</option>
                <option value="discord">Discord</option>
              </select>
            </label>

            <label className="flex flex-col gap-1 text-sm">
              <span className="text-xs font-semibold uppercase tracking-wider text-muted">Contact</span>
              <input
                type="text"
                value={form.contact}
                onChange={(event) => setForm((prev) => ({ ...prev, contact: event.target.value }))}
                className="rounded-lg border border-white/10 bg-black/20 px-3 py-2.5 text-sm text-white placeholder-muted focus:border-accent focus:outline-none transition-colors"
                placeholder="you@example.com"
              />
            </label>

            <label className="inline-flex items-center gap-2 text-sm text-white">
              <input
                type="checkbox"
                checked={form.enabled}
                onChange={(event) => setForm((prev) => ({ ...prev, enabled: event.target.checked }))}
                className="h-4 w-4 rounded border-white/20 bg-black/20 text-accent focus:ring-accent"
              />
              Receive alerts for new matching offers
            </label>

            <div className="flex flex-wrap gap-3 pt-2">
              <button
                onClick={handleSave}
                disabled={saving}
                className="rounded-lg bg-accent px-4 py-2 text-sm font-semibold text-white transition-opacity hover:opacity-85 disabled:cursor-not-allowed disabled:opacity-40"
              >
                {saving ? 'Saving...' : 'Save preferences'}
              </button>

              <button
                onClick={handleUnsubscribe}
                disabled={deleting}
                className="rounded-lg border border-red-500/40 px-4 py-2 text-sm font-semibold text-red-300 transition-colors hover:border-red-500/70 hover:text-red-200 disabled:cursor-not-allowed disabled:opacity-50"
              >
                {deleting ? 'Unsubscribing...' : 'Unsubscribe'}
              </button>
            </div>
          </>
        )}

        {success && (
          <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-300">
            {success}
          </div>
        )}

        {error && (
          <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-400">
            {error}
          </div>
        )}
      </section>
    </div>
  )
}
