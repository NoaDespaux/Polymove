import { useState, useEffect } from 'react'
import { fetchRecommendedOffers } from '../api/student'
import { StudentLogin } from '../components/StudentLogin'
import { StudentProfile } from '../components/StudentProfile'
import { SortBar } from '../components/SortBar'
import { OfferCard } from '../components/OfferCard'
import { NotificationCenter } from '../components/NotificationCenter'
import type { Student, Offer, SortCategory } from '../types/api'

interface StudentDashboardProps {
  initialStudent?: Student | null
  onStudentChange?: (student: Student | null) => void
}

type LoginStatus = 'idle' | 'loading' | 'error'
type OffersStatus = 'idle' | 'loading' | 'success' | 'error'

export function StudentDashboard({ initialStudent, onStudentChange }: StudentDashboardProps) {
  const [loginStatus, setLoginStatus] = useState<LoginStatus>('idle')
  const [loginError,  setLoginError]  = useState<string | null>(null)

  const [student,       setStudent]       = useState<Student | null>(initialStudent ?? null)
  const [offers,        setOffers]        = useState<Offer[]>([])
  const [offersStatus,  setOffersStatus]  = useState<OffersStatus>('idle')
  const [offersError,   setOffersError]   = useState<string | null>(null)

  const [sortBy, setSortBy] = useState<SortCategory | ''>('')

  // Notify parent when student changes
  useEffect(() => {
    onStudentChange?.(student)
  }, [student, onStudentChange])

  // Re-fetch whenever student ID or sort changes
  useEffect(() => {
    if (!student) return
    loadOffers(student.id, sortBy || undefined)
  }, [student?.id, sortBy])

  async function loadOffers(id: number, sort?: SortCategory) {
    setOffersStatus('loading')
    setOffersError(null)
    try {
      const data = await fetchRecommendedOffers(id, sort)
      setStudent(data.student)   // keep profile in sync
      setOffers(data.offers ?? [])
      setOffersStatus('success')
    } catch (err) {
      setOffersError(err instanceof Error ? err.message : 'Unknown error')
      setOffersStatus('error')
    }
  }

  async function handleLogin(id: number) {
    setLoginStatus('loading')
    setLoginError(null)
    try {
      const data = await fetchRecommendedOffers(id)
      setStudent(data.student)
      setOffers(data.offers ?? [])
      setSortBy('')
      setOffersStatus('success')
      setLoginStatus('idle')
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Unknown error'
      setLoginError(msg)
      setLoginStatus('error')
    }
  }

  function handleLogout() {
    setStudent(null)
    setOffers([])
    setOffersStatus('idle')
    setSortBy('')
    setLoginStatus('idle')
    setLoginError(null)
  }

  // ── Not logged in ──
  if (!student) {
    return (
      <StudentLogin
        onLogin={handleLogin}
        loading={loginStatus === 'loading'}
        error={loginError}
      />
    )
  }

  // ── Dashboard ──
  return (
    <div className="mx-auto max-w-5xl px-4 py-10 pb-20 flex flex-col gap-6">
      {/* Header */}
      <header className="flex flex-col gap-1">
        <h1 className="text-3xl font-extrabold tracking-tight text-white">My Dashboard</h1>
        <p className="text-sm text-muted">Personalised internship recommendations based on your profile.</p>
      </header>

      {/* Profile card */}
      <StudentProfile student={student} onLogout={handleLogout} />

      {/* Notification panel */}
      <NotificationCenter studentId={student.id} />

      {/* Sort bar */}
      <SortBar value={sortBy} onChange={setSortBy} />

      {/* Offers */}
      <section aria-live="polite" className="flex flex-col gap-4">
        {offersStatus === 'loading' && (
          <div className="flex flex-col items-center gap-3 py-16 text-muted text-sm">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-white/10 border-t-accent" />
            Loading recommendations…
          </div>
        )}

        {offersStatus === 'error' && (
          <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-5 py-4 text-sm text-red-400 flex flex-col gap-1">
            <strong>Failed to load recommendations</strong>
            <span>{offersError}</span>
          </div>
        )}

        {offersStatus === 'success' && offers.length === 0 && (
          <div className="flex items-center justify-center py-16 text-sm italic text-muted">
            No recommendations found for domain <span className="ml-1 font-semibold not-italic text-white">"{student.domain}"</span>.
          </div>
        )}

        {offersStatus === 'success' && offers.length > 0 && (
          <>
            <p className="text-xs text-muted">
              {offers.length} recommendation{offers.length !== 1 ? 's' : ''}
              {sortBy && <> · sorted by <span className="capitalize text-white">{sortBy.replace('_', ' ')}</span></>}
            </p>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              {offers.map(offer => (
                <OfferCard key={offer.id} offer={offer} studentId={student.id} />
              ))}
            </div>
          </>
        )}
      </section>
    </div>
  )
}
