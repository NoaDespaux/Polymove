import { useState } from 'react'
import type { Offer } from '../types/api'
import { applyForInternship } from '../api/student'
import { CityScores } from './CityScores'
import { CityNews } from './CityNews'

interface OfferCardProps {
  offer: Offer
  studentId?: number
}

type ApplicationStatus = 'idle' | 'loading' | 'success' | 'error'

function formatDate(iso: string) {
  if (!iso) return '—'
  const d = new Date(iso)
  return isNaN(d.getTime())
    ? iso
    : d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' })
}

function formatSalary(salary: number) {
  return new Intl.NumberFormat('en-EU', {
    style: 'currency',
    currency: 'EUR',
    maximumFractionDigits: 0,
  }).format(salary)
}

export function OfferCard({ offer, studentId }: OfferCardProps) {
  const [appStatus, setAppStatus] = useState<ApplicationStatus>('idle')
  const [appMessage, setAppMessage] = useState<string | null>(null)
  const [appApproved, setAppApproved] = useState<boolean | null>(null)

  async function handleApply() {
    if (!studentId) {
      setAppStatus('error')
      setAppMessage('Please log in to apply for this internship.')
      return
    }

    setAppStatus('loading')
    setAppMessage(null)
    setAppApproved(null)

    try {
      const result = await applyForInternship(studentId, offer.id)
      setAppApproved(result.approved)
      setAppMessage(result.message)
      setAppStatus('success')
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Unknown error'
      setAppMessage(msg)
      setAppStatus('error')
    }
  }

  const canApply = studentId && offer.available && appStatus === 'idle'

  return (
    <article className="flex flex-col rounded-2xl border border-white/10 bg-surface p-5 transition-all duration-200 hover:border-accent hover:shadow-lg hover:shadow-accent/10">
      {/* ── Header ── */}
      <div className="flex flex-col gap-2">
        <div className="flex items-start justify-between gap-3">
          <h2 className="m-0 text-sm font-bold leading-snug text-white">
            {offer.link ? (
              <a
                href={offer.link}
                target="_blank"
                rel="noopener noreferrer"
                className="text-inherit no-underline hover:underline hover:text-accent transition-colors"
              >
                {offer.title}
              </a>
            ) : (
              offer.title
            )}
          </h2>
          <span
            className={
              offer.available
                ? 'shrink-0 rounded-full bg-green-500/15 px-2.5 py-0.5 text-[0.68rem] font-bold uppercase tracking-wide text-green-400'
                : 'shrink-0 rounded-full bg-red-500/15 px-2.5 py-0.5 text-[0.68rem] font-bold uppercase tracking-wide text-red-400'
            }
          >
            {offer.available ? 'Available' : 'Unavailable'}
          </span>
        </div>

        <div className="flex flex-wrap gap-1.5">
          {[
            `📍 ${offer.city}`,
            `🏷️ ${offer.domain}`,
            `💶 ${formatSalary(offer.salary)} / mo`,
            `📅 ${formatDate(offer.startDate)} → ${formatDate(offer.endDate)}`,
          ].map(text => (
            <span
              key={text}
              className="rounded-md bg-chip px-2 py-0.5 text-[0.75rem] text-muted whitespace-nowrap"
            >
              {text}
            </span>
          ))}
        </div>
      </div>

      {offer.scores && <CityScores scores={offer.scores} />}
      <CityNews news={offer.latest_news ?? []} />

      {/* ── Apply Button ── */}
      {studentId && (
        <div className="mt-4 flex flex-col gap-2">
          <button
            onClick={handleApply}
            disabled={!canApply}
            className={[
              'rounded-lg px-4 py-2 text-sm font-semibold transition-all',
              canApply
                ? 'bg-accent text-white hover:opacity-85 cursor-pointer'
                : appStatus === 'success'
                  ? appApproved
                    ? 'bg-green-500/20 text-green-400 border border-green-500/30 cursor-default'
                    : 'bg-yellow-500/20 text-yellow-400 border border-yellow-500/30 cursor-default'
                  : appStatus === 'error'
                    ? 'bg-red-500/20 text-red-400 border border-red-500/30 cursor-default'
                    : 'bg-white/10 text-muted cursor-not-allowed opacity-50',
            ].join(' ')}
          >
            {appStatus === 'loading' && '⏳ Applying…'}
            {appStatus === 'idle' && (offer.available ? '📝 Apply for Internship' : '❌ Not Available')}
            {appStatus === 'success' && '✅ Application Submitted'}
            {appStatus === 'error' && '⚠️ Application Error'}
          </button>

          {appMessage && (
            <div
              className={[
                'rounded-lg border px-3 py-2 text-xs leading-relaxed',
                appStatus === 'error'
                  ? 'bg-red-500/10 border-red-500/30 text-red-300'
                  : 'bg-blue-500/10 border-blue-500/30 text-blue-300',
              ].join(' ')}
            >
              {appMessage}
            </div>
          )}
        </div>
      )}
    </article>
  )
}
