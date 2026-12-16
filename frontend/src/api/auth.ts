export type User = {
  id: string
  email: string
}

type AuthResponse = {
  user: User
}

async function post(path: string, body: unknown): Promise<AuthResponse> {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify(body),
  })

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data?.error ?? `Request failed (${res.status})`)
  }
  return data as AuthResponse
}

export function register(email: string, password: string) {
  return post('/api/v1/auth/register', { email, password })
}

export function login(email: string, password: string) {
  return post('/api/v1/auth/login', { email, password })
}

export async function logout(): Promise<void> {
  await fetch('/api/v1/auth/logout', {
    method: 'POST',
    credentials: 'include',
  })
}

/** Returns the signed-in user, or null when there is no valid session. */
export async function currentUser(): Promise<User | null> {
  const res = await fetch('/api/v1/auth/me', { credentials: 'include' })
  if (res.status === 401) {
    return null
  }
  if (!res.ok) {
    throw new Error(`Request failed (${res.status})`)
  }
  const data = await res.json()
  return (data?.user as User) ?? null
}
