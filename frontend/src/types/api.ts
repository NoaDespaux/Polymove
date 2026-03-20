export interface OfferScores {
  quality_of_life: number
  economy: number
  culture: number
  safety: number
}

export interface NewsItem {
  title: string
}

export interface Offer {
  id: string
  title: string
  link: string
  city: string
  domain: string
  salary: number
  startDate: string
  endDate: string
  available: boolean
  scores?: OfferScores
  latest_news: NewsItem[]
}

export interface OffersResponse {
  offers: Offer[]
}

export interface Student {
  id: number
  firstname: string
  name: string
  domain: string
}

export type SortCategory = 'safety' | 'economy' | 'quality_of_life' | 'culture'

export interface RecommendedOffersResponse {
  student: Student
  offers: Offer[]
}

export interface InternshipApplicationResponse {
  approved: boolean
  message: string
}
