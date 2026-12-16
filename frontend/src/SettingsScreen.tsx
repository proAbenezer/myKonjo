import { useEffect, useState } from 'react'
import {
  emptyProfile,
  emptyRelationship,
  fetchCatalog,
  fetchProfile,
  fetchRelationship,
  saveProfile,
  saveRelationship,
  type Catalog,
  type Profile,
  type Relationship,
} from './api/settings'

type Props = {
  onClose: () => void
}

type Tab = 'you' | 'her'

export default function SettingsScreen({ onClose }: Props) {
  const [tab, setTab] = useState<Tab>('you')
  const [profile, setProfile] = useState<Profile>(emptyProfile)
  const [relationship, setRelationship] = useState<Relationship>(emptyRelationship)
  const [catalog, setCatalog] = useState<Catalog | null>(null)
  const [interestsText, setInterestsText] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    let cancelled = false
    Promise.all([fetchProfile(), fetchRelationship(), fetchCatalog()])
      .then(([p, r, c]) => {
        if (cancelled) return
        setProfile(p)
        setInterestsText(p.interests.join(', '))
        setRelationship(r)
        setCatalog(c)
      })
      .catch((err) => {
        if (!cancelled) setError((err as Error).message)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  function toggle(list: string[], slug: string): string[] {
    return list.includes(slug) ? list.filter((s) => s !== slug) : [...list, slug]
  }

  async function save() {
    if (saving) return
    setSaving(true)
    setError(null)
    setSaved(false)
    try {
      const interests = interestsText
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)

      const [p, r] = await Promise.all([
        saveProfile({ ...profile, interests }),
        saveRelationship(relationship),
      ])
      setProfile(p)
      setInterestsText(p.interests.join(', '))
      setRelationship(r)
      setSaved(true)
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="settings-shell">
      <header className="settings-header">
        <div>
          <h1>Settings</h1>
          <p className="status-line">What she knows about you, and how you want her.</p>
        </div>
        <button className="btn-quiet" onClick={onClose}>
          Back to chat
        </button>
      </header>

      <nav className="settings-tabs">
        <button
          className={tab === 'you' ? 'tab active' : 'tab'}
          onClick={() => setTab('you')}
        >
          You
        </button>
        <button
          className={tab === 'her' ? 'tab active' : 'tab'}
          onClick={() => setTab('her')}
        >
          Her
        </button>
      </nav>

      {loading ? (
        <div className="empty">
          <p>Loading…</p>
        </div>
      ) : (
        <main className="settings-body">
          {tab === 'you' ? (
            <>
              <label className="field">
                <span>What should she call you?</span>
                <input
                  value={profile.display_name}
                  onChange={(e) => setProfile({ ...profile, display_name: e.target.value })}
                  placeholder="Your name or nickname"
                  maxLength={80}
                />
              </label>

              <label className="field">
                <span>About you</span>
                <textarea
                  value={profile.description}
                  onChange={(e) => setProfile({ ...profile, description: e.target.value })}
                  placeholder="Anything she should know: what you do, what you're like, what matters to you."
                  rows={5}
                  maxLength={4000}
                />
              </label>

              <label className="field">
                <span>Interests</span>
                <input
                  value={interestsText}
                  onChange={(e) => setInterestsText(e.target.value)}
                  placeholder="Comma separated: One Piece, math, lo-fi, cooking"
                />
                <small>Separate with commas. These are things she can bring up.</small>
              </label>

              <label className="field">
                <span>How you like to talk</span>
                <textarea
                  value={profile.preferences}
                  onChange={(e) => setProfile({ ...profile, preferences: e.target.value })}
                  placeholder="Short messages. Ask before giving advice. Don't baby me."
                  rows={3}
                  maxLength={4000}
                />
              </label>
            </>
          ) : (
            <>
              {catalog && (
                <section className="field">
                  <span>Personality traits</span>
                  <div className="chips">
                    {catalog.traits.map((t) => (
                      <button
                        key={t.slug}
                        type="button"
                        title={t.description}
                        className={relationship.traits.includes(t.slug) ? 'chip active' : 'chip'}
                        onClick={() =>
                          setRelationship({
                            ...relationship,
                            traits: toggle(relationship.traits, t.slug),
                          })
                        }
                      >
                        {t.label}
                      </button>
                    ))}
                  </div>
                </section>
              )}

              {catalog && (
                <section className="field">
                  <span>Relationship dynamic</span>
                  <div className="chips">
                    {catalog.dynamics.map((d) => (
                      <button
                        key={d.slug}
                        type="button"
                        title={d.description}
                        className={relationship.dynamics.includes(d.slug) ? 'chip active' : 'chip'}
                        onClick={() =>
                          setRelationship({
                            ...relationship,
                            dynamics: toggle(relationship.dynamics, d.slug),
                          })
                        }
                      >
                        {d.label}
                      </button>
                    ))}
                  </div>
                </section>
              )}

              <label className="field">
                <span>Your description of her</span>
                <textarea
                  value={relationship.custom_description}
                  onChange={(e) =>
                    setRelationship({ ...relationship, custom_description: e.target.value })
                  }
                  placeholder="How you picture her. Adds to who she already is; it can't replace her."
                  rows={4}
                  maxLength={4000}
                />
              </label>

              <label className="field">
                <span>Your instructions for her</span>
                <textarea
                  value={relationship.custom_instructions}
                  onChange={(e) =>
                    setRelationship({ ...relationship, custom_instructions: e.target.value })
                  }
                  placeholder="e.g. Tease me more. Never call me 'buddy'."
                  rows={3}
                  maxLength={4000}
                />
              </label>

              <label className="field">
                <span>How she speaks to you</span>
                <textarea
                  value={relationship.communication_preferences}
                  onChange={(e) =>
                    setRelationship({
                      ...relationship,
                      communication_preferences: e.target.value,
                    })
                  }
                  placeholder="Casual and teasing, not formal."
                  rows={2}
                  maxLength={4000}
                />
              </label>
            </>
          )}

          {error && <div className="auth-error">{error}</div>}

          <div className="settings-actions">
            <button className="btn-primary" onClick={() => void save()} disabled={saving}>
              {saving ? '…' : 'Save'}
            </button>
            {saved && <span className="saved-note">Saved. She'll remember.</span>}
          </div>
        </main>
      )}
    </div>
  )
}
