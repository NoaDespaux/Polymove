import { useState } from 'react'
import { fetchOffers } from '../api/offers'
import type { Filters } from '../components/FilterBar'
import { FilterBar } from '../components/FilterBar'
import { OfferCard } from '../components/OfferCard'
import type { Offer } from '../types/api'

interface OffersExplorerProps {
  studentId?: number
}

type Status = 'idle' | 'loading' | 'success' | 'error'

export function OffersExplorer({ studentId }: OffersExplorerProps) {
  const [status, setStatus]   = useState<Status>('idle')
  const [offers, setOffers]   = useState<Offer[]>([])
  const [error,  setError]    = useState<string | null>(null)
  const [lastFilters, setLastFilters] = useState<Filters>({ city: '', domain: '' })

  async function handleSearch(filters: Filters) {
    setLastFilters(filters)
    setStatus('loading')
    setError(null)

    try {
      const data = await fetchOffers({
        city:   filters.city   || undefined,
        domain: filters.domain || undefined,
      })
      setOffers(data.offers ?? [])
      setStatus('success')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
      setStatus('error')
    }
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 pb-20 flex flex-col gap-6">
      {/* Page header */}
      <header className="flex flex-col gap-1">
        <h1 className="text-3xl font-extrabold tracking-tight text-white">Offers Explorer</h1>
        <p className="text-sm text-muted">
          Search internship offers enriched with city intelligence from MI8.
        </p>
      </header>

      {/* Search bar */}
      <FilterBar onSearch={handleSearch} loading={status === 'loading'} />

      {/* Results */}
      <section aria-live="polite" className="flex flex-col gap-4">
        {status === 'loading' && (
          <div className="flex flex-col items-center gap-3 py-16 text-muted text-sm">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-white/10 border-t-accent" aria-label="Loading" />
            Fetching offers…
          </div>
        )}

        {status === 'error' && (
          <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-5 py-4 text-sm text-red-400 flex flex-col gap-1">
            <strong>Request failed</strong>
            <span>{error}</span>
          </div>
        )}

        {status === 'success' && offers.length === 0 && (
          <div className="flex items-center justify-center py-16 text-sm italic text-muted">
            No offers found for "{lastFilters.city || lastFilters.domain}".
          </div>
        )}

        {status === 'success' && offers.length > 0 && (
          <>
            <p className="text-xs text-muted">
              {offers.length} offer{offers.length !== 1 ? 's' : ''} found
            </p>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              {offers.map(offer => (
                <OfferCard key={offer.id} offer={offer} studentId={studentId} />
              ))}
            </div>
          </>
        )}

        {status === 'idle' && (
          <div className="flex items-center justify-center py-16 text-sm text-muted">
            Enter a city or domain above to explore available internships.
          </div>
        )}
      </section>
    </div>
  )
}
