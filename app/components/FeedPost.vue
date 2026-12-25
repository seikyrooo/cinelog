<template>
  <article :class="['post', { quiet: !(post.review || post.notes), focused }]">
    <img
      v-if="post.movie"
      class="post-ambient"
      :src="ambientUrl"
      alt=""
      aria-hidden="true"
      loading="lazy"
      decoding="async"
    />

    <header class="post-who">
      <NuxtLink :to="profileLink(post.user)" class="avatar" :aria-label="`@${post.user?.username}`">
        <img v-if="post.user?.avatar_url" :src="getAvatarUrl(post.user.avatar_url)" alt="" loading="lazy" @error="onAvatarError" />
        <span v-else>{{ (post.user?.username || 'CL').slice(0, 2).toUpperCase() }}</span>
      </NuxtLink>
      <p>
        <NuxtLink :to="profileLink(post.user)" class="who-name">@{{ post.user?.username }}</NuxtLink>
        {{ actionLabel }}
        <span class="who-time">· {{ formatRelativeTime(post.updated_at || post.created_at) }}<template v-if="post.is_edited"> · edited</template></span>
      </p>
    </header>

    <div class="post-body">
      <button class="post-poster" :aria-label="`Open ${post.movie?.title}`" @click="emit('open')">
        <img :src="getPosterUrl(post.movie)" :alt="post.movie?.title || 'Poster'" loading="lazy" @error="onImageError" />
      </button>

      <div class="post-head">
        <div class="post-title">
          <h2><button class="title-link" @click="emit('open')">{{ post.movie?.title }}</button></h2>
          <p class="post-meta">
            {{ formatYear(post.movie?.release_date || post.movie?.first_air_date) }} · {{ post.movie?.media_type === 'tv' ? 'Series' : 'Movie' }}
          </p>
        </div>
        <p v-if="post.rating > 0" class="post-rating" :aria-label="`Rated ${post.rating} out of 10`">
          <strong>{{ post.rating }}</strong><span>/10</span>
        </p>
      </div>

      <blockquote v-if="post.review || post.notes" class="post-review">{{ post.review || post.notes }}</blockquote>

      <p class="post-tags">
        <span :class="['tag', post.status]">
          {{ getStatusLabel(post.status) }}<template v-if="post.movie?.media_type === 'tv' && post.episodes_watched > 0"> · episode {{ post.episodes_watched }}</template>
        </span>
        <span v-if="post.favorite" class="tag fav">Favorite</span>
      </p>
    </div>

    <footer class="post-actions">
      <button
        :class="['act-btn', { liked: post.is_liked }]"
        :aria-pressed="!!post.is_liked"
        :aria-label="post.is_liked ? 'Unlike' : 'Like'"
        @click="toggleLike"
      >
        <svg viewBox="0 0 24 24" :fill="post.is_liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="M12 21s-7.5-4.6-9.5-9.2C1 8.2 3.4 4.5 7 4.5c2 0 3.6 1.1 5 2.9 1.4-1.8 3-2.9 5-2.9 3.6 0 6 3.7 4.5 7.3C19.5 16.4 12 21 12 21z"/></svg>
        <span>{{ post.likes_count || 0 }}</span>
      </button>
      <button
        :class="['act-btn', { on: open }]"
        :aria-expanded="open"
        aria-label="Comments"
        @click="toggleComments"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
        <span>{{ post.comments_count || 0 }}</span>
      </button>
    </footer>

    <div v-if="open" class="comments">
      <p v-if="loadingComments" class="comments-note">Loading comments…</p>
      <template v-else>
        <p v-if="!comments?.length" class="comments-note">No comments yet.</p>
        <div v-for="comm in comments" :key="'comm-' + comm.id" class="comment">
          <NuxtLink :to="profileLink(comm.user)" class="avatar small" :aria-label="`@${comm.user?.username}`">
            <img v-if="comm.user?.avatar_url" :src="getAvatarUrl(comm.user.avatar_url)" alt="" @error="onAvatarError" />
            <span v-else>{{ (comm.user?.username || 'C').slice(0, 1).toUpperCase() }}</span>
          </NuxtLink>
          <div class="comment-body">
            <p class="comment-meta">
              <NuxtLink :to="profileLink(comm.user)" class="who-name">@{{ comm.user?.username }}</NuxtLink>
              <span class="who-time">{{ formatRelativeTime(comm.created_at) }}</span>
              <button v-if="authStore.userId === comm.user_id" class="comment-delete" aria-label="Delete comment" @click="deleteComment(comm.id)">Delete</button>
            </p>
            <p class="comment-text">{{ comm.content }}</p>
          </div>
        </div>
      </template>

      <form class="comment-form glass" @submit.prevent="submitComment">
        <input
          v-model="draft"
          type="text"
          placeholder="Write a comment"
          aria-label="Write a comment"
          :disabled="posting"
        />
        <button type="submit" :disabled="!draft.trim() || posting">
          {{ posting ? 'Posting…' : 'Post' }}
        </button>
      </form>
    </div>
  </article>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// One post in the Community feed: who rated what, the likes, and the comment
// thread. The post object belongs to the feed list; likes and comment counts
// are updated on it in place.
const props = defineProps<{ post: any; focused?: boolean }>()
const emit = defineEmits<{ open: [] }>()

const authStore = useAuthStore()
const api = useApi()
const { showToast } = useToast()
const { getAvatarUrl, getPosterUrl, onAvatarError, onImageError, formatYear, formatRelativeTime, getStatusLabel } = useFormatters()

const signIn = useSignIn()
const profileLink = (user: any) => `/users/${encodeURIComponent(user?.username || '')}`

// The blurred glow behind the post uses the smallest poster TMDB serves.
const ambientUrl = computed(() => getPosterUrl(props.post.movie).replace('/t/p/w500/', '/t/p/w92/'))

const actionLabel = computed(() => {
  const p = props.post
  if (p.review || p.notes) return 'reviewed'
  if (p.rating > 0) return 'rated'
  if (p.favorite) return 'added a favorite'
  return 'logged'
})

let liking = false
const toggleLike = async () => {
  if (!authStore.isAuth) return signIn()
  if (liking) return
  liking = true
  const post = props.post
  const was = post.is_liked
  post.is_liked = !was
  post.likes_count = Math.max(0, (post.likes_count || 0) + (was ? -1 : 1))
  try {
    const res = await api.toggleActivityLike(post.id)
    if (typeof res?.liked === 'boolean') {
      post.is_liked = res.liked
      post.likes_count = res.likes_count
    }
  } catch {
    post.is_liked = was
    post.likes_count = Math.max(0, (post.likes_count || 0) + (was ? 1 : -1))
    showToast(was ? 'Could not take the like back. Try again.' : 'Could not like that. Try again.')
  } finally {
    liking = false
  }
}

const open = ref(false)
const comments = ref<any[] | null>(null)
const loadingComments = ref(false)
const draft = ref('')
const posting = ref(false)

const loadComments = async () => {
  loadingComments.value = true
  try {
    const res = await api.getActivityComments(props.post.id)
    comments.value = res?.data || []
  } catch {
    showToast('Comments did not load. Try again.')
  } finally {
    loadingComments.value = false
  }
}

const toggleComments = () => {
  open.value = !open.value
  if (open.value && !comments.value) loadComments()
}

// The post a notification points to opens with its latest comments.
watch(() => props.focused, (focused) => {
  if (!focused) return
  open.value = true
  loadComments()
}, { immediate: true })

const submitComment = async () => {
  if (!authStore.isAuth) return signIn()
  const text = draft.value.trim()
  if (!text || posting.value) return
  posting.value = true
  try {
    const res = await api.postActivityComment(props.post.id, text)
    if (res?.data) {
      comments.value = [...(comments.value || []), res.data]
      props.post.comments_count = res.comments_count || (props.post.comments_count || 0) + 1
      draft.value = ''
    }
  } catch {
    showToast('Your comment did not post. Try again.')
  } finally {
    posting.value = false
  }
}

const deleteComment = async (id: number) => {
  try {
    await api.deleteActivityComment(id)
    comments.value = (comments.value || []).filter(c => c.id !== id)
    props.post.comments_count = Math.max(0, (props.post.comments_count || 1) - 1)
  } catch {
    showToast('That comment could not be deleted.')
  }
}
</script>

<style scoped>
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

.post-title h2 {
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

@media (max-width: 640px) {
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

  .post-title h2 {
    font-size: 1.15rem;
  }

  .post-rating strong {
    font-size: 2rem;
  }

  .post-review {
    font-size: 0.96rem;
  }
}
</style>
