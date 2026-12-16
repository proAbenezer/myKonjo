export type HistoryMessage = {
  id: string
  role: 'user' | 'assistant'
  content: string
  emotion?: Emotion
}

/** Avatar expression reported by the backend, independent of the text. */
export type Emotion =
  | 'neutral'
  | 'warm'
  | 'happy'
  | 'playful'
  | 'shy'
  | 'sad'
  | 'concerned'
  | 'angry'
  | 'thinking'

export type HistoryResponse = {
  sessionId: string
  mode: string
  messages: HistoryMessage[]
}

/** Thrown when the server rejects the session cookie, so callers can re-auth. */
export class UnauthorizedError extends Error {}

export async function fetchHistory(sessionId: string): Promise<HistoryResponse> {
  const res = await fetch(`/api/v1/sessions/${sessionId}/messages`, {
    headers: { Accept: 'application/json' },
    credentials: 'include',
  })
  if (res.status === 401) {
    throw new UnauthorizedError('Your session expired. Please sign in again.')
  }
  if (!res.ok) {
    throw new Error(`History request failed (${res.status})`)
  }

  const body = await res.json()
  const messages: HistoryMessage[] = Array.isArray(body.messages)
    ? body.messages.map((m: Record<string, unknown>) => ({
        id: String(m.id ?? ''),
        role: m.role === 'assistant' ? 'assistant' : 'user',
        content: String(m.content ?? ''),
        emotion: typeof m.emotion === 'string' ? (m.emotion as Emotion) : undefined,
      }))
    : []

  return {
    sessionId: String(body.session_id ?? sessionId),
    mode: String(body.mode ?? ''),
    messages,
  }
}

export type ChatEvent =
  | { type: 'meta'; sessionId: string; messageId: string }
  | { type: 'delta'; text: string }
  | { type: 'done'; status: string; emotion: Emotion }
  | { type: 'error'; message: string }

type StreamChatArgs = {
  sessionId?: string
  message: string
  mode: string
  signal: AbortSignal
  onEvent: (event: ChatEvent) => void
}

/**
 * Sends a message and reads the SSE response incrementally.
 *
 * EventSource cannot POST, so the stream is consumed through fetch() and a
 * ReadableStream, as described in the architecture document.
 */
export async function streamChat({ sessionId, message, mode, signal, onEvent }: StreamChatArgs) {
  const res = await fetch('/api/v1/chat', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
    },
    credentials: 'include',
    body: JSON.stringify({ session_id: sessionId ?? '', message, mode }),
    signal,
  })

  if (!res.ok) {
    if (res.status === 401) {
      throw new UnauthorizedError('Your session expired. Please sign in again.')
    }
    let detail = ''
    try {
      const body = await res.json()
      detail = body?.error ?? ''
    } catch {
      // Non-JSON error body; the status code is all we have.
    }
    throw new Error(detail || `Request failed (${res.status})`)
  }
  if (!res.body) {
    throw new Error('Streaming is not supported by this browser.')
  }

  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { value, done } = await reader.read()
    if (done) break

    buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, '\n')

    let boundary = buffer.indexOf('\n\n')
    while (boundary !== -1) {
      const raw = buffer.slice(0, boundary)
      buffer = buffer.slice(boundary + 2)
      const event = parseFrame(raw)
      if (event) onEvent(event)
      boundary = buffer.indexOf('\n\n')
    }
  }
}

function parseFrame(raw: string): ChatEvent | null {
  let eventName = 'message'
  const dataLines: string[] = []

  for (const line of raw.split('\n')) {
    if (line.startsWith('event:')) {
      eventName = line.slice('event:'.length).trim()
    } else if (line.startsWith('data:')) {
      dataLines.push(line.slice('data:'.length).trim())
    }
  }

  if (dataLines.length === 0) return null

  let payload: Record<string, unknown>
  try {
    payload = JSON.parse(dataLines.join('\n'))
  } catch {
    return null
  }

  switch (eventName) {
    case 'meta':
      return {
        type: 'meta',
        sessionId: String(payload.session_id ?? ''),
        messageId: String(payload.message_id ?? ''),
      }
    case 'delta':
      return { type: 'delta', text: String(payload.text ?? '') }
    case 'done':
      return {
        type: 'done',
        status: String(payload.status ?? 'complete'),
        emotion: (typeof payload.emotion === 'string' ? payload.emotion : 'neutral') as Emotion,
      }
    case 'error':
      return { type: 'error', message: String(payload.message ?? 'Generation failed') }
    default:
      return null
  }
}
