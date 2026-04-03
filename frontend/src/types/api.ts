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

export interface Notification {
  id: number
  studentId: number
  type: string
  offerId: string
  message: string
  read: boolean
}

export type SubscriberChannel = 'email' | 'discord'

export interface SubscriberPreferences {
  studentId: number
  domain: string
  channel: SubscriberChannel
  contact: string
  enabled: boolean
}

export interface SubscriberUpdate {
  domain?: string
  channel?: SubscriberChannel
  contact?: string
  enabled?: boolean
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
