import { api, jsonBody } from './client'
import type { ManagedUser } from './types'

export type UserInput = {
  first_name?: string
  last_name?: string
  email?: string
  password?: string
  admin?: boolean
  blocked?: boolean
}

export const usersApi = {
  list: async () => (await api<{ users: ManagedUser[] }>('/api/users')).users ?? [],
  create: (input: UserInput) => api<{ email: string }>('/api/users', { method: 'POST', ...jsonBody(input) }),
  update: (email: string, input: UserInput) => api<void>(`/api/users/${encodeURIComponent(email)}`, { 
    method: 'PATCH', 
    ...jsonBody(input) 
  }),
  remove: (email: string) => api<void>(`/api/users/${encodeURIComponent(email)}`, { method: 'DELETE' }),
}
