// Pages check the session in their own onMounted, which runs before app.vue's,
// so the saved token has to be loaded before anything mounts.
export default defineNuxtPlugin(() => {
  useAuthStore().initAuth()
})
