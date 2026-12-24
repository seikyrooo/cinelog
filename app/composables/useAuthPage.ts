// Shared by the sign-in and sign-up pages: a trending backdrop as the page's
// ambient light, and where to go once signed in.
export const useAuthPage = () => {
  const route = useRoute()
  const router = useRouter()
  const setAmbient = useAmbient()

  onMounted(async () => {
    const res: any = await $fetch(useApiUrl('/api/trending'), { params: { type: 'all', time: 'week' } }).catch(() => null)
    const withArt = (res?.data || []).filter((m: any) => m.backdrop_path).slice(0, 8)
    const pick = withArt[Math.floor(Math.random() * withArt.length)]
    if (pick) setAmbient(`https://image.tmdb.org/t/p/w300${pick.backdrop_path}`)
  })

  // Back to the page that sent the visitor here, when it is one of ours.
  const goOn = () => {
    const wanted = String(route.query.redirect || window.history.state?.back || '')
    const safe = wanted.startsWith('/') && !wanted.startsWith('//') && !/^\/(login|register)\b/.test(wanted)
    return router.push(safe ? wanted : '/')
  }

  // Switching between sign-in and sign-up keeps the page to return to.
  const carry = computed(() => (route.query.redirect ? { redirect: route.query.redirect } : {}))

  return { goOn, carry }
}
