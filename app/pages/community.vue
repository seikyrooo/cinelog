<template>
  <div class="community-page">
    <header class="community-head">
      <div>
        <h1>Community</h1>
        <p class="subtitle">
          {{ activeTab === 'activity' ? 'What you and the people you follow rated lately.' : 'Your friends on Cinelog. Follow them to see their ratings in the feed.' }}
        </p>
      </div>
      <div v-lens class="segmented glass" role="tablist" aria-label="Community">
        <button role="tab" :aria-selected="activeTab === 'activity'" :class="{ active: activeTab === 'activity' }" @click="showFeed">Feed</button>
        <button role="tab" :aria-selected="activeTab === 'discover'" :class="{ active: activeTab === 'discover' }" @click="showPeople">People</button>
      </div>
    </header>

    <section v-if="activeTab === 'activity'" class="feed" aria-label="Feed">
      <div v-if="isLoadingActivities" class="feed-list" aria-busy="true">
        <div v-for="n in 2" :key="n" class="post-skeleton" aria-hidden="true">
          <div class="sk sk-line short"></div>
          <div class="sk-body">
            <div class="sk sk-poster"></div>
            <div class="sk-col">
              <div class="sk sk-line"></div>
              <div class="sk sk-line short"></div>
              <div class="sk sk-line"></div>
            </div>
          </div>
        </div>
      </div>

      <LoadFailed v-else-if="feedFailed" title="Could not load the feed" @retry="loadActivityFeed" />

      <div v-else-if="feedPosts.length === 0" class="empty-note">
        <h2>Nothing rated yet</h2>
        <p>Rate a title in your library and it shows up here, next to what your friends rate.</p>
        <div class="empty-actions">
          <NuxtLink to="/watchlist" class="btn-primary">Open your library</NuxtLink>
          <button class="btn-secondary" @click="showPeople">Find friends</button>
        </div>
      </div>

      <div v-else class="feed-list">
        <FeedPost
          v-for="act in feedPosts"
          :key="'act-' + act.id"
          :post="act"
          :focused="act.id === focusPost?.id"
          @open="openTitle(act)"
        />

        <div class="feed-more">
          <button v-if="hasMoreActivities" class="btn-secondary" :disabled="isLoadingMore" @click="loadMoreActivities">
            {{ isLoadingMore ? 'Loading…' : 'Load older ratings' }}
          </button>
          <p v-else class="feed-end">That is everything so far.</p>
        </div>
      </div>
    </section>

    <section v-else class="people" aria-label="People">
      <div class="people-tools">
        <label class="people-search glass">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input v-model="searchQuery" type="search" placeholder="Search by username" aria-label="Search people" @input="onSearchInput" />
        </label>
        <button class="btn-secondary" @click="copyInvite">Copy invite link</button>
      </div>

      <p v-if="isLoadingUsers" class="people-note">Loading people…</p>
      <LoadFailed v-else-if="peopleFailed" title="Could not load people" @retry="loadUsers(searchQuery.trim())" />

      <div v-else-if="users.length === 0" class="empty-note">
        <h2>{{ searchQuery ? 'No one found' : 'No one else here yet' }}</h2>
        <p v-if="searchQuery">No one matches “{{ searchQuery }}”.</p>
        <p v-else>Send your friends the invite link. Once they sign up, they show up here.</p>
        <button v-if="searchQuery" class="btn-secondary" @click="clearSearch">Clear search</button>
      </div>

      <ul v-else class="people-list">
        <li v-for="user in users" :key="user.id" class="person">
          <NuxtLink :to="profileLink(user)" class="avatar" :aria-label="`@${user.username}`">
            <img v-if="user.avatar_url" :src="getAvatarUrl(user.avatar_url)" alt="" loading="lazy" decoding="async" @error="onAvatarError" />
            <span v-else>{{ user.username.slice(0, 2).toUpperCase() }}</span>
          </NuxtLink>
          <div class="person-text">
            <NuxtLink :to="profileLink(user)" class="person-name">@{{ user.username }}</NuxtLink>
            <p v-if="user.bio" class="person-bio">{{ user.bio }}</p>
            <p class="person-counts">
              {{ user.watched_count }} logged · {{ user.followers_count }} {{ user.followers_count === 1 ? 'follower' : 'followers' }} · {{ user.following_count }} following
            </p>
          </div>
          <span v-if="user.is_self" class="you">You</span>
          <button
            v-else
            :class="['follow-btn', user.is_following ? 'btn-secondary' : 'btn-primary']"
            :disabled="togglingMap[user.id]"
            @click="toggleFollow(user)"
          >
            {{ user.is_following ? 'Following' : 'Follow' }}
          </button>
        </li>
      </ul>
    </section>

    <TitleDetail
      v-if="detailItem"
      :key="`${detailItem.media_type}-${detailItem.id}`"
      :item="detailItem"
      @open="detailItem = $event"
      @close="detailItem = null"
      @toast="showToast"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { useAuthStore } from '~/stores/auth'
import type { CommunityUser } from '~/composables/useApi'

useHead({ title: 'Community · Cinelog' })

const { showToast } = useToast()

const authStore = useAuthStore()
const api = useApi()

const route = useRoute()
const activeTab = ref<'activity' | 'discover'>(route.query.tab === 'people' ? 'discover' : 'activity')
const searchQuery = ref('')
const users = ref<CommunityUser[]>([])
const activities = ref<any[]>([])
const isLoadingUsers = ref(false)
const isLoadingActivities = ref(false)
const togglingMap = reactive<Record<number, boolean>>({})

let searchDebounceTimeout: any = null

onMounted(async () => {
  authStore.initAuth()
  await Promise.all([
    loadActivityFeed(),
    loadUsers(),
    loadFocusPost()
  ])
})

const FEED_PAGE_SIZE = 20
const feedPage = ref(1)
const hasMoreActivities = ref(false)
const isLoadingMore = ref(false)

const feedFailed = ref(false)
const peopleFailed = ref(false)

const loadActivityFeed = async () => {
  isLoadingActivities.value = true
  feedFailed.value = false
  try {
    const res = await api.getSocialFeed({ type: 'following', limit: FEED_PAGE_SIZE, page: 1 })
    activities.value = res?.data || []
    feedPage.value = 1
    hasMoreActivities.value = activities.value.length === FEED_PAGE_SIZE
  } catch {
    feedFailed.value = true
  } finally {
    isLoadingActivities.value = false
  }
}

// A full page means there may be more; the API has no total count.
const loadMoreActivities = async () => {
  isLoadingMore.value = true
  try {
    const next = feedPage.value + 1
    const res = await api.getSocialFeed({ type: 'following', limit: FEED_PAGE_SIZE, page: next })
    const seen = new Set(activities.value.map(a => a.id))
    const fresh = (res?.data || []).filter((a: any) => !seen.has(a.id))
    activities.value = [...activities.value, ...fresh]
    feedPage.value = next
    hasMoreActivities.value = (res?.data || []).length === FEED_PAGE_SIZE
  } catch {
    showToast('Could not load older posts. Try again.')
  } finally {
    isLoadingMore.value = false
  }
}

// A notification links to one post (?post=id): it goes first in the feed with
// its comments open, even when it is too old for the first page.
const focusPost = ref<any>(null)
const feedPosts = computed(() => {
  const pinned = focusPost.value
  if (!pinned) return activities.value
  return [pinned, ...activities.value.filter(a => a.id !== pinned.id)]
})

const loadFocusPost = async () => {
  const id = Number(route.query.post)
  if (!id) {
    focusPost.value = null
    return
  }
  activeTab.value = 'activity'
  try {
    const res = await api.getActivity(id)
    focusPost.value = res.data
  } catch {
    focusPost.value = null
    showToast('That post is private or was removed.')
  }
}
watch(() => route.query.post, loadFocusPost)

// Typing searches as you go; only the newest request may fill the list.
let usersRun = 0
const loadUsers = async (q?: string) => {
  const run = ++usersRun
  isLoadingUsers.value = true
  peopleFailed.value = false
  try {
    let res = await api.searchUsers(q)
    if ((!res?.data || res.data.length === 0) && !q) {
      try {
        const discoverRes = await api.getDiscoverUsers()
        if (discoverRes?.data && discoverRes.data.length > 0) {
          res = discoverRes
        }
      } catch {}
    }
    if (run === usersRun) users.value = res?.data || []
  } catch {
    if (run === usersRun) peopleFailed.value = true
  } finally {
    if (run === usersRun) isLoadingUsers.value = false
  }
}

const showFeed = () => {
  activeTab.value = 'activity'
  if (activities.value.length === 0) loadActivityFeed()
}

const showPeople = () => {
  activeTab.value = 'discover'
  if (users.value.length === 0) loadUsers()
}

const profileLink = (user: any) => `/users/${encodeURIComponent(user?.username || '')}`

// The blurred glow behind a post uses the smallest poster TMDB serves.
const ambientUrl = (movie: any) => getPosterUrl(movie).replace('/t/p/w500/', '/t/p/w92/')

const setAmbient = useAmbient()
watchEffect(() => {
  const first = activeTab.value === 'activity' ? feedPosts.value[0]?.movie : null
  setAmbient(first ? ambientUrl(first) : '')
})

const detailItem = ref<any>(null)
const openTitle = (act: any) => {
  if (!act.movie?.tmdb_id) return
  detailItem.value = { ...act.movie, id: act.movie.tmdb_id, name: act.movie.title }
}


const copyInvite = async () => {
  const link = `${window.location.origin}/register`
  try {
    await navigator.clipboard.writeText(link)
    showToast('Invite link copied. Send it to a friend.')
  } catch {
    showToast(`Invite link: ${link}`)
  }
}

const onSearchInput = () => {
  if (searchDebounceTimeout) clearTimeout(searchDebounceTimeout)
  searchDebounceTimeout = setTimeout(() => {
    loadUsers(searchQuery.value.trim())
  }, 300)
}

const clearSearch = () => {
  searchQuery.value = ''
  loadUsers()
}

const toggleFollow = async (user: CommunityUser) => {
  if (!authStore.isAuth) {
    navigateTo({ path: '/login', query: { redirect: '/community?tab=people' } })
    return
  }
  if (togglingMap[user.id]) return
  togglingMap[user.id] = true

  const currentlyFollowing = user.is_following

  user.is_following = !currentlyFollowing
  user.followers_count = Math.max(0, user.followers_count + (currentlyFollowing ? -1 : 1))

  try {
    if (currentlyFollowing) {
      await api.unfollowUser(user.id)
    } else {
      await api.followUser(user.id)
    }
  } catch {
    showToast(`Could not ${currentlyFollowing ? 'unfollow' : 'follow'} @${user.username}. Try again.`)
    user.is_following = currentlyFollowing
    user.followers_count = Math.max(0, user.followers_count + (currentlyFollowing ? 1 : -1))
  } finally {
    togglingMap[user.id] = false
  }
}

const { getAvatarUrl, getPosterUrl, onAvatarError } = useFormatters()
</script>

<style scoped>
.community-page {
  display: flex;
  flex-direction: column;
  gap: 26px;
  max-width: 760px;
  margin: 0 auto;
  width: 100%;
}

.community-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  padding-top: 8px;
}

.community-head h1 {
  font-size: clamp(2rem, 5vw, 2.8rem);
  letter-spacing: -0.03em;
  line-height: 1;
}

.subtitle {
  margin-top: 10px;
  max-width: 46ch;
  color: var(--text-secondary);
  font-size: 0.95rem;
  line-height: 1.5;
}

.segmented {
  display: flex;
  gap: 2px;
  padding: 4px;
  border-radius: var(--radius-control);
}

.segmented button {
  min-width: 96px;
  padding: 9px 18px;
  border: none;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.9rem;
  font-weight: 700;
  cursor: pointer;
  transition: color 0.2s ease;
}

.segmented button.active,
.segmented button:hover {
  color: var(--text-primary);
}

/* Feed */
.feed-list {
  display: flex;
  flex-direction: column;
  gap: 18px;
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

.feed-more {
  display: flex;
  justify-content: center;
  padding: 8px 0 4px;
}

.feed-end {
  color: var(--text-muted);
  font-size: 0.85rem;
}

/* Loading */
.post-skeleton {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 20px 14px;
  border-radius: 22px;
  background: var(--bg-card);
  box-shadow: inset 0 0 0 1px var(--border-subtle);
}

.sk-body {
  display: grid;
  grid-template-columns: 128px minmax(0, 1fr);
  column-gap: 20px;
}

.sk {
  border-radius: 8px;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0.09), rgba(255, 255, 255, 0.04));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}

.sk-poster {
  grid-row: span 3;
  aspect-ratio: 2 / 3;
  border-radius: 12px;
}

.sk-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sk-line {
  height: 14px;
}

.sk-line.short {
  width: 40%;
}

@keyframes shimmer {
  from { background-position: 100% 0; }
  to { background-position: -100% 0; }
}

/* Empty */
.empty-note {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 32px 0 8px;
}

.empty-note h2 {
  font-size: 1.5rem;
  letter-spacing: -0.02em;
}

.empty-note p {
  max-width: 48ch;
  color: var(--text-secondary);
  line-height: 1.55;
}

.empty-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 6px;
}

/* People */
.people {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.people-tools {
  display: flex;
  gap: 10px;
}

.people-search {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 18px;
  border-radius: var(--radius-control);
  color: var(--text-muted);
}

.people-search svg {
  width: 17px;
  height: 17px;
  flex-shrink: 0;
}

.people-search input {
  flex: 1;
  min-width: 0;
  padding: 11px 0;
  border: none;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.92rem;
}

.people-search input:focus {
  box-shadow: none !important;
}

.people-search:focus-within {
  box-shadow: var(--glass-rim), 0 0 0 2px var(--accent), var(--glass-drop);
}

.people-note {
  color: var(--text-muted);
  font-size: 0.9rem;
}

.people-list {
  list-style: none;
  display: flex;
  flex-direction: column;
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

.person-counts {
  margin-top: 3px;
  color: var(--text-muted);
  font-size: 0.8rem;
  font-variant-numeric: tabular-nums;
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

@media (max-width: 640px) {
  .community-head {
    align-items: stretch;
    flex-direction: column;
  }

  .segmented button {
    flex: 1;
  }

  .sk-body {
    grid-template-columns: 92px minmax(0, 1fr);
    column-gap: 14px;
  }

  .people-tools {
    flex-direction: column;
  }

  .people-search input {
    padding: 12px 0;
  }
}
</style>
