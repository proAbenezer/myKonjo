export type Conversation = {
  id: string
  title: string
  mode: string
  preview: string
  created_at: string
  updated_at: string
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
  })

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data?.error ?? `Request failed (${res.status})`)
  }
  return data as T
}

export async function fetchConversations(): Promise<Conversation[]> {
  const data = await request<{ conversations: Conversation[] }>('/api/v1/conversations')
  return Array.isArray(data.conversations) ? data.conversations : []
}

export function renameConversation(id: string, title: string) {
  return request<{ title: string }>(`/api/v1/conversations/${id}`, {
    method: 'PATCH',
    body: JSON.stringify({ title }),
  })
}

export function deleteConversation(id: string) {
  return request<{ status: string }>(`/api/v1/conversations/${id}`, { method: 'DELETE' })
}
