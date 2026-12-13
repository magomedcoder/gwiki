import { api, jsonBody, setCSRFToken } from './client'
import type { User } from './types'

export const authApi = {
  me: () => api<User>('/api/auth/me'),

  async login(email: string, password: string): Promise<User> {
    const res = await api<{ user: User; csrf_token?: string }>('/api/auth/login', {
      method: 'POST',
      ...jsonBody({ email, password }),
    })
    
    if (res.csrf_token) {
      setCSRFToken(res.csrf_token)
    }

    return res.user
  },

  logout: () => api<void>('/api/auth/logout', { method: 'POST' }),

  changePassword: (current: string, password: string, confirm: string) => api<void>('/api/account/password', {
    method: 'POST',
    ...jsonBody({ 
      current_password: current,
      password,
      password_confirm: confirm
    }),
  }),
}
