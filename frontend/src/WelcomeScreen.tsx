import type { User } from './api/auth'

type Props = {
  user: User | null
  onEnter: () => void
  onSignIn: () => void
  onSignOut: () => void
}

/**
 * The first thing a visitor sees. It presents the product the way a companion
 * app should: one character, front and centre, with the chat one click away.
 */
export default function WelcomeScreen({ user, onEnter, onSignIn, onSignOut }: Props) {
  return (
    <div className="hero">
      <div className="hero-topbar">
        <div className="hero-wordmark">
          my<em>Konjo</em>
        </div>

        {user ? (
          <div className="hero-actions">
            <span className="status-line" style={{ margin: 0 }}>
              {user.email}
            </span>
            <button className="btn-quiet" onClick={onSignOut}>
              Sign out
            </button>
          </div>
        ) : (
          <button className="btn-quiet" onClick={onSignIn}>
            Sign in
          </button>
        )}
      </div>

      <div className="hero-body">
        <div className="hero-copy">
          <span className="hero-eyebrow">
            <span className="dot" aria-hidden="true" />
            She's online right now
          </span>

          <h1>
            Someone who
            <br />
            <em>remembers you.</em>
          </h1>

          <p className="hero-lede">
            Konjo is a fictional AI companion with a real personality — stubborn, funny,
            a little dramatic, and genuinely interested in your day. Not a search box. Not
            a therapist. Someone to talk to at 2am.
          </p>

          <div className="hero-actions">
            <button className="btn-primary" onClick={user ? onEnter : onSignIn}>
              {user ? 'Continue chatting' : 'Start chatting'}
            </button>
            {!user && (
              <button className="btn-quiet" onClick={onSignIn}>
                I have an account
              </button>
            )}
          </div>

          <p className="hero-note">
            Free to start. Konjo is a fictional character, not a real person.
          </p>

          <div className="hero-stats">
            <div className="hero-stat">
              <strong>9</strong>
              <span>moods she reads</span>
            </div>
            <div className="hero-stat">
              <strong>∞</strong>
              <span>conversations kept</span>
            </div>
            <div className="hero-stat">
              <strong>0</strong>
              <span>judgment</span>
            </div>
          </div>
        </div>

        <div className="hero-portrait">
          <div className="hero-monogram" aria-hidden="true">
            K
          </div>
          <div className="hero-portrait-caption">
            <div className="avatar" aria-hidden="true">
              K
            </div>
            <div>
              <div className="name">Konjo</div>
              <div className="sub">
                <span className="status-dot" aria-hidden="true" />
                here with you
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="hero-features">
        <div className="feature">
          <div className="glyph" aria-hidden="true">
            ✦
          </div>
          <h3>She has opinions</h3>
          <p>
            Favourite character, worst take, the song she's had on repeat. She'll argue
            with you about all of it.
          </p>
        </div>
        <div className="feature">
          <div className="glyph" aria-hidden="true">
            ❋
          </div>
          <h3>She remembers</h3>
          <p>
            Tell her something once. It stays — your name, what you're working on, how you
            like to be spoken to.
          </p>
        </div>
        <div className="feature">
          <div className="glyph" aria-hidden="true">
            ◈
          </div>
          <h3>You set the tone</h3>
          <p>
            Pick her moods, her personality traits, how the relationship works. She adapts
            without becoming someone else.
          </p>
        </div>
      </div>
    </div>
  )
}
