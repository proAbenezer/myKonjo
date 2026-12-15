import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { fetchHistory, streamChat } from './api/chat'

type Role = 'user' | 'assistant'

type Message = {
  id: string
  role: Role
  content: string
  status: 'streaming' | 'complete' | 'failed'
}

const MODES = ['romantic', 'casual', 'playful', 'supportive', 'roleplay'] as const
type Mode = (typeof MODES)[number]

const SESSION_KEY = 'mykonjo.session'

export default function App() {
  const [messages, setMessages] = useState<Message[]>([])
  const [sessionId, setSessionId] = useState<string | null>(() =>
    localStorage.getItem(SESSION_KEY),
  )
  const [input, setInput] = useState('')
  const [mode, setMode] = useState<Mode>('romantic')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const abortRef = useRef<AbortController | null>(null)
  const bottomRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  // Restore the saved conversation when the app opens. Skipped once the
  // conversation is already on screen, so a new session created mid-chat does
  // not overwrite the streaming reply.
  useEffect(() => {
    if (!sessionId || messages.length > 0) return

    let cancelled = false
    fetchHistory(sessionId)
      .then((data) => {
        if (cancelled) return
        setMessages(
          data.messages.map((m) => ({
            id: m.id,
            role: m.role,
            content: m.content,
            status: 'complete' as const,
          })),
        )
        if (data.mode) setMode(data.mode as Mode)
      })
      .catch(() => {
        if (cancelled) return
        localStorage.removeItem(SESSION_KEY)
        setSessionId(null)
      })

    return () => {
      cancelled = true
    }
  }, [sessionId])

  async function send() {
    const text = input.trim()
    if (!text || busy) return

    const assistantId = crypto.randomUUID()
    const userMessage: Message = {
      id: crypto.randomUUID(),
      role: 'user',
      content: text,
      status: 'complete',
    }
    const assistantMessage: Message = {
      id: assistantId,
      role: 'assistant',
      content: '',
      status: 'streaming',
    }

    setInput('')
    setError(null)
    setBusy(true)
    setMessages((prev) => [...prev, userMessage, assistantMessage])

    const controller = new AbortController()
    abortRef.current = controller

    try {
      await streamChat({
        sessionId: sessionId ?? undefined,
        message: text,
        mode,
        signal: controller.signal,
        onEvent: (event) => {
          switch (event.type) {
            case 'meta':
              if (event.sessionId) {
                setSessionId(event.sessionId)
                localStorage.setItem(SESSION_KEY, event.sessionId)
              }
              break
            case 'delta':
              setMessages((prev) =>
                prev.map((m) =>
                  m.id === assistantId ? { ...m, content: m.content + event.text } : m,
                ),
              )
              break
            case 'done':
              setMessages((prev) =>
                prev.map((m) =>
                  m.id === assistantId
                    ? { ...m, status: event.status === 'complete' ? 'complete' : 'failed' }
                    : m,
                ),
              )
              break
            case 'error':
              setError(event.message)
              setMessages((prev) =>
                prev.map((m) => (m.id === assistantId ? { ...m, status: 'failed' } : m)),
              )
              break
          }
        },
      })
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        setError((err as Error).message)
      }
      setMessages((prev) =>
        prev.map((m) => (m.id === assistantId && m.status === 'streaming' ? { ...m, status: 'failed' } : m)),
      )
    } finally {
      setBusy(false)
      abortRef.current = null
    }
  }

  function stop() {
    abortRef.current?.abort()
  }

  function newConversation() {
    abortRef.current?.abort()
    localStorage.removeItem(SESSION_KEY)
    setSessionId(null)
    setMessages([])
    setError(null)
  }

  function onKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      void send()
    }
  }

  return (
    <div className="app">
      <header className="header">
        <div className="identity">
          <div className="avatar" aria-hidden="true">
            K
          </div>
          <div>
            <h1>Konjo</h1>
            <p className="status-line">
              {busy ? 'typing…' : sessionId ? 'here with you' : 'say hello'}
            </p>
          </div>
        </div>

        <div className="controls">
          <label className="mode">
            <span>Mood</span>
            <select value={mode} onChange={(e) => setMode(e.target.value as Mode)}>
              {MODES.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
          </label>
          <button className="ghost" onClick={newConversation}>
            New chat
          </button>
        </div>
      </header>

      <main className="chat">
        {messages.length === 0 && (
          <div className="empty">
            <p>She's waiting.</p>
            <span>Type something below to start a conversation.</span>
            <small className="disclosure">Konjo is a fictional AI companion.</small>
          </div>
        )}

        {messages.map((message) => {
          if (message.role === 'user') {
            return (
              <article key={message.id} className="bubble user">
                <div className="content">{message.content}</div>
              </article>
            )
          }

          // Assistant replies use line breaks to simulate separate texts.
          const parts = message.content
            .split('\n')
            .map((line) => line.trim())
            .filter(Boolean)

          return (
            <div key={message.id} className="assistant-group">
              {parts.length === 0 && message.status === 'streaming' && (
                <article className="bubble assistant">
                  <div className="content">…</div>
                </article>
              )}
              {parts.map((part, index) => (
                <article key={index} className="bubble assistant">
                  <div className="content">{part}</div>
                </article>
              ))}
              {message.status === 'failed' && <div className="failed">no reply</div>}
            </div>
          )
        })}

        {error && <div className="error">{error}</div>}
        <div ref={bottomRef} />
      </main>

      <footer className="composer">
        <textarea
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={onKeyDown}
          placeholder="Say something…"
          rows={1}
          maxLength={4000}
        />
        {busy ? (
          <button className="send stop" onClick={stop}>
            Stop
          </button>
        ) : (
          <button className="send" onClick={() => void send()} disabled={!input.trim()}>
            Send
          </button>
        )}
      </footer>
    </div>
  )
}
