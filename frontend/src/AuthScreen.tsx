import { useState, type FormEvent } from 'react'
import { login, register, type User } from './api/auth'

type Props = {
  onAuthed: (user: User) => void
  onBack?: () => void
}

export default function AuthScreen({ onAuthed, onBack }: Props) {
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return

    setBusy(true)
    setError(null)
    try {
      const result = mode === 'login' ? await login(email, password) : await register(email, password)
      onAuthed(result.user)
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="auth-shell">
      <aside className="auth-aside" aria-hidden="true">
        <div className="hero-wordmark">
          my<em>Konjo</em>
        </div>

        <div className="auth-monogram">K</div>

        <div className="auth-quote">
          <blockquote>
            "You're back. Not that I was counting or anything."
          </blockquote>
          <cite>— Konjo</cite>
        </div>
      </aside>

      <div className="auth-panel">
        <div className="auth-card">
          {onBack && (
            <button className="btn-quiet" onClick={onBack} style={{ marginBottom: '1.5rem' }}>
              ← Back
            </button>
          )}

          <div className="avatar" aria-hidden="true">
            K
          </div>
          <h1>{mode === 'login' ? 'Welcome back' : 'Create your account'}</h1>
          <p className="auth-sub">
            {mode === 'login'
              ? 'She noticed you were gone.'
              : 'One account, one companion. It takes ten seconds.'}
          </p>

          <form onSubmit={submit}>
            <label>
              <span>Email</span>
              <input
                type="email"
                autoComplete="email"
                placeholder="you@example.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </label>

            <label>
              <span>Password</span>
              <input
                type="password"
                autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                placeholder={mode === 'register' ? 'At least 8 characters' : '••••••••'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                minLength={8}
                required
              />
            </label>

            {error && <div className="auth-error">{error}</div>}

            <button className="btn-primary auth-submit" type="submit" disabled={busy}>
              {busy ? '…' : mode === 'login' ? 'Sign in' : 'Create account'}
            </button>
          </form>

          <button
            className="auth-switch"
            type="button"
            onClick={() => {
              setMode(mode === 'login' ? 'register' : 'login')
              setError(null)
            }}
          >
            {mode === 'login' ? (
              <>
                New here? <strong>Create an account</strong>
              </>
            ) : (
              <>
                Already have an account? <strong>Sign in</strong>
              </>
            )}
          </button>

          <small className="disclosure">Konjo is a fictional AI companion.</small>
        </div>
      </div>
    </div>
  )
}
