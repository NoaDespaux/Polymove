import type { Notification } from '../types/api'

export async function fetchStudentNotifications(studentId: number): Promise<Notification[]> {
  const res = await fetch(`/api/students/${studentId}/notifications`)

  if (res.status === 404) throw new Error('Student not found')
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }

  return res.json() as Promise<Notification[]>
}

export async function markNotificationAsRead(notificationId: number): Promise<void> {
  const res = await fetch(`/api/notifications/${notificationId}/read`, {
    method: 'PUT',
  })

  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${res.status}: ${text}`)
  }
}
