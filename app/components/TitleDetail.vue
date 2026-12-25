<template>
  <MediaDetailModal
    :media="activeItem"
    :title="activeItem?.title || activeItem?.name || ''"
    :overview="activeItem?.overview"
    :status="detailedInfo?.media_status"
    :is-tv="isTv"
    :vote-average="activeItem?.vote_average"
    :director="detailedInfo?.director"
    :seasons-count="seasonsCount"
    :selected-season="selectedSeason"
    :episodes="episodesList"
    :loading-episodes="isLoadingEpisodes"
    :episodes-failed="episodesFailed"
    :watched-count="entry ? entry.episodes_watched : null"
    :is-episode-watched="isEpisodeWatched"
    :detail="detailedInfo"
    :series="filmSeries"
    @close="emit('close')"
    @open-title="emit('open', $event)"
    @select-season="fetchSeasonEpisodes"
    @toggle-episode="toggleEpisodeWatched"
  >
    <template #actions>
      <div class="title-actions surface">
        <div class="status-group" role="group" aria-label="Status in your library">
          <button
            v-for="option in statusOptions"
            :key="option.value"
            :class="['status-option', { active: entry?.status === option.value }]"
            :aria-pressed="entry?.status === option.value"
            :disabled="isSaving"
            @click="setStatus(option.value)"
          >
            {{ option.label }}
          </button>
        </div>

        <div class="rating-line">
          <span class="line-label">Your rating</span>
          <StarRatingSlider :model-value="entry?.rating || 0" size="sm" :show-sentiment="false" aria-label="Your rating" @change="rate" />
        </div>

        <div class="secondary-line">
          <button :class="['text-btn', { on: entry?.favorite }]" :aria-pressed="!!entry?.favorite" :disabled="isSaving" @click="toggleFavorite">
            <svg viewBox="0 0 24 24" :fill="entry?.favorite ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z" />
            </svg>
            {{ entry?.favorite ? 'Favorite' : 'Add to favorites' }}
          </button>
          <button v-if="entry" class="text-btn quiet" :disabled="isSaving" @click="remove">Remove from library</button>
        </div>

        <div v-if="canRewatch" class="review-block">
          <p class="block-title">
            Rewatches
            <span>{{ rewatches.length ? `seen ${rewatches.length + 1} times` : 'seen once so far' }}</span>
          </p>
          <form class="rewatch-form" @submit.prevent="logRewatch">
            <input v-model="rewatchDate" type="date" :max="todayISO()" required aria-label="Date watched again" />
            <button type="submit" :disabled="isSaving">Log a rewatch</button>
          </form>
          <ul v-if="rewatches.length" class="rewatch-list">
            <li v-for="r in rewatches" :key="r.id">
              {{ formatDay(r.watched_at) }}
              <button :aria-label="`Remove the rewatch on ${formatDay(r.watched_at)}`" @click="removeRewatch(r.id)">×</button>
            </li>
          </ul>
        </div>

        <div v-if="entry" class="review-block">
          <button class="picker-toggle" :aria-expanded="reviewOpen" @click="openReview">
            {{ entry.review ? 'Your review' : 'Write a review' }}
            <span aria-hidden="true">{{ reviewOpen ? '−' : '+' }}</span>
          </button>
          <p v-if="!reviewOpen && entry.review" class="review-preview">{{ entry.review }}</p>
          <form v-if="reviewOpen" class="review-form" @submit.prevent="saveReview">
            <textarea v-model="reviewText" maxlength="500" rows="3" placeholder="What did you think?" aria-label="Review" />
            <label class="review-public">
              <input v-model="reviewPublic" type="checkbox" />
              Show my rating and review in the Community feed
            </label>
            <div class="review-foot">
              <span>{{ reviewText.length }}/500</span>
              <button type="submit" :disabled="isSaving">Save review</button>
            </div>
          </form>
        </div>

        <div v-if="authStore.isAuth" class="collection-picker">
          <button class="picker-toggle" :aria-expanded="pickerOpen" @click="togglePicker">
            Add to a collection
            <span aria-hidden="true">{{ pickerOpen ? '−' : '+' }}</span>
          </button>
          <div v-if="pickerOpen" class="picker-body">
            <p v-if="collections === null" class="picker-note">Loading…</p>
            <label v-for="c in collections || []" :key="c.id" class="picker-row">
              <input type="checkbox" :checked="c.has_title" @change="toggleCollection(c)" />
              <span>{{ c.name }}</span>
            </label>
            <form class="picker-new" @submit.prevent="newCollection">
              <input v-model="newName" maxlength="80" placeholder="New collection" aria-label="New collection name" />
              <button type="submit" :disabled="!newName.trim()">Add</button>
            </form>
          </div>
        </div>
      </div>

      <div v-if="providers" class="providers surface">
        <h3 class="line-label">Where to watch in Indonesia</h3>
        <div v-for="group in providerGroups" :key="group.label" class="provider-row">
          <span class="provider-kind">{{ group.label }}</span>
          <a
            v-for="p in group.items"
            :key="p.provider_id"
            :href="providers.link"
            target="_blank"
            rel="noopener"
            class="provider"
            :title="p.provider_name"
          >
            <img :src="`https://image.tmdb.org/t/p/w92${p.logo_path}`" :alt="p.provider_name" loading="lazy" />
          </a>
        </div>
        <p v-if="!providerGroups.length" class="provider-none">Not on any streaming service here yet.</p>
        <p class="provider-credit">Availability from JustWatch, through TMDB.</p>
      </div>
    </template>
  </MediaDetailModal>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// Detail of a TMDB title with the controls to keep it in the library: status,
// rating, favorite, episodes and collections. Used wherever a title is opened.
const props = defineProps<{ item: any }>()
const emit = defineEmits<{
  close: []
  saved: [entry: any]
  removed: [title: { id: number; media_type: string }]
  toast: [message: string]
  open: [item: any]
}>()

const authStore = useAuthStore()
const { getMyCollections, createCollection, addToCollection, removeFromCollection, getRewatches, addRewatch, deleteRewatch } = useApi()

const activeItem = ref<any>({ ...props.item })
const isSaving = ref(false)
const detailedInfo = ref<any>(null)
const selectedSeason = ref(1)
const episodesList = ref<any[]>([])
const isLoadingEpisodes = ref(false)
const episodesFailed = ref(false)
const entry = ref<any>(null)
const filmSeries = ref<{ name: string; parts: any[] } | null>(null)
const providers = ref<any>(null)

const tmdbId = computed(() => Number(props.item.id || props.item.tmdb_id))
const mediaType = computed(() => props.item.media_type || 'movie')
const isTv = computed(() => mediaType.value === 'tv')

const seasonsCount = computed(() => detailedInfo.value?.seasons?.length || detailedInfo.value?.total_seasons || 1)

const statusOptions = computed(() => {
  const options = [{ value: 'plan_to_watch', label: 'Want to watch' }]
  if (isTv.value) options.push({ value: 'watching', label: 'Watching' })
  options.push({ value: 'completed', label: 'Watched' })
  if (isTv.value) options.push({ value: 'dropped', label: 'Dropped' })
  if (entry.value?.status === 'on_hold') options.push({ value: 'on_hold', label: 'On hold' })
  return options
})

const statusMessages: Record<string, string> = {
  plan_to_watch: 'Saved to Want to watch',
  watching: 'Marked as watching',
  completed: 'Marked as watched',
  dropped: 'Marked as dropped',
  on_hold: 'Put on hold'
}

const providerGroups = computed(() => {
  const p = providers.value
  if (!p) return []
  const free = [...(p.free || []), ...(p.ads || [])]
  return [
    { label: 'Stream', items: p.flatrate || [] },
    { label: 'Free', items: free },
    { label: 'Rent', items: p.rent || [] },
    { label: 'Buy', items: p.buy || [] }
  ].filter((g) => g.items.length)
})

const signIn = useSignIn()
const requireSignIn = () => {
  if (authStore.isAuth) return true
  emit('toast', 'Sign in to save titles and rate them.')
  signIn()
  return false
}

const authHeaders = () => ({ Authorization: `Bearer ${authStore.token}` })

// Adds the title, or sends only the changed fields of its entry.
// Saves changes to the entry, creating it first if needed; true once saved.
const commit = async (changes: Record<string, any>, message: string): Promise<boolean> => {
  if (!requireSignIn()) return false
  isSaving.value = true
  try {
    let res: any
    if (entry.value?.id) {
      res = await $fetch(useApiUrl(`/api/me/library/${entry.value.id}`), {
        method: 'PATCH',
        headers: authHeaders(),
        body: changes
      })
    } else {
      const item = activeItem.value
      const detail = detailedInfo.value || {}
      res = await $fetch(useApiUrl('/api/me/library'), {
        method: 'POST',
        headers: authHeaders(),
        body: {
          tmdb_id: tmdbId.value,
          media_type: mediaType.value,
          title: item.title || item.name,
          overview: item.overview || '',
          poster_path: item.poster_path || '',
          backdrop_path: item.backdrop_path || '',
          release_date: item.release_date || item.first_air_date || '',
          vote_average: item.vote_average || 0,
          director: detail.director || '',
          cast: detail.cast || '',
          total_seasons: detail.total_seasons || 0,
          total_episodes: detail.total_episodes || 0,
          next_air_date: detail.next_air_date || '',
          next_episode_name: detail.next_episode_name || '',
          media_status: detail.media_status || '',
          ...changes
        }
      })
    }
    if (res?.data) {
      entry.value = res.data
      emit('saved', res.data)
      emit('toast', message)
    }
    return true
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not save. Try again.')
    return false
  } finally {
    isSaving.value = false
  }
}

const setStatus = (status: string) => {
  if (entry.value?.status === status) return
  const changes: Record<string, any> = { status }
  const total = entry.value?.total_episodes || detailedInfo.value?.total_episodes || 0
  if (isTv.value && status === 'completed' && total) changes.episodes_watched = total
  commit(changes, statusMessages[status] || 'Saved')
}

// A rating or a favorite means the title has been seen: a movie counts as
// watched, a series as being watched, unless it already has a status.
const seenStatus = () => entry.value?.status && entry.value.status !== 'plan_to_watch'
  ? entry.value.status
  : (isTv.value ? 'watching' : 'completed')

const rate = (value: number) => {
  if (!authStore.isAuth) {
    requireSignIn()
    return
  }
  const changes: Record<string, any> = { rating: value }
  if (value > 0 && seenStatus() !== entry.value?.status) changes.status = seenStatus()
  commit(changes, value > 0 ? `Rated ${value}/10` : 'Rating cleared')
}

const toggleFavorite = () => {
  const favorite = !entry.value?.favorite
  const changes: Record<string, any> = { favorite }
  if (favorite && seenStatus() !== entry.value?.status) changes.status = seenStatus()
  commit(changes, favorite ? 'Added to favorites' : 'Removed from favorites')
}

const reviewOpen = ref(false)
const reviewText = ref('')
const reviewPublic = ref(true)

const openReview = () => {
  reviewOpen.value = !reviewOpen.value
  reviewText.value = entry.value?.review || ''
  reviewPublic.value = entry.value?.is_public_feed !== false
}

const canRewatch = computed(() => !isTv.value && entry.value?.status === 'completed')
const rewatches = ref<{ id: number; watched_at: string }[]>([])
const todayISO = () => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}
const rewatchDate = ref(todayISO())
const formatDay = (iso: string) => new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })

watch(() => canRewatch.value && entry.value?.id, async (id) => {
  rewatches.value = []
  if (!id) return
  rewatches.value = (await getRewatches(id).catch(() => null))?.data || []
}, { immediate: true })

const logRewatch = async () => {
  if (!entry.value) return
  isSaving.value = true
  try {
    const res = await addRewatch(entry.value.id, rewatchDate.value)
    rewatches.value = [res.data, ...rewatches.value].sort((a, b) => b.watched_at.localeCompare(a.watched_at))
    emit('toast', `Rewatch logged for ${formatDay(res.data.watched_at)}`)
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not log the rewatch.')
  } finally {
    isSaving.value = false
  }
}

const removeRewatch = async (id: number) => {
  if (!entry.value) return
  try {
    await deleteRewatch(entry.value.id, id)
    rewatches.value = rewatches.value.filter((r) => r.id !== id)
  } catch {
    emit('toast', 'Could not remove that rewatch. Try again.')
  }
}

const saveReview = async () => {
  const text = reviewText.value.trim()
  // Stays open when the save fails, so the text is not lost from view.
  if (await commit({ review: text, is_public_feed: reviewPublic.value }, text ? 'Review saved' : 'Review removed')) reviewOpen.value = false
}

const remove = async () => {
  const e = entry.value
  if (!e || !confirm(`Remove "${activeItem.value.title || activeItem.value.name}" from your library? Its rating and progress go too.`)) return
  isSaving.value = true
  try {
    await $fetch(useApiUrl(`/api/me/library/${e.id}`), { method: 'DELETE', headers: authHeaders() })
    entry.value = null
    emit('removed', { id: tmdbId.value, media_type: mediaType.value })
    emit('toast', 'Removed from your library')
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not remove it.')
  } finally {
    isSaving.value = false
  }
}

// Episode numbers in the library count across seasons; specials (season 0) are left out.
const globalEpisode = (season: number, episode: number) => {
  const seasons = detailedInfo.value?.seasons || []
  if (seasons.length) {
    return seasons
      .filter((s: any) => s.season_number > 0 && s.season_number < season)
      .reduce((sum: number, s: any) => sum + (s.episode_count || 0), 0) + episode
  }
  const totalSeasons = detailedInfo.value?.total_seasons || 1
  const totalEps = detailedInfo.value?.total_episodes || 0
  if (totalSeasons > 1 && totalEps > 0) return (season - 1) * Math.ceil(totalEps / totalSeasons) + episode
  return episode
}

const isEpisodeWatched = (episode: number) => {
  if (!entry.value) return false
  const watched = entry.value.episodes_watched || 0
  const total = entry.value.total_episodes || entry.value.movie?.total_episodes || detailedInfo.value?.total_episodes || 0
  if (total > 0 && watched >= total) return true
  return globalEpisode(selectedSeason.value, episode) <= watched
}

const toggleEpisodeWatched = async (episode: number) => {
  if (!requireSignIn()) return
  const n = globalEpisode(selectedSeason.value, episode)
  const target = isEpisodeWatched(episode) ? Math.max(0, n - 1) : n

  if (!entry.value?.id) {
    await commit({ status: 'watching', season_watched: selectedSeason.value, episodes_watched: target }, `Progress logged: S${selectedSeason.value} E${episode}`)
    return
  }
  try {
    const res: any = await $fetch(useApiUrl(`/api/me/library/${entry.value.id}/set-progress`), {
      method: 'PUT',
      headers: { Authorization: `Bearer ${authStore.token}` },
      body: { season_watched: selectedSeason.value, episodes_watched: target }
    })
    entry.value = res.data
    emit('saved', res.data)
    emit('toast', res.data?.status === 'completed' ? 'Series completed.' : `Progress logged: S${selectedSeason.value} E${episode} (${target} eps)`)
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not save the progress.')
  }
}

// Season chips can be clicked faster than TMDB answers; only the season
// picked last may fill the list.
let seasonRun = 0
const fetchSeasonEpisodes = async (season: number) => {
  const run = ++seasonRun
  selectedSeason.value = season
  isLoadingEpisodes.value = true
  episodesFailed.value = false
  try {
    const res: any = await $fetch(useApiUrl('/api/tv/season'), { params: { id: tmdbId.value, season } })
    if (run === seasonRun) episodesList.value = res.data || []
  } catch {
    if (run !== seasonRun) return
    episodesList.value = []
    episodesFailed.value = true
  } finally {
    if (run === seasonRun) isLoadingEpisodes.value = false
  }
}

const pickerOpen = ref(false)
const collections = ref<any[] | null>(null)
const newName = ref('')

const togglePicker = async () => {
  pickerOpen.value = !pickerOpen.value
  if (pickerOpen.value && collections.value === null) {
    const res = await getMyCollections({ id: tmdbId.value, media_type: mediaType.value }).catch(() => null)
    collections.value = res?.data || []
  }
}

const toggleCollection = async (c: any) => {
  const item = { ...activeItem.value, id: tmdbId.value, media_type: mediaType.value }
  try {
    if (c.has_title) {
      await removeFromCollection(c.id, item)
      emit('toast', `Removed from ${c.name}`)
    } else {
      await addToCollection(c.id, item)
      emit('toast', `Added to ${c.name}`)
    }
    c.has_title = !c.has_title
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not change the collection.')
  }
}

const newCollection = async () => {
  try {
    const res = await createCollection({ name: newName.value, items: [{ ...activeItem.value, id: tmdbId.value, media_type: mediaType.value }] })
    collections.value = [{ ...res.data, has_title: true }, ...(collections.value || [])]
    emit('toast', `Added to ${res.data.name}`)
    newName.value = ''
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Could not create the collection.')
  }
}

onMounted(async () => {
  $fetch<any>(useApiUrl('/api/watch-providers'), { params: { id: tmdbId.value, type: mediaType.value } })
    .then((res) => { providers.value = res.available ? res.data : { link: '' } })
    .catch(() => { providers.value = null })
  // The TMDB details and the library entry load side by side. Without the
  // details the dialog still has what the card knew; the library entry must
  // never be skipped, or a saved title would look unsaved.
  const [detailRes, check]: any[] = await Promise.all([
    $fetch(useApiUrl('/api/detail'), { params: { id: tmdbId.value, type: mediaType.value } }).catch(() => null),
    authStore.isAuth
      ? $fetch(useApiUrl(`/api/me/library/check/${tmdbId.value}`), {
          params: { type: mediaType.value },
          headers: authHeaders()
        }).catch(() => null)
      : null
  ])
  if (detailRes?.data) {
    detailedInfo.value = detailRes.data
    activeItem.value = { ...activeItem.value, ...detailRes.data }
    const seriesId = detailRes.data.collection?.id
    if (seriesId) {
      $fetch<any>(useApiUrl('/api/movie/collection'), { params: { id: seriesId } })
        .then((res) => { filmSeries.value = res.data })
        .catch(() => null)
    }
  }
  if (check?.in_watchlist && check.data) {
    entry.value = check.data
    selectedSeason.value = check.data.season_watched || 1
  }
  if (isTv.value) await fetchSeasonEpisodes(selectedSeason.value)
})
</script>

<style scoped>
.title-actions,
.providers {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
  border-radius: 10px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.providers {
  margin-top: 12px;
  gap: 8px;
}

.status-group {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.status-option {
  flex: 1 1 auto;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--border-medium);
  background: rgba(244, 239, 230, 0.04);
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s, color 0.15s;
}

.status-option:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--text-primary);
}

.status-option.active {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.status-option:disabled {
  cursor: progress;
}

.line-label {
  display: block;
  margin-bottom: 4px;
  color: var(--text-muted);
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.secondary-line {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
}

.text-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 0;
  background: none;
  border: none;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
}

.text-btn svg {
  width: 16px;
  height: 16px;
}

.text-btn:hover:not(:disabled),
.text-btn.on {
  color: var(--accent);
}

.text-btn.quiet:hover:not(:disabled) {
  color: var(--accent-warning);
}

.provider-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.provider-kind {
  width: 48px;
  color: var(--text-secondary);
  font-size: 0.8rem;
}

.provider img {
  display: block;
  width: 34px;
  height: 34px;
  border-radius: 8px;
}

.provider-none {
  color: var(--text-secondary);
  font-size: 0.85rem;
}

.provider-credit {
  color: var(--text-muted);
  font-size: 0.72rem;
}

.collection-picker {
  padding-top: 10px;
  border-top: 1px solid var(--border-subtle);
}

.picker-toggle {
  display: flex;
  justify-content: space-between;
  width: 100%;
  padding: 4px 0;
  background: none;
  border: none;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
}

.picker-toggle:hover {
  color: var(--accent);
}

.picker-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 6px;
  max-height: 220px;
  overflow-y: auto;
}

.picker-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.85rem;
  color: var(--text-primary);
  cursor: pointer;
}

.picker-row span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-note {
  color: var(--text-muted);
  font-size: 0.8rem;
}

.picker-new {
  display: flex;
  gap: 6px;
  margin-top: 4px;
}

.picker-new input {
  flex: 1;
  min-width: 0;
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid var(--border-medium);
  background: var(--bg-secondary);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.85rem;
}

.picker-new button {
  padding: 6px 12px;
  border-radius: 6px;
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 700;
  cursor: pointer;
}

.picker-new button:disabled {
  opacity: 0.5;
  cursor: default;
}

.review-block {
  padding-top: 10px;
  border-top: 1px solid var(--border-subtle);
}

.review-preview {
  margin-top: 4px;
  color: var(--text-secondary);
  font-size: 0.85rem;
  white-space: pre-line;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.review-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 6px;
}

.review-form textarea {
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border-medium);
  background: var(--bg-secondary);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.88rem;
  resize: vertical;
}

.review-public {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-secondary);
  font-size: 0.82rem;
}

.review-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--text-muted);
  font-size: 0.75rem;
}

.review-foot button {
  padding: 6px 12px;
  border-radius: 6px;
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 700;
  cursor: pointer;
}

.block-title {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  color: var(--text-primary);
  font-size: 0.88rem;
  font-weight: 700;
}

.block-title span {
  color: var(--text-muted);
  font-weight: 500;
}

.rewatch-list {
  margin-top: 8px;
}

.rewatch-form {
  display: flex;
  gap: 8px;
}

.rewatch-form input {
  flex: 1;
  min-width: 0;
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--border-medium);
  background: var(--bg-secondary);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.85rem;
  color-scheme: dark;
}

.rewatch-form button {
  padding: 6px 12px;
  border-radius: 6px;
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 700;
  cursor: pointer;
}

.rewatch-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  list-style: none;
}

.rewatch-list li {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 4px 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  font-size: 0.8rem;
}

.rewatch-list button {
  border: none;
  background: none;
  color: var(--text-muted);
  font-size: 1rem;
  line-height: 1;
  cursor: pointer;
}

.rewatch-list button:hover {
  color: var(--accent-warning);
}
</style>
