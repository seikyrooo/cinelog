// The next episode of each show in the library: its season and number, and its
// name, overview and still from TMDB once the season has been fetched.
export const useNextEpisode = () => {
  const { padZero } = useFormatters()
  // Kept for the session, so coming back to the Library asks TMDB for nothing new.
  const details = useState<Record<string, { name: string; overview: string; still_path: string }>>('next-episode-details', () => ({}))
  const requested = useState<Record<string, boolean>>('next-episode-seasons', () => ({}))

  const tmdbIdOf = (entry: any) => entry.movie?.tmdb_id || entry.tmdb_id
  const totalOf = (entry: any) => entry.movie?.total_episodes || entry.total_episodes || 0
  const remaining = (entry: any) => {
    const total = totalOf(entry)
    return total > 0 ? Math.max(0, total - (entry.episodes_watched || 0)) : 0
  }
  const isFinished = (entry: any) => totalOf(entry) > 0 && (entry.episodes_watched || 0) >= totalOf(entry)

  // Episodes are counted across seasons in the library; this turns the next one
  // back into a season and an episode number.
  const position = (entry: any) => {
    const finished = isFinished(entry)
    const next = finished ? entry.episodes_watched || 1 : (entry.episodes_watched || 0) + 1
    const seasons = (entry.movie?.seasons || []).filter((s: any) => s.season_number > 0)
    let before = 0
    for (const s of seasons) {
      if (next <= before + (s.episode_count || 0)) return { season: s.season_number, episode: next - before, finished }
      before += s.episode_count || 0
    }
    const totalSeasons = entry.movie?.total_seasons || 1
    const total = totalOf(entry)
    if (totalSeasons > 1 && total > 0) {
      const perSeason = Math.ceil(total / totalSeasons)
      return { season: Math.min(totalSeasons, Math.floor((next - 1) / perSeason) + 1), episode: ((next - 1) % perSeason) + 1, finished }
    }
    return { season: entry.season_watched || 1, episode: next, finished }
  }

  const key = (entry: any) => {
    const { season, episode } = position(entry)
    return `${tmdbIdOf(entry)}_S${season}_E${episode}`
  }

  // Fetches each needed season once; a season that failed is asked for again next time.
  const load = async (entries: any[]) => {
    const seasons = new Map<string, { id: number; season: number }>()
    for (const entry of entries) {
      const id = tmdbIdOf(entry)
      if (!id || entry.movie?.media_type !== 'tv') continue
      const { season } = position(entry)
      const seasonKey = `${id}_S${season}`
      if (!requested.value[seasonKey]) seasons.set(seasonKey, { id, season })
    }
    await Promise.allSettled([...seasons.entries()].map(async ([seasonKey, { id, season }]) => {
      requested.value[seasonKey] = true
      const res: any = await $fetch(useApiUrl('/api/tv/season'), { params: { id, season } }).catch(() => {
        delete requested.value[seasonKey]
      })
      for (const ep of res?.data || []) {
        details.value[`${id}_S${season}_E${ep.episode_number}`] = {
          name: ep.name || '',
          overview: ep.overview || '',
          still_path: ep.still_path || ''
        }
      }
    }))
  }

  const stillUrl = (path: string) => `https://image.tmdb.org/t/p/w500${path.startsWith('/') ? path : '/' + path}`

  // What a card shows about the next episode.
  const next = (entry: any) => {
    const { season, episode, finished } = position(entry)
    const ep = details.value[key(entry)]
    const image = ep?.still_path || entry.movie?.backdrop_path
    return {
      code: finished ? 'All caught up' : `S${padZero(season)} E${padZero(episode)}`,
      title: finished ? 'Every episode watched' : (ep?.name || entry.movie?.next_episode_name || `Episode ${episode}`),
      overview: finished ? '' : (ep?.overview || ''),
      image: image ? stillUrl(image) : '',
      remaining: remaining(entry),
      premiere: !finished && (entry.episodes_watched || 0) === 0
    }
  }

  return { load, next, remaining, isFinished, position }
}
