import { computed, reactive } from 'vue'
import { authApi } from '@/api/auth'
import { clearCSRFToken } from '@/api/client'
import type { User } from '@/api/types'

const state = reactive<{
  user: User | null
  ready: boolean
}>({
  user: null,
  ready: false,
})

export function useAuth() {
  const user = computed(() => state.user)
  const isAuthenticated = computed(() => !!state.user)
  const isAdmin = computed(() => !!state.user?.admin)
  const ready = computed(() => state.ready)

  async function fetchMe() {
    try {
      const user = await authApi.me()
      state.user = user?.email ? user : null
    } catch {
      state.user = null
    } finally {
      state.ready = true
    }
  }

  async function login(email: string, password: string) {
    state.user = await authApi.login(email, password)
    state.ready = true
  }

  async function logout() {
    try {
      await authApi.logout()
    } finally {
      clearCSRFToken()
      state.user = null
    }
  }

  function setUser(next: User | null) {
    state.user = next
    if (!next) {
      clearCSRFToken()
    }
  }

  return { user, isAuthenticated, isAdmin, ready, fetchMe, login, logout, setUser }
}
