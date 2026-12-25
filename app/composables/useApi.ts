export const useApiUrl = (path: string = '') => {
  const config = useRuntimeConfig()
  const base = (config.public.apiBase || 'http://localhost:3000').replace(/\/+$/, '')
  const cleanPath = path.replace(/^\/+/, '')
  return cleanPath ? `${base}/${cleanPath}` : base
}

export type ApiUser = {
  id: number
  username: string
  email: string
  bio?: string
  avatar_url?: string
  is_public: boolean
}

export type ProfilePayload = {
  bio: string
  avatar_url: string
  is_public?: boolean
}

export type LibraryPayload = Record<string, unknown>

export type PublicProfile = {
  user: ApiUser & { created_at?: string }
  favorite_count: number
  rating_count: number
  followers_count?: number
  following_count?: number
  is_following?: boolean
  is_self?: boolean
}

export type CommunityUser = {
  id: number
  username: string
  bio?: string
  avatar_url?: string
  followers_count: number
  following_count: number
  watched_count: number
  is_following: boolean
  is_self: boolean
  created_at: string
}

export type UserStats = {
  total_entries: number
  by_status: Record<string, number>
  movies_completed: number
  series_completed: number
  episodes_watched: number
  watch_minutes: number
  watch_hours: number
  rated_count: number
  average_rating: number
  top_genres: { name: string; count: number }[]
  rating_distribution: number[]
  completed_by_month: { month: string; count: number }[]
  movies_missing_runtime: number
  year?: number
  available_years: number[]
  rewatches: number
  current_streak: number
  longest_streak: number
  highlights?: YearHighlights
}

export type HighlightTitle = {
  tmdb_id: number
  media_type: 'movie' | 'tv'
  title: string
  poster_path: string
  rating: number
  finished_at: string
}

export type YearHighlights = {
  active_days: number
  longest_streak: number
  top_rated: HighlightTitle[]
  first: HighlightTitle | null
  last: HighlightTitle | null
}

export type CollectionSummary = {
  id: number
  name: string
  description: string
  is_public: boolean
  count: number
  posters: string[]
  updated_at: string
  has_title?: boolean
}

export type DiaryItem = {
  kind: 'episodes' | 'finished' | 'rewatch'
  entry_id: number
  tmdb_id: number
  media_type: 'movie' | 'tv'
  title: string
  poster_path: string
  rating: number
  episodes?: number
}

export type DiaryDay = {
  date: string
  items: DiaryItem[]
}

export type CollectionDetail = {
  id: number
  name: string
  description: string
  is_public: boolean
  is_owner: boolean
  owner: { id: number; username: string; name: string; avatar?: string }
  items: any[]
}

export interface PersonCredit {
  id: number
  media_type: 'movie' | 'tv'
  title: string
  poster_path: string
  backdrop_path: string
  release_date: string
  vote_average: number
  vote_count?: number
  character?: string
  jobs: string[]
  departments: string[]
  episodes?: number
}

export interface Person {
  id: number
  name: string
  biography: string
  birthday: string
  deathday: string
  place_of_birth: string
  profile_path: string
  known_for_department: string
  credits: PersonCredit[]
}

export const useApi = () => {
  const auth = useAuthStore()

  const authHeaders = () => auth.token
    ? { Authorization: `Bearer ${auth.token}` }
    : undefined

  const updateMe = (payload: ProfilePayload) => $fetch<{ message: string; data: ApiUser }>(useApiUrl('/api/me'), {
    method: 'PATCH',
    headers: authHeaders(),
    body: payload
  })

  const getLibrary = (params?: Record<string, string>) => $fetch<{ success: boolean; data: any[] }>(useApiUrl('/api/me/library'), {
    headers: authHeaders(),
    params
  })

  const getLibraryItem = (id: number | string) => $fetch<{ success: boolean; data: any }>(useApiUrl(`/api/me/library/${id}`), {
    headers: authHeaders()
  })

  const addLibraryItem = (payload: LibraryPayload) => $fetch<{ message: string; data: any }>(useApiUrl('/api/me/library'), {
    method: 'POST',
    headers: authHeaders(),
    body: payload
  })

  const updateLibraryItem = (id: number | string, payload: LibraryPayload) => $fetch<{ message: string; data: any }>(useApiUrl(`/api/me/library/${id}`), {
    method: 'PATCH',
    headers: authHeaders(),
    body: payload
  })

  const deleteLibraryItem = (id: number | string) => $fetch<{ message: string }>(useApiUrl(`/api/me/library/${id}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const incrementLibraryProgress = (id: number | string) => $fetch<{ message: string; data: any }>(useApiUrl(`/api/me/library/${id}/progress`), {
    method: 'PUT',
    headers: authHeaders()
  })

  const setLibraryProgress = (id: number | string, payload: { season_watched: number; episodes_watched: number }) => $fetch<{ message: string; data: any }>(useApiUrl(`/api/me/library/${id}/set-progress`), {
    method: 'PUT',
    headers: authHeaders(),
    body: payload
  })

  const getPublicProfile = (username: string) => $fetch<{ success: boolean; data: PublicProfile }>(useApiUrl(`/api/users/${encodeURIComponent(username)}`), {
    headers: authHeaders()
  })

  const getPublicFavorites = (username: string) => $fetch<{ success: boolean; data: any[] }>(useApiUrl(`/api/users/${encodeURIComponent(username)}/favorites`))

  const getPublicRatings = (username: string) => $fetch<{ success: boolean; data: any[] }>(useApiUrl(`/api/users/${encodeURIComponent(username)}/ratings`))

  const searchUsers = (query?: string) => $fetch<{ success: boolean; data: CommunityUser[] }>(useApiUrl('/api/users/search'), {
    headers: authHeaders(),
    params: query ? { q: query } : undefined
  })

  const getDiscoverUsers = () => $fetch<{ success: boolean; data: CommunityUser[] }>(useApiUrl('/api/users/discover'), {
    headers: authHeaders()
  })

  const getUserFollowers = (username: string) => $fetch<{ success: boolean; data: CommunityUser[] }>(useApiUrl(`/api/users/${encodeURIComponent(username)}/followers`), {
    headers: authHeaders()
  })

  const getUserFollowing = (username: string) => $fetch<{ success: boolean; data: CommunityUser[] }>(useApiUrl(`/api/users/${encodeURIComponent(username)}/following`), {
    headers: authHeaders()
  })

  const getSocialFeed = (params?: { page?: number; limit?: number; type?: 'following' | 'community' }) => $fetch<{
    success: boolean
    data: any[]
    page: number
    limit: number
    is_following_feed?: boolean
    following_count?: number
  }>(useApiUrl('/api/community/activity'), {
    headers: authHeaders(),
    params
  })

  const followUser = (idOrUsername: number | string) => $fetch<{ success?: boolean; message: string; data?: any }>(useApiUrl(`/api/me/follow/${idOrUsername}`), {
    method: 'POST',
    headers: authHeaders()
  })

  const unfollowUser = (idOrUsername: number | string) => $fetch<{ success?: boolean; message: string }>(useApiUrl(`/api/me/follow/${idOrUsername}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const uploadAvatar = async (formData: FormData) => {
    const token = auth.token
    const headers: Record<string, string> = {}
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }

    return $fetch<{ success: boolean; message: string; data: ApiUser }>(useApiUrl('/api/me/avatar'), {
      method: 'POST',
      headers,
      body: formData
    })
  }

  const changePassword = (currentPassword: string, newPassword: string) => $fetch<{ message: string; token: string }>(useApiUrl('/api/me/password'), {
    method: 'PUT',
    headers: authHeaders(),
    body: { current_password: currentPassword, new_password: newPassword }
  })

  const deleteAccount = (password: string) => $fetch<{ message: string }>(useApiUrl('/api/me'), {
    method: 'DELETE',
    headers: authHeaders(),
    body: { password }
  })

  const exportLibrary = (format: 'csv' | 'json') => $fetch<Blob>(useApiUrl('/api/me/export'), {
    headers: authHeaders(),
    params: { format },
    responseType: 'blob'
  })

  const importLibrary = (file: File) => {
    const body = new FormData()
    body.append('file', file)
    return $fetch<{ imported: number; skipped: number; invalid: number; unmatched?: number }>(useApiUrl('/api/me/import'), {
      method: 'POST',
      headers: authHeaders(),
      body
    })
  }

  const getPerson = (id: number | string) => $fetch<{ success: boolean; data: Person }>(useApiUrl('/api/person'), { params: { id } })

  const getRecommendations = () => $fetch<{ success: boolean; data: any[]; seeds: string[] }>(useApiUrl('/api/me/recommendations'), {
    headers: authHeaders()
  })

  const dismissRecommendation = (item: { id: number; media_type: string }) => $fetch(useApiUrl('/api/me/recommendations/dismiss'), {
    method: 'POST',
    headers: authHeaders(),
    body: { tmdb_id: item.id, media_type: item.media_type }
  })

  const undoDismissRecommendation = (item: { id: number; media_type: string }) => $fetch(useApiUrl(`/api/me/recommendations/dismiss/${item.media_type}/${item.id}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const getStats = (year?: number) => $fetch<{ success: boolean; data: UserStats }>(useApiUrl('/api/me/stats'), {
    headers: authHeaders(),
    params: year ? { year } : undefined
  })

  const getRadar = () => $fetch<{ success: boolean; data: any[] }>(useApiUrl('/api/me/radar'), {
    headers: authHeaders()
  })

  const syncRadar = () => $fetch<{ success: boolean; message: string }>(useApiUrl('/api/me/radar/sync'), {
    method: 'POST',
    headers: authHeaders()
  })

  const toggleActivityLike = (activityId: number) => $fetch<{ success: boolean; liked: boolean; likes_count: number }>(useApiUrl(`/api/me/activity/${activityId}/like`), {
    method: 'POST',
    headers: authHeaders()
  })

  const getActivity = (activityId: number) => $fetch<{ success: boolean; data: any }>(useApiUrl(`/api/activity/${activityId}`), {
    headers: authHeaders()
  })

  const getActivityComments = (activityId: number) => $fetch<{ success: boolean; data: any[]; count: number }>(useApiUrl(`/api/activity/${activityId}/comments`), {
    headers: authHeaders()
  })

  const postActivityComment = (activityId: number, content: string) => $fetch<{ success: boolean; data: any; comments_count: number }>(useApiUrl(`/api/me/activity/${activityId}/comments`), {
    method: 'POST',
    headers: authHeaders(),
    body: { content }
  })

  const deleteActivityComment = (commentId: number) => $fetch<{ success: boolean; message: string }>(useApiUrl(`/api/me/activity/comments/${commentId}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const getNotifications = () => $fetch<{ success: boolean; data: any[]; unread_count: number }>(useApiUrl('/api/me/notifications'), {
    headers: authHeaders()
  })

  const getUnreadNotificationCount = () => $fetch<{ success: boolean; unread_count: number }>(useApiUrl('/api/me/notifications/unread-count'), {
    headers: authHeaders()
  })

  const markNotificationAsRead = (id: number) => $fetch<{ success: boolean }>(useApiUrl(`/api/me/notifications/${id}/read`), {
    method: 'PUT',
    headers: authHeaders()
  })

  const markAllNotificationsAsRead = () => $fetch<{ success: boolean; message: string }>(useApiUrl('/api/me/notifications/read-all'), {
    method: 'PUT',
    headers: authHeaders()
  })

  // Fields of a TMDB title a collection needs to show it before the server fills in the rest.
  const collectionTitle = (item: any) => ({
    tmdb_id: item.id || item.tmdb_id,
    media_type: item.media_type || 'movie',
    title: item.title || item.name || '',
    overview: item.overview || '',
    poster_path: item.poster_path || '',
    backdrop_path: item.backdrop_path || '',
    release_date: item.release_date || item.first_air_date || '',
    vote_average: item.vote_average || 0
  })

  const getMyCollections = (title?: { id: number; media_type: string }) => $fetch<{ success: boolean; data: CollectionSummary[] }>(useApiUrl('/api/me/collections'), {
    headers: authHeaders(),
    params: title ? { tmdb_id: title.id, type: title.media_type || 'movie' } : undefined
  })

  const createCollection = (payload: { name: string; description?: string; is_public?: boolean; items?: any[] }) => $fetch<{ success: boolean; data: CollectionSummary }>(useApiUrl('/api/me/collections'), {
    method: 'POST',
    headers: authHeaders(),
    body: { ...payload, items: payload.items?.map(collectionTitle) }
  })

  const updateCollection = (id: number, payload: { name?: string; description?: string; is_public?: boolean }) => $fetch<{ success: boolean; data: CollectionSummary }>(useApiUrl(`/api/me/collections/${id}`), {
    method: 'PATCH',
    headers: authHeaders(),
    body: payload
  })

  const deleteCollection = (id: number) => $fetch(useApiUrl(`/api/me/collections/${id}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const addToCollection = (id: number, item: any) => $fetch(useApiUrl(`/api/me/collections/${id}/items`), {
    method: 'POST',
    headers: authHeaders(),
    body: collectionTitle(item)
  })

  const removeFromCollection = (id: number, item: { id: number; media_type: string }) => $fetch(useApiUrl(`/api/me/collections/${id}/items/${item.media_type || 'movie'}/${item.id}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const reorderCollection = (id: number, items: { id: number; media_type: string }[]) => $fetch(useApiUrl(`/api/me/collections/${id}/order`), {
    method: 'PUT',
    headers: authHeaders(),
    body: { order: items.map((i) => ({ media_type: i.media_type, tmdb_id: i.id })) }
  })

  const getRewatches = (entryId: number) => $fetch<{ success: boolean; data: { id: number; watched_at: string }[] }>(useApiUrl(`/api/me/library/${entryId}/rewatches`), {
    headers: authHeaders()
  })

  const addRewatch = (entryId: number, date?: string) => $fetch<{ success: boolean; data: { id: number; watched_at: string } }>(useApiUrl(`/api/me/library/${entryId}/rewatches`), {
    method: 'POST',
    headers: authHeaders(),
    body: date ? { date } : {}
  })

  const deleteRewatch = (entryId: number, rewatchId: number) => $fetch(useApiUrl(`/api/me/library/${entryId}/rewatches/${rewatchId}`), {
    method: 'DELETE',
    headers: authHeaders()
  })

  const getDiary = (month: string) => $fetch<{ success: boolean; month: string; days: DiaryDay[] }>(useApiUrl('/api/me/diary'), {
    headers: authHeaders(),
    params: { month, tz: Intl.DateTimeFormat().resolvedOptions().timeZone }
  })

  const getCollection = (id: number | string) => $fetch<{ success: boolean; data: CollectionDetail }>(useApiUrl(`/api/collections/${id}`), {
    headers: authHeaders()
  })

  const getUserCollections = (username: string) => $fetch<{ success: boolean; data: CollectionSummary[] }>(useApiUrl(`/api/users/${encodeURIComponent(username)}/collections`), {
    headers: authHeaders()
  })

  return {
    getPerson,
    getRecommendations,
    dismissRecommendation,
    undoDismissRecommendation,
    getMyCollections,
    createCollection,
    updateCollection,
    deleteCollection,
    addToCollection,
    removeFromCollection,
    reorderCollection,
    getRewatches,
    addRewatch,
    deleteRewatch,
    getDiary,
    getCollection,
    getUserCollections,
    exportLibrary,
    importLibrary,
    changePassword,
    deleteAccount,
    authHeaders,
    updateMe,
    uploadAvatar,
    getStats,
    getRadar,
    syncRadar,
    getLibrary,
    getLibraryItem,
    addLibraryItem,
    updateLibraryItem,
    deleteLibraryItem,
    incrementLibraryProgress,
    setLibraryProgress,
    getPublicProfile,
    getPublicFavorites,
    getPublicRatings,
    searchUsers,
    getDiscoverUsers,
    getSocialFeed,
    getUserFollowers,
    getUserFollowing,
    followUser,
    unfollowUser,
    toggleActivityLike,
    getActivity,
    getActivityComments,
    postActivityComment,
    deleteActivityComment,
    getNotifications,
    getUnreadNotificationCount,
    markNotificationAsRead,
    markAllNotificationsAsRead
  }
}

