import type { SortCategory } from '../types/api'

interface SortBarProps {
  value: SortCategory | ''
  onChange: (v: SortCategory | '') => void
}

const OPTIONS: { value: SortCategory | ''; label: string; color: string }[] = [
  { value: '',               label: 'Default',         color: '' },
  { value: 'quality_of_life', label: '🌿 Quality of Life', color: '#4ade80' },
  { value: 'economy',        label: '💰 Economy',      color: '#60a5fa' },
  { value: 'culture',        label: '🎭 Culture',      color: '#f472b6' },
  { value: 'safety',         label: '🛡️ Safety',       color: '#fb923c' },
]

export function SortBar({ value, onChange }: SortBarProps) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-xs font-semibold uppercase tracking-wider text-muted">Sort by</span>
      <div className="flex flex-wrap gap-1.5">
        {OPTIONS.map(opt => {
          const active = value === opt.value
          return (
            <button
              key={opt.value}
              onClick={() => onChange(opt.value)}
              className={[
                'rounded-lg border px-3 py-1 text-xs font-medium transition-all',
                active
                  ? 'border-accent bg-accent/15 text-white'
                  : 'border-white/10 text-muted hover:border-white/30 hover:text-white',
              ].join(' ')}
              style={active && opt.color ? { borderColor: opt.color, color: opt.color, background: `${opt.color}18` } : {}}
            >
              {opt.label}
            </button>
          )
        })}
      </div>
    </div>
  )
}
