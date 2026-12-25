// Shared by the sign-in and sign-up pages: a trending backdrop as the page's
// ambient light, where to go once signed in, and what a failed attempt says.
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

  // The API's own message for a refused attempt; a request that never got an
  // answer, or a server fault, is not the visitor's mistake and says so.
  const failure = (err: any, refused: string) => {
    const status = err?.status ?? err?.statusCode ?? err?.response?.status
    if (!status) return 'Could not reach Cinelog. Check your connection and try again.'
    if (status >= 500) return 'Something went wrong on our side. Try again in a moment.'
    return err?.data?.error || refused
  }

  return { goOn, carry, failure }
}
