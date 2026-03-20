import { useState, type FormEvent } from 'react'

export interface Filters {
  city: string
  domain: string
}

interface FilterBarProps {
  onSearch: (filters: Filters) => void
  loading: boolean
}

export function FilterBar({ onSearch, loading }: FilterBarProps) {
  const [city,   setCity]   = useState('')
  const [domain, setDomain] = useState('')

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    onSearch({ city: city.trim(), domain: domain.trim() })
  }

  const isEmpty = !city.trim() && !domain.trim()

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-wrap items-end gap-4 rounded-xl border border-white/10 bg-surface p-5"
    >
      {/* City */}
      <div className="flex flex-1 min-w-40 flex-col gap-1">
        <label htmlFor="city" className="text-xs font-semibold uppercase tracking-wider text-muted">
          City
        </label>
        <input
          id="city"
          type="text"
          placeholder="e.g. Paris"
          value={city}
          onChange={e => setCity(e.target.value)}
          className="rounded-lg border border-white/10 bg-black/20 px-3 py-2 text-sm text-white placeholder-muted focus:border-accent focus:outline-none transition-colors"
        />
      </div>

      <span className="self-end pb-2 text-sm text-muted">or</span>

      {/* Domain */}
      <div className="flex flex-1 min-w-40 flex-col gap-1">
        <label htmlFor="domain" className="text-xs font-semibold uppercase tracking-wider text-muted">
          Domain
        </label>
        <input
          id="domain"
          type="text"
          placeholder="e.g. Software"
          value={domain}
          onChange={e => setDomain(e.target.value)}
          className="rounded-lg border border-white/10 bg-black/20 px-3 py-2 text-sm text-white placeholder-muted focus:border-accent focus:outline-none transition-colors"
        />
      </div>

      <button
        type="submit"
        disabled={loading || isEmpty}
        className="self-end rounded-lg bg-accent px-6 py-2 text-sm font-semibold text-white transition-opacity hover:opacity-85 disabled:cursor-not-allowed disabled:opacity-40"
      >
        {loading ? 'Searching…' : 'Search offers'}
      </button>
    </form>
  )
}
