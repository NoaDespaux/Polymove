import type { OffersResponse } from '../types/api'

export interface FetchOffersParams {
  city?: string
  domain?: string
  limit?: number
}

export async function fetchOffers(params: FetchOffersParams): Promise<OffersResponse> {
  const query = new URLSearchParams()
  if (params.city)   query.set('city',   params.city)
  if (params.domain) query.set('domain', params.domain)
  if (params.limit)  query.set('limit',  String(params.limit))

  const res = await fetch(`/api/offers?${query.toString()}`)

  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<OffersResponse>
}
