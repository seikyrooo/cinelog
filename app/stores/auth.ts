import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { ApiUser } from '~/composables/useApi'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(null)
  const userId = ref<number | null>(null)
  const user = ref<ApiUser | null>(null)

  const isAuth = computed(() => !!token.value)

  async function loadUser() {
    try {
      const res: any = await $fetch(useApiUrl('/api/me'), {
        headers: { Authorization: `Bearer ${token.value}` }
      })
      if (res?.data) {
        setUser(res.data)
      }
    } catch (e: any) {
      // An expired token, or one ended by a password change, would keep the UI
      // signed in while every protected request fails.
      const status = e?.status ?? e?.statusCode ?? e?.response?.status
      if (status === 401) {
        logout()
        return
      }
      console.error('Failed to sync auth user profile:', e)
    }
  }

  // Callers that ask while a fetch is under way share it.
  let userRequest: Promise<void> | null = null

  function fetchUser(): Promise<void> {
    if (!token.value || !import.meta.client) return Promise.resolve()
    userRequest ??= loadUser().finally(() => {
      userRequest = null
    })
    return userRequest
  }

  // Tokens last 72 hours. One that is more than half a day old is swapped for a
  // fresh one, so an account in use never reaches the expiry.
  const REFRESH_AFTER_MS = 12 * 60 * 60 * 1000
  const TOKEN_TTL_MS = 72 * 60 * 60 * 1000

  function tokenExpiry(t: string): number | null {
    try {
      const payload = JSON.parse(atob(t.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')))
      return typeof payload.exp === 'number' ? payload.exp * 1000 : null
    } catch {
      return null
    }
  }

  async function refreshIfOld() {
    if (!token.value || !import.meta.client) return
    const exp = tokenExpiry(token.value)
    if (exp === null || exp - Date.now() > TOKEN_TTL_MS - REFRESH_AFTER_MS) return
    try {
      const res: any = await $fetch(useApiUrl('/api/auth/refresh'), {
        method: 'POST',
        headers: { Authorization: `Bearer ${token.value}` }
      })
      if (res?.token) setToken(res.token)
    } catch (e: any) {
      const status = e?.status ?? e?.statusCode ?? e?.response?.status
      if (status === 401) logout()
    }
  }

  function setToken(newToken: string) {
    token.value = newToken
    if (import.meta.client) localStorage.setItem('cinelog_token', newToken)
  }

  let initialized = false

  function initAuth() {
    if (import.meta.client && !initialized) {
      initialized = true
      token.value = localStorage.getItem('cinelog_token')
      const storedId = localStorage.getItem('cinelog_user_id')
      if (storedId) userId.value = Number(storedId)
      const storedUser = localStorage.getItem('cinelog_user')
      if (storedUser) {
        try {
          user.value = JSON.parse(storedUser)
        } catch {}
      }
      if (token.value) {
        fetchUser()
        refreshIfOld()
      }
      setInterval(refreshIfOld, 60 * 60 * 1000)
    }
  }

  function setAuth(newToken: string, id: number, profile?: ApiUser) {
    token.value = newToken
    userId.value = id
    if (profile) user.value = profile
    if (import.meta.client) {
      localStorage.setItem('cinelog_token', newToken)
      localStorage.setItem('cinelog_user_id', String(id))
      if (profile) localStorage.setItem('cinelog_user', JSON.stringify(profile))
    }
    if (newToken) {
      fetchUser()
    }
  }

  function setUser(profile: ApiUser) {
    user.value = profile
    userId.value = profile.id
    if (import.meta.client) {
      localStorage.setItem('cinelog_user', JSON.stringify(profile))
      localStorage.setItem('cinelog_user_id', String(profile.id))
    }
  }

  function logout() {
    token.value = null
    userId.value = null
    user.value = null
    if (import.meta.client) {
      localStorage.removeItem('cinelog_token')
      localStorage.removeItem('cinelog_user_id')
      localStorage.removeItem('cinelog_user')
    }
  }

  return {
    token,
    userId,
    user,
    isAuth,
    initAuth,
    fetchUser,
    setAuth,
    setUser,
    setToken,
    logout
  }
})
