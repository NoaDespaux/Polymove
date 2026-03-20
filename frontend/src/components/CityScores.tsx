import type { OfferScores } from '../types/api'

interface CityScoresProps {
  scores: OfferScores
}

const SCORE_CONFIG: { key: keyof OfferScores; label: string; color: string }[] = [
  { key: 'quality_of_life', label: 'Quality of Life', color: '#4ade80' },
  { key: 'economy',         label: 'Economy',         color: '#60a5fa' },
  { key: 'culture',         label: 'Culture',         color: '#f472b6' },
  { key: 'safety',          label: 'Safety',          color: '#fb923c' },
]

// MI8 uses baseScore=1000; realistic range after news impacts is roughly 0–1500.
const MAX = 1500

export function CityScores({ scores }: CityScoresProps) {
  return (
    <div className="mt-4">
      <h4 className="mb-2 text-[0.7rem] font-bold uppercase tracking-widest text-muted">
        City Intelligence
      </h4>
      <ul className="flex flex-col gap-1.5">
        {SCORE_CONFIG.map(({ key, label, color }) => {
          const value = scores[key] ?? 0
          const pct   = Math.min(100, Math.max(0, (value / MAX) * 100))
          return (
            <li key={key} className="grid items-center gap-2" style={{ gridTemplateColumns: '110px 1fr 36px' }}>
              <span className="text-[0.75rem] text-muted whitespace-nowrap">{label}</span>
              <div className="h-1.5 rounded-full bg-white/10 overflow-hidden">
                <div
                  className="h-full rounded-full transition-all duration-500"
                  style={{ width: `${pct}%`, background: color }}
                  role="progressbar"
                  aria-valuenow={value}
                  aria-valuemin={0}
                  aria-valuemax={MAX}
                />
              </div>
              <span className="text-right text-[0.75rem] font-semibold text-white">{value}</span>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
