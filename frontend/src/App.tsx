import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { fetchHistory, streamChat, UnauthorizedError, type Emotion } from './api/chat'
import { currentUser, logout, type User } from './api/auth'
import {
  deleteConversation,
  fetchConversations,
  renameConversation,
  type Conversation,
} from './api/conversations'
import AuthScreen from './AuthScreen'
import ConversationList from './ConversationList'
import ModeSelect from './ModeSelect'
import SettingsScreen from './SettingsScreen'
import WelcomeScreen from './WelcomeScreen'
import { MenuIcon, SendIcon, StopIcon } from './Icons'

type Role = 'user' | 'assistant'

type Message = {
  id: string
  role: Role
  content: string
  status: 'streaming' | 'complete' | 'failed'
  emotion?: Emotion
}

const MODES = ['romantic', 'casual', 'playful', 'supportive', 'roleplay'] as const
type Mode = (typeof MODES)[number]

// Scoped per user so switching accounts on one browser never reopens someone
// else's conversation.
const sessionKey = (userId: string) => `mykonjo.session.${userId}`

export default function App() {
  const [messages, setMessages] = useState<Message[]>([])
  const [sessionId, setSessionId] = useState<string | null>(null)
  const [user, setUser] = useState<User | null | undefined>(undefined)
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [input, setInput] = useState('')
  const [mode, setMode] = useState<Mode>('romantic')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [showSettings, setShowSettings] = useState(false)
  const [sidebarOpen, setSidebarOpen] = useState(false)
  // The landing page shows before the chat. Signing in from it lands in the
  // chat, so `view` and authentication are separate states.
  const [view, setView] = useState<'welcome' | 'auth' | 'chat'>('welcome')
  // The avatar's current expression. It follows the newest assistant reply and
  // never feeds back into the conversation.
  const [emotion, setEmotion] = useState<Emotion>('neutral')

  const abortRef = useRef<AbortController | null>(null)
  const bottomRef = useRef<HTMLDivElement | null>(null)

  // The session id used when sending. State alone is not enough: `send` runs in
  // a closure that may still hold the previous conversation's id if the user
  // starts a new chat and types before React re-renders. This ref updates
  // synchronously, so a message can never be posted to the conversation the
  // user just left.
  const sessionRef = useRef<string | null>(null)

  // Monotonic epoch for in-flight requests. Switching conversations bumps it,
  // which makes every late SSE event, error, and cleanup from the previous
  // request a no-op instead of re-attaching the UI to the old session.
  const epochRef = useRef(0)

  /** Sets the active conversation in state, the send ref, and localStorage together. */
  function assignSession(id: string | null) {
    sessionRef.current = id
    setSessionId(id)
    if (user) {
      if (id) localStorage.setItem(sessionKey(user.id), id)
      else localStorage.removeItem(sessionKey(user.id))
    }
  }

  useEffect(() => {
    let cancelled = false
    currentUser()
      .then((u) => {
        if (cancelled) return
        setUser(u)
        if (u) {
          const stored = localStorage.getItem(sessionKey(u.id))
          sessionRef.current = stored
          setSessionId(stored)
          // A returning user lands in the app, not on the landing page.
          setView('chat')
        }
      })
      .catch(() => {
        if (!cancelled) setUser(null)
      })
    return () => {
      cancelled = true
    }
  }, [])

  // Load the list whenever a user is present, and again after the first reply
  // creates a conversation.
  async function reloadConversations() {
    try {
      setConversations(await fetchConversations())
    } catch {
      // The sidebar is non-critical; a failure here must not blank the chat.
    }
  }

  useEffect(() => {
    if (!user) {
      setConversations([])
      return
    }
    let cancelled = false
    fetchConversations()
      .then((list) => {
        if (!cancelled) setConversations(list)
      })
      .catch(() => {
        // The sidebar is non-critical; a failure here must not blank the chat.
      })
    return () => {
      cancelled = true
    }
  }, [user])

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  // Restore the saved conversation when the app opens. Skipped once the
  // conversation is already on screen, so a new session created mid-chat does
  // not overwrite the streaming reply.
  useEffect(() => {
    if (!user || !sessionId || messages.length > 0) return

    // Guard against a slow history response landing after the user switched
    // away: only apply it if this session is still the active one.
    let cancelled = false
    fetchHistory(sessionId)
      .then((data) => {
        if (cancelled || sessionRef.current !== sessionId) return
        setMessages(
          data.messages.map((m) => ({
            id: m.id,
            role: m.role,
            content: m.content,
            status: 'complete' as const,
          })),
        )
        if (data.mode) setMode(data.mode as Mode)
        // Reflect the last thing she said, so reopening a chat restores her
        // expression too.
        const lastAssistant = [...data.messages].reverse().find((m) => m.role === 'assistant')
        setEmotion(lastAssistant?.emotion ?? 'neutral')
      })
      .catch((err) => {
        if (cancelled || sessionRef.current !== sessionId) return
        sessionRef.current = null
        setSessionId(null)
        if (user) localStorage.removeItem(sessionKey(user.id))
        if (err instanceof UnauthorizedError) setUser(null)
      })

    return () => {
      cancelled = true
    }
  }, [sessionId, user])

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

    // Capture the epoch for this request. Any callback that finds the epoch
    // changed knows the user moved on and must not touch the conversation.
    const epoch = epochRef.current
    const isCurrent = () => epochRef.current === epoch
    const targetSession = sessionRef.current

    try {
      await streamChat({
        sessionId: targetSession ?? undefined,
        message: text,
        mode,
        signal: controller.signal,
        onEvent: (event) => {
          // A late event from a conversation the user already left. Dropping it
          // is what stops "she still remembers the old chat".
          if (!isCurrent()) return

          switch (event.type) {
            case 'meta':
              if (event.sessionId) {
                const created = !targetSession
                assignSession(event.sessionId)
                // A new session gets its title from this first message, so the
                // sidebar only needs refreshing when one was created.
                if (created) void reloadConversations()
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
              setEmotion(event.emotion)
              setMessages((prev) =>
                prev.map((m) =>
                  m.id === assistantId
                    ? {
                        ...m,
                        status: event.status === 'complete' ? 'complete' : 'failed',
                        emotion: event.emotion,
                      }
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
      if (!isCurrent()) return
      if (err instanceof UnauthorizedError) {
        setUser(null)
      } else if ((err as Error).name !== 'AbortError') {
        setError((err as Error).message)
      }
      setMessages((prev) =>
        prev.map((m) => (m.id === assistantId && m.status === 'streaming' ? { ...m, status: 'failed' } : m)),
      )
    } finally {
      // Only the request that still owns the conversation may clear the busy
      // flag; otherwise a stale request would unlock the composer mid-switch.
      if (isCurrent()) {
        setBusy(false)
        abortRef.current = null
      }
    }
  }

  function stop() {
    abortRef.current?.abort()
  }

  /**
   * Detaches from whatever conversation is open: aborts the stream, invalidates
   * its callbacks, and clears the transcript. Every switch goes through here so
   * a stale request can never write into the new conversation.
   */
  function detach() {
    epochRef.current += 1
    abortRef.current?.abort()
    abortRef.current = null
    setBusy(false)
    setMessages([])
    setError(null)
    setEmotion('neutral')
  }

  function newConversation() {
    detach()
    assignSession(null)
    setSidebarOpen(false)
  }

  /** Switch to an existing conversation and load its history. */
  function openConversation(id: string) {
    detach()
    assignSession(id)
    setSidebarOpen(false)
  }

  async function removeConversation(id: string) {
    try {
      await deleteConversation(id)
    } catch (err) {
      setError((err as Error).message)
      return
    }

    // Deleting the open conversation leaves the chat blank and unattached.
    if (id === sessionRef.current) {
      newConversation()
    }
    await reloadConversations()
  }

  async function rename(id: string, title: string) {
    setConversations((prev) => prev.map((c) => (c.id === id ? { ...c, title } : c)))
    try {
      await renameConversation(id, title)
    } catch (err) {
      setError((err as Error).message)
      await reloadConversations()
    }
  }

  async function signOut() {
    detach()
    await logout()
    if (user) localStorage.removeItem(sessionKey(user.id))
    sessionRef.current = null
    setUser(null)
    setSessionId(null)
    setSidebarOpen(false)
    setView('welcome')
  }

  function onAuthed(u: User) {
    // Clear anything left from a previous session or account so the restore
    // effect runs against this user's own conversation.
    detach()
    setUser(u)
    assignSession(localStorage.getItem(sessionKey(u.id)))
    setView('chat')
  }

  if (user === undefined) {
    return (
      <div className="app">
        <div className="empty">
          <p>Loading…</p>
        </div>
      </div>
    )
  }

  // The landing page routes into auth when nobody is signed in, and straight
  // back into the chat when someone already is.
  if (view === 'welcome') {
    return (
      <WelcomeScreen
        user={user}
        onEnter={() => setView(user ? 'chat' : 'auth')}
        onSignIn={() => setView('auth')}
        onSignOut={() => {
          void signOut()
          setView('welcome')
        }}
      />
    )
  }

  if (user === null) {
    return <AuthScreen onAuthed={onAuthed} onBack={() => setView('welcome')} />
  }

  if (showSettings) {
    return <SettingsScreen onClose={() => setShowSettings(false)} />
  }

  function onKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      void send()
    }
  }

  const composer = (
    <div className="composer">
      <textarea
        value={input}
        onChange={(e) => setInput(e.target.value)}
        onKeyDown={onKeyDown}
        placeholder="Message"
        rows={1}
        maxLength={4000}
      />
      {busy ? (
        <button className="send stop" onClick={stop} aria-label="Stop generating">
          <StopIcon size={14} />
        </button>
      ) : (
        <button
          className="send"
          onClick={() => void send()}
          disabled={!input.trim()}
          aria-label="Send message"
        >
          <SendIcon size={16} />
        </button>
      )}
    </div>
  )

  return (
    <div className={sidebarOpen ? 'layout sidebar-open' : 'layout'}>
      <ConversationList
        conversations={conversations}
        activeId={sessionId}
        onSelect={openConversation}
        onNew={newConversation}
        onDelete={(id) => void removeConversation(id)}
        onRename={(id, title) => void rename(id, title)}
        onSettings={() => {
          setSidebarOpen(false)
          setShowSettings(true)
        }}
        onSignOut={() => void signOut()}
      />

      <div className="app">
        <header className="header">
          <div className="identity">
            <button
              className="icon sidebar-toggle"
              aria-label="Toggle conversations"
              onClick={() => setSidebarOpen((open) => !open)}
            >
              <MenuIcon size={18} />
            </button>
            <div className="avatar" aria-hidden="true">
              K
            </div>
            <div>
              <h1>Konjo</h1>
              <p className="status-line">
                <span
                  className={busy ? 'status-dot thinking' : 'status-dot'}
                  aria-hidden="true"
                />
                {busy ? 'typing…' : 'online'}
              </p>
            </div>
          </div>

          <div className="controls">
            <ModeSelect value={mode} options={MODES} onChange={setMode} />
          </div>
        </header>

        <main className="chat">
          {messages.length === 0 && (
            <div className="chat-intro">
              <span className="chat-intro-badge">K</span>
              <p>
                This is the start of your conversation with <strong>Konjo</strong>.
              </p>
              <span className="chat-intro-hint">
                Konjo is a fictional AI companion. Say hello to begin.
              </span>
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
                    <span className="typing-dots" aria-label="typing">
                      <i />
                      <i />
                      <i />
                    </span>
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

        <footer className="composer-dock">{composer}</footer>
      </div>

      {sidebarOpen && (
        <button
          className="sidebar-scrim"
          aria-label="Close conversations"
          onClick={() => setSidebarOpen(false)}
        />
      )}
    </div>
  )
}
