import { api, jsonBody } from './client'
import type { Branch } from './types'

export const branchesApi = {
  list: async () => (await api<{ branches: Branch[] }>('/api/branches')).branches ?? [],
  create: (name: string, isPublic: boolean) => api<Branch>('/api/branches', { method: 'POST', ...jsonBody({ name, public: isPublic }) }),
  setPublic: (name: string, isPublic: boolean) => api<Branch>(`/api/branches/${encodeURIComponent(name)}`, { 
    method: 'PATCH', 
     ...jsonBody({ public: isPublic }) 
  }),
  remove: (name: string) => api<void>(`/api/branches/${encodeURIComponent(name)}`, { method: 'DELETE' }),
}
