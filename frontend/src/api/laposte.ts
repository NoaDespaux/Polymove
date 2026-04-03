import type { SubscriberPreferences, SubscriberUpdate } from '../types/api'

export async function fetchSubscriberPreferences(studentId: number): Promise<SubscriberPreferences> {
  const res = await fetch(`/laposte-api/subscribers/${studentId}`)

  if (res.status === 404) throw new Error('Subscriber not found')
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<SubscriberPreferences>
}

export async function updateSubscriberPreferences(
  studentId: number,
  payload: SubscriberUpdate,
): Promise<SubscriberPreferences> {
  const res = await fetch(`/laposte-api/subscribers/${studentId}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })

  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<SubscriberPreferences>
}

export async function unsubscribeSubscriber(studentId: number): Promise<void> {
  const res = await fetch(`/laposte-api/subscribers/${studentId}`, {
    method: 'DELETE',
  })

  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }
}
