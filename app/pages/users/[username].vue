<template>
  <section class="public-profile-page">
    <div v-if="isLoading" class="profile-head" aria-busy="true">
      <div class="avatar xl sk"></div>
      <div class="head-text">
        <div class="sk sk-title"></div>
        <div class="sk sk-line"></div>
      </div>
    </div>

    <LoadFailed v-else-if="loadFailed" title="Could not load this profile" @retry="load" />

    <div v-else-if="error" class="missing" role="alert">
      <h1>Profile unavailable</h1>
      <p>{{ error }}</p>
      <NuxtLink to="/" class="btn-secondary">Back to Explore</NuxtLink>
    </div>

    <template v-else-if="profile">
      <header class="profile-head">
        <div class="avatar xl" aria-hidden="true">
          <img v-if="profile.user.avatar_url" :src="getAvatarUrl(profile.user.avatar_url)" alt="" @error="onAvatarError" />
          <span v-else>{{ initials(profile.user.username) }}</span>
        </div>

        <div class="head-text">
          <h1>@{{ profile.user.username }}</h1>
          <p class="meta">
            <span v-if="joined">Joined {{ joined }}</span>
            <button type="button" @click="activeTab = 'followers'">
              <strong>{{ followersCount }}</strong> {{ followersCount === 1 ? 'follower' : 'followers' }}
            </button>
            <button type="button" @click="activeTab = 'following'">
              <strong>{{ followingCount }}</strong> following
            </button>
          </p>
          <p v-if="profile.user.bio" class="bio">{{ profile.user.bio }}</p>
        </div>

        <div class="head-action">
          <NuxtLink v-if="isSelf" to="/profile" class="btn-secondary">Edit profile</NuxtLink>
          <button
            v-else-if="authStore.isAuth"
            :class="isFollowing ? 'btn-secondary' : 'btn-primary'"
            :disabled="followBusy"
            @click="toggleFollow"
          >
            {{ isFollowing ? 'Following' : 'Follow' }}
          </button>
          <NuxtLink v-else :to="{ path: '/login', query: { redirect: route.fullPath } }" class="btn-primary">Follow</NuxtLink>
        </div>
      </header>

      <div v-lens class="segmented glass" role="tablist" aria-label="Profile sections">
        <button
          v-for="t in tabs"
          :key="t.value"
          role="tab"
          :aria-selected="activeTab === t.value"
          :class="{ active: activeTab === t.value }"
          @click="activeTab = t.value"
        >
          {{ t.label }} <span>{{ t.count }}</span>
        </button>
      </div>

      <template v-if="activeTab === 'favorites' || activeTab === 'ratings'">
        <p v-if="!activeItems.length" class="empty">No public {{ activeTab }} yet.</p>
        <div v-else class="title-grid">
          <button v-for="item in activeItems" :key="item.id" class="title-card" @click="open(item)">
            <span class="poster">
              <img :src="getPosterUrl(item.movie)" alt="" loading="lazy" decoding="async" @error="onImageError" />
              <svg v-if="item.favorite" class="fav" viewBox="0 0 24 24" fill="currentColor" aria-label="Favorite" role="img">
                <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z" />
              </svg>
            </span>
            <strong class="title">{{ item.movie?.title || 'Untitled' }}</strong>
            <span class="line">
              <span v-if="item.rating" class="score">★ {{ item.rating }}</span>
              <span>{{ getStatusLabel(item.status) }}</span>
            </span>
            <span v-if="!isSelf && library.statusOf(titleOf(item))" class="yours">
              You: {{ entryLabel(library.statusOf(titleOf(item))) }}
            </span>
          </button>
        </div>
      </template>

      <template v-else-if="activeTab === 'collections'">
        <p v-if="!collections.length" class="empty">No public collections yet.</p>
        <div v-else class="collections-grid">
          <CollectionCard v-for="c in collections" :key="c.id" :collection="c" />
        </div>
      </template>

      <template v-else>
        <p v-if="!followUsers.length" class="empty">
          {{ activeTab === 'followers' ? 'No followers yet.' : 'Not following anyone yet.' }}
        </p>
        <ul v-else class="people-list">
          <li v-for="user in followUsers" :key="user.id" class="person">
            <NuxtLink :to="profileLink(user)" class="avatar" :aria-label="`@${user.username}`">
              <img v-if="user.avatar_url" :src="getAvatarUrl(user.avatar_url)" alt="" loading="lazy" decoding="async" @error="onAvatarError" />
              <span v-else>{{ initials(user.username) }}</span>
            </NuxtLink>
            <div class="person-text">
              <NuxtLink :to="profileLink(user)" class="person-name">@{{ user.username }}</NuxtLink>
              <p v-if="user.bio" class="person-bio">{{ user.bio }}</p>
            </div>
            <span v-if="user.is_self" class="you">You</span>
            <button
              v-else-if="authStore.isAuth"
              :class="['follow-btn', user.is_following ? 'btn-secondary' : 'btn-primary']"
              @click="toggleUserFollow(user)"
            >
              {{ user.is_following ? 'Following' : 'Follow' }}
            </button>
          </li>
        </ul>
      </template>
    </template>

    <TitleDetail
      v-if="detailItem"
      :key="`${detailItem.media_type}-${detailItem.id}`"
      :item="detailItem"
      @open="detailItem = $event"
      @close="detailItem = null"
      @saved="library.remember"
      @removed="library.forget"
      @toast="showToast"
    />
  </section>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import type { PublicProfile, CommunityUser } from '~/composables/useApi'

type Tab = 'favorites' | 'ratings' | 'collections' | 'followers' | 'following'

const route = useRoute()
const api = useApi()
const authStore = useAuthStore()
const library = useLibraryStatus()
const signIn = useSignIn()
const setAmbient = useAmbient()
const { showToast } = useToast()
const { getPosterUrl, getAvatarUrl, onAvatarError, onImageError, getStatusLabel, entryLabel } = useFormatters()

const username = computed(() => {
  const raw = String(route.params.username || '')
  try {
    return decodeURIComponent(raw)
  } catch {
    return raw
  }
})

const profile = ref<PublicProfile | null>(null)
const favorites = ref<any[]>([])
const ratings = ref<any[]>([])
const followers = ref<CommunityUser[]>([])
const following = ref<CommunityUser[]>([])
const collections = ref<any[]>([])
const activeTab = ref<Tab>('favorites')
const isLoading = ref(true)
const isFollowing = ref(false)
const followBusy = ref(false)
const error = ref('')
const detailItem = ref<any>(null)

useHead(() => ({ title: profile.value ? `@${profile.value.user.username} · Cinelog` : 'Cinelog' }))

const isSelf = computed(() => !!profile.value?.is_self || authStore.user?.username === profile.value?.user.username)
const followersCount = computed(() => profile.value?.followers_count ?? followers.value.length)
const followingCount = computed(() => profile.value?.following_count ?? following.value.length)
const joined = computed(() => {
  const at = profile.value?.user.created_at
  return at ? new Date(at).toLocaleDateString('en-GB', { month: 'long', year: 'numeric' }) : ''
})

const tabs = computed<{ value: Tab; label: string; count: number }[]>(() => [
  { value: 'favorites', label: 'Favorites', count: favorites.value.length },
  { value: 'ratings', label: 'Ratings', count: ratings.value.length },
  { value: 'collections', label: 'Collections', count: collections.value.length },
  { value: 'followers', label: 'Followers', count: followersCount.value },
  { value: 'following', label: 'Following', count: followingCount.value },
])

const activeItems = computed(() => (activeTab.value === 'favorites' ? favorites.value : ratings.value))
const followUsers = computed(() => (activeTab.value === 'followers' ? followers.value : following.value))

const initials = (name: string) => name.slice(0, 2).toUpperCase()
const profileLink = (user: CommunityUser) => `/users/${encodeURIComponent(user.username)}`

// A library entry's title in the shape TitleDetail and statusOf expect.
const titleOf = (item: any) => ({ ...item.movie, id: item.movie?.tmdb_id, name: item.movie?.title })
const open = (item: any) => {
  detailItem.value = titleOf(item)
}

const loadFailed = ref(false)
const load = async () => {
  isLoading.value = true
  loadFailed.value = false
  error.value = ''
  const [profileRes, favoritesRes, ratingsRes, followersRes, followingRes, collectionsRes] = await Promise.allSettled([
    api.getPublicProfile(username.value),
    api.getPublicFavorites(username.value),
    api.getPublicRatings(username.value),
    api.getUserFollowers(username.value),
    api.getUserFollowing(username.value),
    api.getUserCollections(username.value)
  ])

  if (profileRes.status === 'fulfilled' && profileRes.value?.data) {
    profile.value = profileRes.value.data
    isFollowing.value = !!profileRes.value.data.is_following
  } else {
    const reason: any = profileRes.status === 'rejected' ? profileRes.reason : null
    // 404 and 403 mean there is no public profile here; anything else is a
    // failed request and can be retried.
    if ([403, 404].includes(reason?.statusCode)) error.value = reason.data?.error || 'This profile does not exist or is private.'
    else loadFailed.value = true
  }
  const value = (res: PromiseSettledResult<any>) => (res.status === 'fulfilled' ? res.value?.data || [] : [])
  favorites.value = value(favoritesRes)
  ratings.value = value(ratingsRes)
  followers.value = value(followersRes)
  following.value = value(followingRes)
  collections.value = value(collectionsRes)

  // Open on the first tab that has something in it.
  if (!favorites.value.length) {
    if (ratings.value.length) activeTab.value = 'ratings'
    else if (collections.value.length) activeTab.value = 'collections'
  }

  const lit = [...favorites.value, ...ratings.value].find((i) => i.movie?.backdrop_path)
  if (lit) setAmbient(`https://image.tmdb.org/t/p/w300${lit.movie.backdrop_path}`)
  isLoading.value = false
}

onMounted(() => {
  authStore.initAuth()
  library.load()
  load()
})

const toggleFollow = async () => {
  if (!profile.value || followBusy.value) return
  const was = isFollowing.value
  const step = was ? -1 : 1
  isFollowing.value = !was
  profile.value.followers_count = Math.max(0, followersCount.value + step)
  followBusy.value = true
  try {
    await (was ? api.unfollowUser(profile.value.user.id) : api.followUser(profile.value.user.id))
  } catch (err: any) {
    isFollowing.value = was
    profile.value.followers_count = Math.max(0, followersCount.value - step)
    showToast(err?.data?.error || 'Could not update that. Try again.')
    return
  } finally {
    followBusy.value = false
  }
  // The follow is saved; a stale followers list is only cosmetic.
  const res = await api.getUserFollowers(username.value).catch(() => null)
  if (res) followers.value = res.data || []
}

const toggleUserFollow = async (user: CommunityUser) => {
  if (!authStore.isAuth) {
    signIn()
    return
  }
  const was = user.is_following
  user.is_following = !was
  try {
    await (was ? api.unfollowUser(user.id) : api.followUser(user.id))
  } catch (err: any) {
    user.is_following = was
    showToast(err?.data?.error || 'Could not update that. Try again.')
  }
}
</script>

<style scoped>
.public-profile-page {
  display: flex;
  flex-direction: column;
  gap: 28px;
  max-width: 1080px;
  width: 100%;
  margin: 0 auto;
  padding-top: 16px;
}

/* Header */
.profile-head {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 28px;
  align-items: center;
}

.avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  overflow: hidden;
  border-radius: 50%;
  background: rgba(240, 169, 59, 0.16);
  color: var(--accent);
  font-size: 0.85rem;
  font-weight: 800;
  text-decoration: none;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar.xl {
  width: 112px;
  height: 112px;
  font-family: var(--font-heading);
  font-size: 2.2rem;
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
}

.head-text h1 {
  font-size: clamp(2rem, 4.5vw, 3rem);
  line-height: 1.05;
  letter-spacing: -0.03em;
  overflow-wrap: anywhere;
}

.meta {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 16px;
  margin-top: 10px;
  color: var(--text-secondary);
  font-size: 0.92rem;
}

.meta button {
  padding: 0;
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  cursor: pointer;
}

.meta button:hover {
  color: var(--text-primary);
}

.meta strong {
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
}

.bio {
  max-width: 62ch;
  margin-top: 12px;
  color: var(--text-primary);
  line-height: 1.6;
  white-space: pre-line;
}

.head-action > * {
  min-width: 112px;
}

/* Tabs */
.segmented {
  display: flex;
  align-self: flex-start;
  gap: 2px;
  max-width: 100%;
  padding: 4px;
  border-radius: var(--radius-control);
  overflow-x: auto;
  scrollbar-width: none;
}

.segmented button {
  flex-shrink: 0;
  padding: 8px 16px;
  border: none;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.86rem;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.2s ease;
}

.segmented button span {
  margin-left: 3px;
  color: var(--text-muted);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.segmented button.active,
.segmented button:hover {
  color: var(--text-primary);
}

.empty {
  padding: 40px 0;
  color: var(--text-secondary);
  text-align: center;
}

/* Titles */
.title-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 24px 18px;
}

.title-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 0;
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.poster {
  position: relative;
  display: block;
  margin-bottom: 6px;
  border-radius: var(--radius-card);
  overflow: hidden;
  background: var(--bg-surface);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.35);
  transition: transform 0.3s var(--ease-out);
}

.poster img {
  display: block;
  width: 100%;
  aspect-ratio: 2 / 3;
  object-fit: cover;
}

.title-card:hover .poster {
  transform: translateY(-3px);
}

.title-card:focus-visible {
  outline: none;
}

.title-card:focus-visible .poster {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}

.fav {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 26px;
  height: 26px;
  padding: 6px;
  border-radius: 50%;
  background: rgba(14, 16, 21, 0.72);
  color: #ff6b81;
}

.title {
  color: var(--text-primary);
  font-size: 0.92rem;
  line-height: 1.3;
}

.title-card:hover .title {
  color: var(--accent);
}

.line {
  display: flex;
  gap: 8px;
  color: var(--text-muted);
  font-size: 0.8rem;
}

.score {
  color: var(--accent-star);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.yours {
  color: var(--accent);
  font-size: 0.76rem;
  font-weight: 700;
}

.collections-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}

/* People */
.people-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  max-width: 720px;
}

.person {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 4px;
  border-bottom: 1px solid var(--border-subtle);
}

.person:last-child {
  border-bottom: none;
}

.person-text {
  flex: 1;
  min-width: 0;
}

.person-name {
  color: var(--text-primary);
  font-weight: 800;
  text-decoration: none;
}

.person-name:hover {
  color: var(--accent);
}

.person-bio {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 0.88rem;
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.follow-btn {
  flex-shrink: 0;
  min-width: 104px;
  padding: 8px 16px;
  font-size: 0.84rem;
}

.you {
  flex-shrink: 0;
  padding: 6px 12px;
  border-radius: var(--radius-control);
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 700;
}

/* Loading and missing */
.sk {
  border-radius: 10px;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0.09), rgba(255, 255, 255, 0.04));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}

.avatar.sk {
  border-radius: 50%;
}

.sk-title {
  width: 50%;
  height: 44px;
  margin-bottom: 14px;
}

.sk-line {
  width: 70%;
  height: 14px;
}

@keyframes shimmer {
  from { background-position: 100% 0; }
  to { background-position: -100% 0; }
}

.missing {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  padding: 40px 0;
}

.missing p {
  color: var(--text-secondary);
}

@media (max-width: 700px) {
  .public-profile-page {
    gap: 22px;
    padding-top: 4px;
  }

  .profile-head {
    grid-template-columns: 76px minmax(0, 1fr);
    gap: 14px 18px;
  }

  .avatar.xl {
    width: 76px;
    height: 76px;
    font-size: 1.5rem;
  }

  .head-text h1 {
    font-size: 1.9rem;
  }

  .meta {
    gap: 2px 12px;
    margin-top: 6px;
    font-size: 0.85rem;
  }

  .head-action {
    grid-column: 1 / -1;
  }

  .head-action > * {
    width: 100%;
  }

  .title-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 20px 14px;
  }
}
</style>
