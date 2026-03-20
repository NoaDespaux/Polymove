import type { NewsItem } from '../types/api'

interface CityNewsProps {
  news: NewsItem[]
}

export function CityNews({ news }: CityNewsProps) {
  if (news.length === 0) return null

  return (
    <div className="mt-4 border-t border-white/10 pt-4">
      <h4 className="mb-2 text-[0.7rem] font-bold uppercase tracking-widest text-muted">
        Latest City News
      </h4>
      <ul className="flex flex-col gap-1.5">
        {news.map((item, i) => (
          <li key={i} className="flex gap-2 text-[0.82rem] text-muted leading-snug">
            <span className="text-accent mt-px shrink-0" aria-hidden="true">•</span>
            <span>{item.title}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}
