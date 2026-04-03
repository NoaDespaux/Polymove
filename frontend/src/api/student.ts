import type { Student, RecommendedOffersResponse, SortCategory, InternshipApplicationResponse } from '../types/api'

export async function fetchStudent(id: number): Promise<Student> {
  const res = await fetch(`/api/student/${id}`)
  if (res.status === 404) throw new Error('Student not found')
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }
  return res.json() as Promise<Student>
}

export async function fetchRecommendedOffers(
  studentId: number,
  sortBy?: SortCategory,
  limit = 10,
): Promise<RecommendedOffersResponse> {
  const query = new URLSearchParams({ limit: String(limit) })
  if (sortBy) query.set('sort_by', sortBy)

  const res = await fetch(`/api/students/${studentId}/recommended-offers?${query}`)
  if (res.status === 404) throw new Error('Student not found')
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }
  return res.json() as Promise<RecommendedOffersResponse>
}

export async function applyForInternship(
  studentId: number,
  offerId: string,
): Promise<InternshipApplicationResponse> {
  const res = await fetch('/api/internship', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      studentId,
      offerId,
    }),
  })

  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<InternshipApplicationResponse>
}

export async function updateStudent(
  studentId: number,
  payload: Partial<Pick<Student, 'firstname' | 'name' | 'domain'>>,
): Promise<Student> {
  const res = await fetch(`/api/student/${studentId}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })

  if (res.status === 404) throw new Error('Student not found')
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<Student>
}
