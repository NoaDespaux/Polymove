import { useEffect, useMemo, useState } from 'react'
import { fetchStudentNotifications, markNotificationAsRead } from '../api/notifications'
import type { Notification } from '../types/api'

interface NotificationCenterProps {
  studentId: number
}

type NotificationsStatus = 'idle' | 'loading' | 'success' | 'error'

export function NotificationCenter({ studentId }: NotificationCenterProps) {
  const [status, setStatus] = useState<NotificationsStatus>('idle')
  const [notifications, setNotifications] = useState<Notification[]>([])
  const [error, setError] = useState<string | null>(null)
  const [pendingReadId, setPendingReadId] = useState<number | null>(null)

  useEffect(() => {
    loadNotifications()
  }, [studentId])

  const unreadCount = useMemo(
    () => notifications.filter((item) => !item.read).length,
    [notifications],
  )

  async function loadNotifications() {
    setStatus('loading')
    setError(null)

    try {
      const data = await fetchStudentNotifications(studentId)
      setNotifications(data)
      setStatus('success')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
      setStatus('error')
    }
  }

  async function handleMarkAsRead(notificationId: number) {
    setPendingReadId(notificationId)

    try {
      await markNotificationAsRead(notificationId)
      setNotifications((previous) =>
        previous.map((item) => (
          item.id === notificationId
            ? { ...item, read: true }
            : item
        )),
      )
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setPendingReadId(null)
    }
  }

  return (
    <section className="rounded-2xl border border-white/10 bg-surface p-5 flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <h2 className="text-lg font-bold text-white">Notification Center</h2>
          <span className="rounded-full bg-chip px-2 py-0.5 text-xs text-muted">
            {unreadCount} unread
          </span>
        </div>

        <button
          onClick={loadNotifications}
          className="rounded-lg border border-white/10 px-3 py-1.5 text-xs font-medium text-muted transition-colors hover:border-white/30 hover:text-white"
        >
          Refresh
        </button>
      </div>

      {status === 'loading' && (
        <div className="flex items-center gap-3 py-3 text-sm text-muted">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-white/10 border-t-accent" />
          Loading notifications...
        </div>
      )}

      {status === 'error' && (
        <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-400">
          {error}
        </div>
      )}

      {status === 'success' && notifications.length === 0 && (
        <p className="text-sm text-muted">
          No notifications yet. New matching offers will appear here.
        </p>
      )}

      {status === 'success' && notifications.length > 0 && (
        <ul className="flex flex-col gap-3">
          {notifications.map((item) => (
            <li
              key={item.id}
              className={[
                'rounded-xl border px-4 py-3 flex flex-col gap-2',
                item.read
                  ? 'border-white/10 bg-black/10'
                  : 'border-accent/30 bg-accent/10',
              ].join(' ')}
            >
              <div className="flex items-start justify-between gap-3">
                <p className={['text-sm', item.read ? 'text-muted' : 'text-white'].join(' ')}>{item.message}</p>
                {!item.read && (
                  <span className="rounded-full bg-accent px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-white">
                    New
                  </span>
                )}
              </div>

              <div className="flex items-center justify-between text-xs text-muted">
                <span>Offer #{item.offerId}</span>
                <button
                  onClick={() => handleMarkAsRead(item.id)}
                  disabled={item.read || pendingReadId === item.id}
                  className="rounded-md border border-white/10 px-2 py-1 transition-colors hover:border-white/30 hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {item.read ? 'Read' : pendingReadId === item.id ? 'Marking...' : 'Mark as read'}
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {status !== 'error' && error && (
        <p className="text-xs text-red-400">{error}</p>
      )}
    </section>
  )
}
