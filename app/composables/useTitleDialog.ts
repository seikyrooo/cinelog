// The title open in the detail dialog is kept in the address as
// ?title=tv-95396. Back closes the dialog, a copied link opens it, and Back
// from a page reached inside the dialog (a cast member, say) comes back to it.
//
// Read and set the returned ref like a plain one: a title opens it, another
// title moves to it, null closes it.
export function useTitleDialog() {
  const route = useRoute()
  const router = useRouter()
  const shown = ref<any>(null)

  const keyOf = (item: any) => `${item.media_type || 'movie'}-${item.id || item.tmdb_id}`

  watch(() => route.query.title, (key) => {
    if (typeof key !== 'string') {
      shown.value = null
      return
    }
    if (shown.value && keyOf(shown.value) === key) return
    // Opened from the address alone: the dialog loads the rest itself.
    const m = /^(movie|tv)-(\d+)$/.exec(key)
    shown.value = m ? { media_type: m[1], id: Number(m[2]) } : null
  }, { immediate: true })

  return computed<any>({
    get: () => shown.value,
    set: (item) => {
      const { title, ...under } = route.query
      shown.value = item ? { ...item } : null
      if (item) {
        // Opening adds the history entry Back steps off; moving to another
        // title inside the dialog takes that entry over.
        if (title) router.replace({ query: { ...under, title: keyOf(item) } })
        else router.push({ query: { ...under, title: keyOf(item) }, state: { titleDialog: true } })
      } else if (title) {
        // Step back to the page under the dialog. An address that arrived
        // with the dialog already open has no such entry behind it.
        if (window.history.state?.titleDialog) router.back()
        else router.replace({ query: under })
      }
    }
  })
}
