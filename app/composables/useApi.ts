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
}

export const useApi = () => {
  const auth = useAuthStore()

  const authHeaders = () => auth.token
    ? { Authorization: `Bearer ${auth.token}` }
    : undefined

  const getMe = () => $fetch<{ success: boolean; data: ApiUser }>(useApiUrl('/api/me'), {
    headers: authHeaders()
  })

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

  return {
    exportLibrary,
    importLibrary,
    changePassword,
    deleteAccount,
    authHeaders,
    getMe,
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
    getActivityComments,
    postActivityComment,
    deleteActivityComment,
    getNotifications,
    getUnreadNotificationCount,
    markNotificationAsRead,
    markAllNotificationsAsRead
  }
}

