export type Profile = {
  display_name: string
  description: string
  interests: string[]
  preferences: string
}

export type Relationship = {
  relationship_type: string
  traits: string[]
  dynamics: string[]
  communication_preferences: string
  custom_description: string
  custom_instructions: string
}

export type CatalogOption = {
  slug: string
  label: string
  description: string
}

export type Catalog = {
  traits: CatalogOption[]
  dynamics: CatalogOption[]
  relationship_types: string[]
  interaction_modes: string[]
}

export const emptyProfile: Profile = {
  display_name: '',
  description: '',
  interests: [],
  preferences: '',
}

export const emptyRelationship: Relationship = {
  relationship_type: 'girlfriend',
  traits: [],
  dynamics: [],
  communication_preferences: '',
  custom_description: '',
  custom_instructions: '',
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
  })

  const data = await res.json().catch(() => ({}))
  if (res.status === 401) {
    throw new Error('Your session expired. Please sign in again.')
  }
  if (!res.ok) {
    throw new Error(data?.error ?? `Request failed (${res.status})`)
  }
  return data as T
}

export async function fetchProfile(): Promise<Profile> {
  const data = await request<{ profile: Profile }>('/api/v1/profile')
  return { ...emptyProfile, ...data.profile }
}

export async function saveProfile(profile: Profile): Promise<Profile> {
  const data = await request<{ profile: Profile }>('/api/v1/profile', {
    method: 'PUT',
    body: JSON.stringify(profile),
  })
  return { ...emptyProfile, ...data.profile }
}

export async function fetchRelationship(): Promise<Relationship> {
  const data = await request<{ relationship: Relationship }>('/api/v1/relationship')
  return { ...emptyRelationship, ...data.relationship }
}

export async function saveRelationship(relationship: Relationship): Promise<Relationship> {
  const data = await request<{ relationship: Relationship }>('/api/v1/relationship', {
    method: 'PUT',
    body: JSON.stringify(relationship),
  })
  return { ...emptyRelationship, ...data.relationship }
}

export function fetchCatalog(): Promise<Catalog> {
  return request<Catalog>('/api/v1/catalog')
}
