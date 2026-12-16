import { useState } from 'react'
import type { Conversation } from './api/conversations'
import { LogoutIcon, PencilIcon, PlusIcon, SettingsIcon, XIcon } from './Icons'

type Props = {
  conversations: Conversation[]
  activeId: string | null
  onSelect: (id: string) => void
  onNew: () => void
  onDelete: (id: string) => void
  onRename: (id: string, title: string) => void
  onSettings: () => void
  onSignOut: () => void
}

/** Relative time for the list, coarse on purpose: exact minutes are noise here. */
function when(iso: string): string {
  const then = new Date(iso).getTime()
  if (Number.isNaN(then)) return ''

  const minutes = Math.floor((Date.now() - then) / 60000)
  if (minutes < 1) return 'now'
  if (minutes < 60) return `${minutes}m`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h`
  const days = Math.floor(hours / 24)
  if (days < 7) return `${days}d`
  return new Date(then).toLocaleDateString()
}

export default function ConversationList({
  conversations,
  activeId,
  onSelect,
  onNew,
  onDelete,
  onRename,
  onSettings,
  onSignOut,
}: Props) {
  const [editingId, setEditingId] = useState<string | null>(null)
  const [draft, setDraft] = useState('')

  function startRename(c: Conversation) {
    setEditingId(c.id)
    setDraft(c.title)
  }

  function commitRename(id: string) {
    const title = draft.trim()
    setEditingId(null)
    if (title) onRename(id, title)
  }

  return (
    <aside className="sidebar">
      <div className="sidebar-brand">
        <h1>
          my<em>Konjo</em>
        </h1>
        <p>your companion</p>
      </div>

      <button className="new-conversation" onClick={onNew}>
        <PlusIcon size={16} />
        New conversation
      </button>

      {conversations.length > 0 && (
        <div className="conversation-head">
          <span className="list-label">Recent</span>
        </div>
      )}

      <div className="conversation-list">
        {conversations.length === 0 && (
          <p className="sidebar-empty">No conversations yet. She's waiting.</p>
        )}

        {conversations.map((c) => {
          const active = c.id === activeId
          return (
            <div key={c.id} className={active ? 'conversation active' : 'conversation'}>
              {editingId === c.id ? (
                <input
                  className="rename-input"
                  value={draft}
                  autoFocus
                  onChange={(e) => setDraft(e.target.value)}
                  onBlur={() => commitRename(c.id)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') commitRename(c.id)
                    if (e.key === 'Escape') setEditingId(null)
                  }}
                />
              ) : (
                <button className="conversation-main" onClick={() => onSelect(c.id)}>
                  <span className="conversation-title">{c.title}</span>
                  {c.preview && <span className="conversation-preview">{c.preview}</span>}
                  <span className="conversation-time">{when(c.updated_at)}</span>
                </button>
              )}

              <div className="conversation-actions">
                <button
                  className="icon"
                  title="Rename"
                  aria-label="Rename conversation"
                  onClick={() => startRename(c)}
                >
                  <PencilIcon size={13} strokeWidth={1.5} />
                </button>
                <button
                  className="icon danger"
                  title="Delete"
                  aria-label="Delete conversation"
                  onClick={() => onDelete(c.id)}
                >
                  <XIcon size={14} strokeWidth={1.5} />
                </button>
              </div>
            </div>
          )
        })}
      </div>

      <div className="sidebar-foot">
        <div className="sidebar-foot-label">Account</div>
        <button className="sidebar-link" onClick={onSettings}>
          <SettingsIcon size={17} />
          Settings
        </button>
        <button className="sidebar-link" onClick={onSignOut}>
          <LogoutIcon size={17} />
          Sign out
        </button>
      </div>
    </aside>
  )
}
