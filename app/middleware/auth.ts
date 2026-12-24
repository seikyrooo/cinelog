import { useAuthStore } from '~/stores/auth'

// Pages that only make sense signed in send a guest to sign in first, and the
// sign-in page brings them back here afterwards.
export default defineNuxtRouteMiddleware((to) => {
  if (!useAuthStore().isAuth) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
})
