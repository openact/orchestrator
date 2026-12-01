import type { ServerEvent } from './types'

// Connects to the SSE endpoint and forwards parsed events. Returns a cleanup
// function. Reconnects automatically after a short delay.
export function useSSE(onEvent: (ev: ServerEvent) => void): () => void {
  let es: EventSource | null = null
  let stopped = false
  let reconnectTimer: ReturnType<typeof setTimeout> | undefined

  function connect() {
    if (stopped) return
    es = new EventSource('/api/events')
    es.onmessage = (e) => {
      try {
        onEvent(JSON.parse(e.data) as ServerEvent)
      } catch {
        // ignore malformed frames
      }
    }
    es.onerror = () => {
      es?.close()
      es = null
      if (!stopped) reconnectTimer = setTimeout(connect, 2000)
    }
  }

  connect()
  return () => {
    stopped = true
    clearTimeout(reconnectTimer)
    es?.close()
  }
}
