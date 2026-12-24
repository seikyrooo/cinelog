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
        <div v-for="n in 2" :key="n" class="post post-skeleton" aria-hidden="true">
          <div class="sk sk-line short"></div>
          <div class="post-body">
            <div class="sk sk-poster"></div>
            <div class="sk-col">
              <div class="sk sk-line"></div>
              <div class="sk sk-line short"></div>
              <div class="sk sk-line"></div>
            </div>
          </div>
        </div>
      </div>

      <div v-else-if="feedPosts.length === 0" class="empty-note">
        <h2>Nothing rated yet</h2>
        <p>Rate a title in your library and it shows up here, next to what your friends rate.</p>
        <div class="empty-actions">
          <NuxtLink to="/watchlist" class="btn-primary">Open your library</NuxtLink>
          <button class="btn-secondary" @click="showPeople">Find friends</button>
        </div>
      </div>

      <div v-else class="feed-list">
        <article
          v-for="act in feedPosts"
          :key="'act-' + act.id"
          :class="['post', { quiet: !(act.review || act.notes), focused: act.id === focusPost?.id }]"
        >
          <img
            v-if="act.movie"
            class="post-ambient"
            :src="ambientUrl(act.movie)"
            alt=""
            aria-hidden="true"
            loading="lazy"
            decoding="async"
          />

          <header class="post-who">
            <NuxtLink :to="profileLink(act.user)" class="avatar" :aria-label="`@${act.user?.username}`">
              <img v-if="act.user?.avatar_url" :src="getAvatarUrl(act.user.avatar_url)" alt="" loading="lazy" @error="onAvatarError" />
              <span v-else>{{ (act.user?.username || 'CL').slice(0, 2).toUpperCase() }}</span>
            </NuxtLink>
            <p>
              <NuxtLink :to="profileLink(act.user)" class="who-name">@{{ act.user?.username }}</NuxtLink>
              {{ getActivityActionLabel(act) }}
              <span class="who-time">· {{ formatRelativeTime(act.updated_at || act.created_at) }}<template v-if="act.is_edited"> · edited</template></span>
            </p>
          </header>

          <div class="post-body">
            <button class="post-poster" :aria-label="`Open ${act.movie?.title}`" @click="openTitle(act)">
              <img :src="getPosterUrl(act.movie)" :alt="act.movie?.title || 'Poster'" loading="lazy" @error="onImageError" />
            </button>

            <div class="post-head">
              <div class="post-title">
                <h3><button class="title-link" @click="openTitle(act)">{{ act.movie?.title }}</button></h3>
                <p class="post-meta">
                  {{ formatYear(act.movie?.release_date || act.movie?.first_air_date) }} · {{ act.movie?.media_type === 'tv' ? 'Series' : 'Movie' }}
                </p>
              </div>
              <p v-if="act.rating > 0" class="post-rating" :aria-label="`Rated ${act.rating} out of 10`">
                <strong>{{ act.rating }}</strong><span>/10</span>
              </p>
            </div>

            <blockquote v-if="act.review || act.notes" class="post-review">{{ act.review || act.notes }}</blockquote>

            <p class="post-tags">
              <span :class="['tag', act.status]">
                {{ getStatusLabel(act.status) }}<template v-if="act.movie?.media_type === 'tv' && act.episodes_watched > 0"> · episode {{ act.episodes_watched }}</template>
              </span>
              <span v-if="act.favorite" class="tag fav">Favorite</span>
            </p>
          </div>

          <footer class="post-actions">
            <button
              :class="['act-btn', { liked: act.is_liked }]"
              :aria-pressed="!!act.is_liked"
              :aria-label="act.is_liked ? 'Unlike' : 'Like'"
              @click="toggleLike(act)"
            >
              <svg viewBox="0 0 24 24" :fill="act.is_liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="M12 21s-7.5-4.6-9.5-9.2C1 8.2 3.4 4.5 7 4.5c2 0 3.6 1.1 5 2.9 1.4-1.8 3-2.9 5-2.9 3.6 0 6 3.7 4.5 7.3C19.5 16.4 12 21 12 21z"/></svg>
              <span>{{ act.likes_count || 0 }}</span>
            </button>
            <button
              :class="['act-btn', { on: expandedComments[act.id] }]"
              :aria-expanded="!!expandedComments[act.id]"
              aria-label="Comments"
              @click="toggleComments(act)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
              <span>{{ act.comments_count || 0 }}</span>
            </button>
          </footer>

          <div v-if="expandedComments[act.id]" class="comments">
            <p v-if="loadingComments[act.id]" class="comments-note">Loading comments…</p>
            <template v-else>
              <p v-if="!commentsData[act.id]?.length" class="comments-note">No comments yet.</p>
              <div v-for="comm in commentsData[act.id]" :key="'comm-' + comm.id" class="comment">
                <NuxtLink :to="profileLink(comm.user)" class="avatar small" :aria-label="`@${comm.user?.username}`">
                  <img v-if="comm.user?.avatar_url" :src="getAvatarUrl(comm.user.avatar_url)" alt="" @error="onAvatarError" />
                  <span v-else>{{ (comm.user?.username || 'C').slice(0, 1).toUpperCase() }}</span>
                </NuxtLink>
                <div class="comment-body">
                  <p class="comment-meta">
                    <NuxtLink :to="profileLink(comm.user)" class="who-name">@{{ comm.user?.username }}</NuxtLink>
                    <span class="who-time">{{ formatRelativeTime(comm.created_at) }}</span>
                    <button v-if="authStore.userId === comm.user_id" class="comment-delete" aria-label="Delete comment" @click="deleteComment(act, comm.id)">Delete</button>
                  </p>
                  <p class="comment-text">{{ comm.content }}</p>
                </div>
              </div>
            </template>

            <form class="comment-form glass" @submit.prevent="submitComment(act)">
              <input
                v-model="commentInputs[act.id]"
                type="text"
                placeholder="Write a comment"
                aria-label="Write a comment"
                :disabled="submittingComment[act.id]"
              />
              <button type="submit" :disabled="!commentInputs[act.id]?.trim() || submittingComment[act.id]">
                {{ submittingComment[act.id] ? 'Posting…' : 'Post' }}
              </button>
            </form>
          </div>
        </article>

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

      <div v-else-if="users.length === 0" class="empty-note">
        <h2>{{ searchQuery ? 'No one found' : 'No one else here yet' }}</h2>
        <p v-if="searchQuery">No one matches “{{ searchQuery }}”.</p>
        <p v-else>Send your friends the invite link. Once they sign up, they show up here.</p>
        <button v-if="searchQuery" class="btn-secondary" @click="clearSearch">Clear search</button>
      </div>

      <ul v-else class="people-list">
        <li v-for="user in users" :key="user.id" class="person">
          <NuxtLink :to="profileLink(user)" class="avatar large" :aria-label="`@${user.username}`">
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

const { showToast } = useToast()

const authStore = useAuthStore()
const api = useApi()

const activeTab = ref<'activity' | 'discover'>('activity')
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

const loadActivityFeed = async () => {
  isLoadingActivities.value = true
  try {
    const res = await api.getSocialFeed({ type: 'following', limit: FEED_PAGE_SIZE, page: 1 })
    activities.value = res?.data || []
    feedPage.value = 1
    hasMoreActivities.value = activities.value.length === FEED_PAGE_SIZE
  } catch (err) {
    console.error('Failed to load social feed:', err)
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
  } catch (err) {
    console.error('Failed to load older activity:', err)
  } finally {
    isLoadingMore.value = false
  }
}

// A notification links to one post (?post=id): it goes first in the feed with
// its comments open, even when it is too old for the first page.
const route = useRoute()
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
    expandedComments[id] = true
    await loadComments(id)
  } catch {
    focusPost.value = null
    showToast('That post is private or was removed.')
  }
}
watch(() => route.query.post, loadFocusPost)

const loadUsers = async (q?: string) => {
  isLoadingUsers.value = true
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
    users.value = res?.data || []
  } catch (err) {
    console.error('Failed to load users:', err)
  } finally {
    isLoadingUsers.value = false
  }
}

const getActivityActionLabel = (act: any): string => {
  if (act.review || act.notes) return 'reviewed'
  if (act.rating > 0) return 'rated'
  if (act.favorite) return 'added a favorite'
  return 'logged'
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
    useRouter().push('/login')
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
  } catch (err) {
    console.error('Failed to toggle follow status:', err)
    user.is_following = currentlyFollowing
    user.followers_count = Math.max(0, user.followers_count + (currentlyFollowing ? 1 : -1))
  } finally {
    togglingMap[user.id] = false
  }
}

const togglingLikeMap = reactive<Record<number, boolean>>({})
const expandedComments = reactive<Record<number, boolean>>({})
const commentsData = reactive<Record<number, any[]>>({})
const loadingComments = reactive<Record<number, boolean>>({})
const commentInputs = reactive<Record<number, string>>({})
const submittingComment = reactive<Record<number, boolean>>({})

const toggleLike = async (act: any) => {
  if (!authStore.isAuth) {
    useRouter().push('/login')
    return
  }
  if (togglingLikeMap[act.id]) return
  togglingLikeMap[act.id] = true

  const currentlyLiked = act.is_liked
  act.is_liked = !currentlyLiked
  act.likes_count = Math.max(0, (act.likes_count || 0) + (currentlyLiked ? -1 : 1))

  try {
    const res = await api.toggleActivityLike(act.id)
    if (res && typeof res.liked === 'boolean') {
      act.is_liked = res.liked
      act.likes_count = res.likes_count
    }
  } catch (err) {
    console.error('Failed to toggle like:', err)
    act.is_liked = currentlyLiked
    act.likes_count = Math.max(0, (act.likes_count || 0) + (currentlyLiked ? 1 : -1))
  } finally {
    togglingLikeMap[act.id] = false
  }
}

const toggleComments = async (act: any) => {
  expandedComments[act.id] = !expandedComments[act.id]
  if (expandedComments[act.id] && !commentsData[act.id]) {
    await loadComments(act.id)
  }
}

const loadComments = async (activityId: number) => {
  loadingComments[activityId] = true
  try {
    const res = await api.getActivityComments(activityId)
    commentsData[activityId] = res?.data || []
  } catch (err) {
    console.error('Failed to load comments:', err)
  } finally {
    loadingComments[activityId] = false
  }
}

const submitComment = async (act: any) => {
  if (!authStore.isAuth) {
    useRouter().push('/login')
    return
  }
  const text = commentInputs[act.id]?.trim()
  if (!text || submittingComment[act.id]) return

  submittingComment[act.id] = true
  try {
    const res = await api.postActivityComment(act.id, text)
    if (res?.data) {
      if (!commentsData[act.id]) commentsData[act.id] = []
      commentsData[act.id].push(res.data)
      act.comments_count = res.comments_count || (act.comments_count || 0) + 1
      commentInputs[act.id] = ''
    }
  } catch (err) {
    console.error('Failed to post comment:', err)
  } finally {
    submittingComment[act.id] = false
  }
}

const deleteComment = async (act: any, commentId: number) => {
  try {
    await api.deleteActivityComment(commentId)
    if (commentsData[act.id]) {
      commentsData[act.id] = commentsData[act.id].filter(c => c.id !== commentId)
    }
    act.comments_count = Math.max(0, (act.comments_count || 1) - 1)
  } catch (err) {
    console.error('Failed to delete comment:', err)
  }
}

const { getAvatarUrl, getPosterUrl, onAvatarError, onImageError, formatYear, formatRelativeTime, getStatusLabel } = useFormatters()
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

.post {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 18px 20px 14px;
  border-radius: 22px;
  background: var(--bg-card);
  box-shadow: inset 0 0 0 1px var(--border-subtle);
}

/* The post a notification pointed to. */
.post.focused {
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--accent) 55%, transparent);
}

/* The poster's own colors glow behind the post. */
.post-ambient {
  position: absolute;
  z-index: -1;
  inset: -40% -10% auto -10%;
  width: 120%;
  height: 140%;
  object-fit: cover;
  filter: blur(56px) saturate(1.6);
  opacity: 0.26;
  pointer-events: none;
}

.post::after {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 0;
  background: linear-gradient(180deg, rgba(20, 23, 29, 0.2), rgba(20, 23, 29, 0.85) 75%);
  pointer-events: none;
}

.post-who {
  display: flex;
  align-items: center;
  gap: 10px;
}

.post-who p {
  min-width: 0;
  color: var(--text-secondary);
  font-size: 0.86rem;
  line-height: 1.35;
}

.who-name {
  color: var(--text-primary);
  font-weight: 700;
  text-decoration: none;
}

.who-name:hover {
  text-decoration: underline;
}

.who-time {
  color: var(--text-muted);
}

.avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  overflow: hidden;
  border-radius: 50%;
  background: rgba(240, 169, 59, 0.16);
  color: var(--accent);
  font-size: 0.72rem;
  font-weight: 800;
  text-decoration: none;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar.small {
  width: 28px;
  height: 28px;
  font-size: 0.66rem;
}

.avatar.large {
  width: 48px;
  height: 48px;
  font-size: 0.85rem;
}

.post-body {
  display: grid;
  grid-template-columns: 128px minmax(0, 1fr);
  grid-template-areas:
    'poster head'
    'poster review'
    'poster tags';
  grid-template-rows: auto 1fr auto;
  column-gap: 20px;
  row-gap: 12px;
}

/* A rating without words takes less room than a review. */
.post.quiet .post-body {
  grid-template-columns: 84px minmax(0, 1fr);
  grid-template-areas:
    'poster head'
    'poster tags';
  grid-template-rows: auto 1fr;
}

.post.quiet .post-tags {
  align-self: end;
}

.post-poster {
  grid-area: poster;
  align-self: start;
  padding: 0;
  border: none;
  border-radius: 12px;
  overflow: hidden;
  background: var(--bg-surface);
  aspect-ratio: 2 / 3;
  cursor: pointer;
  box-shadow: 0 14px 30px rgba(0, 0, 0, 0.45);
  transition: transform 0.35s var(--ease-out);
}

.post-poster:hover {
  transform: translateY(-3px) scale(1.02);
}

.post-poster img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.post-head {
  grid-area: head;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.post-title h3 {
  font-size: 1.35rem;
  line-height: 1.15;
  letter-spacing: -0.02em;
  text-wrap: balance;
}

.title-link {
  padding: 0;
  border: none;
  background: none;
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.title-link:hover {
  color: var(--accent);
}

.post-meta {
  margin-top: 4px;
  color: var(--text-muted);
  font-size: 0.82rem;
}

.post-rating {
  flex-shrink: 0;
  display: flex;
  align-items: baseline;
  gap: 2px;
  font-family: var(--font-heading);
  line-height: 0.9;
}

.post-rating strong {
  color: var(--accent);
  font-size: 2.6rem;
  font-weight: 800;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
}

.post-rating span {
  color: var(--text-muted);
  font-size: 0.9rem;
  font-weight: 600;
}

.post-review {
  grid-area: review;
  max-width: 62ch;
  color: var(--text-primary);
  font-size: 1.02rem;
  line-height: 1.6;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.post-review::before {
  content: '“';
  margin-right: 1px;
  color: var(--accent);
  font-family: var(--font-heading);
  font-weight: 800;
}

.post-review::after {
  content: '”';
  color: var(--accent);
  font-family: var(--font-heading);
  font-weight: 800;
}

.post-tags {
  grid-area: tags;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.tag {
  padding: 4px 10px;
  border-radius: var(--radius-control);
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-secondary);
  font-size: 0.74rem;
  font-weight: 700;
}

.tag.completed {
  color: var(--accent-success);
}

.tag.watching {
  color: var(--accent);
}

.tag.fav {
  background: rgba(240, 169, 59, 0.14);
  color: var(--accent);
}

.post-actions {
  display: flex;
  gap: 4px;
  margin-left: -8px;
}

.act-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 10px;
  border: none;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.84rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.act-btn svg {
  width: 18px;
  height: 18px;
  transition: transform 0.3s var(--ease-out);
}

.act-btn:hover,
.act-btn.on {
  background: rgba(255, 255, 255, 0.07);
  color: var(--text-primary);
}

.act-btn.liked {
  color: #f07a6a;
}

.act-btn.liked svg {
  transform: scale(1.12);
}

/* Comments */
.comments {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 14px;
  border-top: 1px solid var(--border-subtle);
}

.comments-note {
  color: var(--text-muted);
  font-size: 0.85rem;
}

.comment {
  display: flex;
  gap: 10px;
}

.comment-body {
  min-width: 0;
}

.comment-meta {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 0.82rem;
}

.comment-delete {
  margin-left: auto;
  padding: 0;
  border: none;
  background: none;
  color: var(--text-muted);
  font: inherit;
  font-size: 0.76rem;
  cursor: pointer;
}

.comment-delete:hover {
  color: #f0a08a;
}

.comment-text {
  margin-top: 2px;
  color: var(--text-primary);
  font-size: 0.9rem;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.comment-form {
  display: flex;
  gap: 6px;
  padding: 4px 4px 4px 16px;
  border-radius: var(--radius-control);
}

.comment-form input {
  flex: 1;
  min-width: 0;
  border: none;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.9rem;
}

.comment-form input:focus {
  box-shadow: none !important;
}

.comment-form button {
  padding: 8px 16px;
  border: none;
  border-radius: var(--radius-control);
  background: var(--accent);
  color: var(--accent-ink);
  font: inherit;
  font-size: 0.84rem;
  font-weight: 800;
  cursor: pointer;
}

.comment-form button:disabled {
  background: rgba(255, 255, 255, 0.08);
  color: var(--text-muted);
  cursor: default;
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
  gap: 14px;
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

  .post {
    padding: 16px 16px 12px;
    border-radius: 20px;
  }

  .post.quiet .post-body {
    grid-template-columns: 72px minmax(0, 1fr);
  }

  .post-body {
    grid-template-columns: 92px minmax(0, 1fr);
    grid-template-areas:
      'poster head'
      'poster tags'
      'review review';
    grid-template-rows: 1fr auto auto;
    column-gap: 14px;
  }

  .post-head {
    flex-direction: column;
    gap: 8px;
  }

  .post-title h3 {
    font-size: 1.15rem;
  }

  .post-rating strong {
    font-size: 2rem;
  }

  .post-review {
    font-size: 0.96rem;
  }

  .people-tools {
    flex-direction: column;
  }

  .people-search input {
    padding: 12px 0;
  }
}
</style>
