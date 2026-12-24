// The signed-in user's library, keyed by TMDB id and type, so posters can show
// whether a title is already saved.
export const useLibraryStatus = () => {
  const auth = useAuthStore()
  const entries = ref<Record<string, any>>({})

  const key = (id: number | string, type?: string) => `${type || 'movie'}:${id}`

  const load = async () => {
    entries.value = {}
    if (!auth.token) return
    const res: any = await $fetch(useApiUrl('/api/me/library'), {
      headers: { Authorization: `Bearer ${auth.token}` }
    }).catch(() => null)
    for (const entry of res?.data || []) {
      entries.value[key(entry.movie?.tmdb_id, entry.movie?.media_type)] = entry
    }
  }

  const statusOf = (item: any) => entries.value[key(item.id || item.tmdb_id, item.media_type)] || null

  const remember = (entry: any) => {
    if (entry?.movie) entries.value[key(entry.movie.tmdb_id, entry.movie.media_type)] = entry
  }

  const forget = (title: { id: number; media_type: string }) => {
    delete entries.value[key(title.id, title.media_type)]
  }

  // Saves a TMDB title, as Want to watch unless `extra` says otherwise, and
  // returns the new entry.
  const quickSave = async (item: any, extra: Record<string, unknown> = {}) => {
    const res: any = await $fetch(useApiUrl('/api/me/library'), {
      method: 'POST',
      headers: { Authorization: `Bearer ${auth.token}` },
      body: {
        tmdb_id: Number(item.id || item.tmdb_id),
        media_type: item.media_type || 'movie',
        title: item.title || item.name || '',
        overview: item.overview || '',
        poster_path: item.poster_path || '',
        backdrop_path: item.backdrop_path || '',
        release_date: item.release_date || item.first_air_date || '',
        vote_average: item.vote_average || 0,
        status: 'plan_to_watch',
        ...extra
      }
    })
    remember(res.data)
    return res.data
  }

  return { entries, load, statusOf, remember, forget, quickSave }
}
