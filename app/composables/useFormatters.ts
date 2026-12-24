export const useFormatters = () => {
  const FALLBACK_POSTER = '/poster-placeholder.svg'
  const FALLBACK_BACKDROP = '/backdrop-placeholder.svg'

  const getPosterUrl = (movieOrItem: any): string => {
    if (!movieOrItem) return FALLBACK_POSTER

    let path = ''
    if (typeof movieOrItem === 'object') {
      const m = movieOrItem.movie || movieOrItem
      path = m.local_poster_path || m.poster_path || m.local_backdrop_path || m.backdrop_path || ''
    } else if (typeof movieOrItem === 'string') {
      path = movieOrItem
    }

    if (!path || path === 'null' || path === 'undefined') {
      return FALLBACK_POSTER
    }
    if (path.startsWith('http://') || path.startsWith('https://')) {
      return path
    }
    if (path.startsWith('/api/uploads/')) {
      return useApiUrl(path)
    }
    if (path.startsWith('/uploads/')) {
      return useApiUrl('/api' + path)
    }
    if (path.startsWith('uploads/')) {
      return useApiUrl('/api/' + path)
    }
    return `https://image.tmdb.org/t/p/w500${path.startsWith('/') ? path : '/' + path}`
  }

  const getBackdropUrl = (movieOrItem: any): string => {
    if (!movieOrItem) return FALLBACK_BACKDROP

    let path = ''
    if (typeof movieOrItem === 'object') {
      const m = movieOrItem.movie || movieOrItem
      path = m.local_backdrop_path || m.backdrop_path || m.local_poster_path || m.poster_path || ''
    } else if (typeof movieOrItem === 'string') {
      path = movieOrItem
    }

    if (!path || path === 'null' || path === 'undefined') {
      return FALLBACK_BACKDROP
    }
    if (path.startsWith('http://') || path.startsWith('https://')) {
      return path
    }
    if (path.startsWith('/api/uploads/')) {
      return useApiUrl(path)
    }
    if (path.startsWith('/uploads/')) {
      return useApiUrl('/api' + path)
    }
    if (path.startsWith('uploads/')) {
      return useApiUrl('/api/' + path)
    }
    // w1280 covers a full-width hero on a 2x phone or a desktop; original files run to several MB.
    return `https://image.tmdb.org/t/p/w1280${path.startsWith('/') ? path : '/' + path}`
  }

  const getAvatarUrl = (path?: string): string => {
    if (!path || path === 'null' || path === 'undefined') return ''
    if (path.startsWith('blob:') || path.startsWith('http://') || path.startsWith('https://')) return path
    if (path.startsWith('/api/uploads/')) return useApiUrl(path)
    if (path.startsWith('api/uploads/')) return useApiUrl('/' + path)
    if (path.startsWith('/uploads/')) return useApiUrl('/api' + path)
    if (path.startsWith('uploads/')) return useApiUrl('/api/' + path)
    if (path.startsWith('/')) return useApiUrl('/api/uploads/avatars' + path)
    return useApiUrl('/api/uploads/avatars/' + path)
  }

  const onAvatarError = (e: Event) => {
    const target = e.target as HTMLImageElement
    if (target) {
      target.style.display = 'none'
    }
  }

  const onImageError = (e: Event) => {
    const target = e.target as HTMLImageElement
    if (target && !target.src.includes('-placeholder.svg')) {
      target.src = FALLBACK_POSTER
    }
  }

  const formatYear = (dateStr?: string): string => {
    if (!dateStr) return '—'
    return dateStr.substring(0, 4)
  }

  const getStatusLabel = (status: string): string => {
    switch (status) {
      case 'watching': return 'Watching'
      case 'completed': return 'Watched'
      case 'on_hold': return 'On hold'
      case 'dropped': return 'Dropped'
      default: return 'Want to watch'
    }
  }

  // Status of a library entry as shown on a poster; series being watched add the episode count.
  const entryLabel = (entry: any): string => {
    if (!entry) return ''
    const isTv = entry.media_type === 'tv' || entry.movie?.media_type === 'tv'
    if (entry.status === 'watching' && isTv && entry.episodes_watched > 0) return `Watching · E${entry.episodes_watched}`
    return getStatusLabel(entry.status || 'watching')
  }

  const padZero = (n: number | string): string => {
    const num = Number(n) || 0
    return num < 10 ? `0${num}` : `${num}`
  }

  const formatRelativeTime = (dateStr?: string): string => {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    const now = new Date()
    const diffSec = Math.floor((now.getTime() - date.getTime()) / 1000)
    if (diffSec < 60) return 'Just now'
    const diffMin = Math.floor(diffSec / 60)
    if (diffMin < 60) return `${diffMin}m ago`
    const diffHours = Math.floor(diffMin / 60)
    if (diffHours < 24) return `${diffHours}h ago`
    const diffDays = Math.floor(diffHours / 24)
    if (diffDays < 30) return `${diffDays}d ago`
    return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
  }

  return {
    FALLBACK_POSTER,
    FALLBACK_BACKDROP,
    getPosterUrl,
    getBackdropUrl,
    getAvatarUrl,
    getImageUrl: getPosterUrl,
    onAvatarError,
    onImageError,
    formatYear,
    formatRelativeTime,
    getStatusLabel,
    entryLabel,
    padZero
  }
}
