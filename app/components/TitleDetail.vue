<template>
  <MediaDetailModal
    :media="activeItem"
    :title="activeItem?.title || activeItem?.name || ''"
    :overview="activeItem?.overview"
    :status="detailedInfo?.media_status"
    :is-tv="isTv"
    :vote-average="activeItem?.vote_average"
    :user-rating="entry?.rating"
    :director="detailedInfo?.director"
    :cast="detailedInfo?.cast"
    :total-episodes="detailedInfo?.total_episodes"
    :loading-meta="isFetchingDetail"
    :seasons-count="seasonsCount"
    :selected-season="selectedSeason"
    :episodes="episodesList"
    :loading-episodes="isLoadingEpisodes"
    :watched-count="entry ? entry.episodes_watched : null"
    :is-episode-watched="isEpisodeWatched"
    @close="emit('close')"
    @select-season="fetchSeasonEpisodes"
    @toggle-episode="toggleEpisodeWatched"
  >
    <template #actions>
      <div class="quick-add-bar surface">
        <div class="quick-action-icon-row">
          <button
            @click="save('watching')"
            :class="['icon-action-btn', 'btn-primary-action', { 'in-watchlist': entry }]"
            :disabled="isSaving"
            :title="entry ? 'Save changes' : 'Add to watchlist'"
            :aria-label="entry ? 'Saved in watchlist' : 'Add to watchlist'"
          >
            <svg v-if="entry" class="action-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="20 6 9 17 4 12"></polyline>
            </svg>
            <svg v-else class="action-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
              <line x1="12" y1="5" x2="12" y2="19"></line>
              <line x1="5" y1="12" x2="19" y2="12"></line>
            </svg>
          </button>
          <button
            @click="form.favorite = !form.favorite; save('watching')"
            :class="['icon-action-btn', 'btn-secondary', { active: form.favorite }]"
            :title="form.favorite ? 'Favorited' : 'Add to favorites'"
            aria-label="Toggle favorite"
          >
            <svg class="action-svg" viewBox="0 0 24 24" :fill="form.favorite ? 'var(--accent)' : 'none'" :stroke="form.favorite ? 'var(--accent)' : 'currentColor'" stroke-width="2.2">
              <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
            </svg>
          </button>
        </div>

        <div v-if="entry" class="rating-input-row">
          <StarRatingSlider v-model="form.rating" size="sm" @change="save()" aria-label="Rate this title" />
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
    </template>
  </MediaDetailModal>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// Detail of a TMDB title with the controls to save it to the library, rate it and
// tick off episodes. Used wherever a title from TMDB is opened.
const props = defineProps<{ item: any }>()
const emit = defineEmits<{
  close: []
  saved: [entry: any]
  toast: [message: string]
}>()

const authStore = useAuthStore()
const router = useRouter()

const activeItem = ref<any>({ ...props.item })
const isSaving = ref(false)
const isFetchingDetail = ref(true)
const detailedInfo = ref<any>(null)
const selectedSeason = ref(1)
const episodesList = ref<any[]>([])
const isLoadingEpisodes = ref(false)
const entry = ref<any>(null)
const form = ref({ status: 'watching', rating: 0, favorite: false, notes: '', season_watched: 1, episodes_watched: 0, total_episodes: 0 })

const tmdbId = computed(() => props.item.id || props.item.tmdb_id)
const mediaType = computed(() => props.item.media_type || 'movie')
const isTv = computed(() => props.item.media_type === 'tv' || !props.item.media_type)

const seasonsCount = computed(() => detailedInfo.value?.seasons?.length || detailedInfo.value?.total_seasons || 1)

const requireSignIn = () => {
  if (authStore.isAuth) return true
  emit('toast', 'Please sign in first.')
  router.push('/login')
  return false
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
  form.value.season_watched = selectedSeason.value
  form.value.episodes_watched = target

  if (!entry.value?.id) {
    await save('watching', target)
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

const fetchSeasonEpisodes = async (season: number) => {
  selectedSeason.value = season
  isLoadingEpisodes.value = true
  try {
    const res: any = await $fetch(useApiUrl('/api/tv/season'), { params: { id: tmdbId.value, season } })
    episodesList.value = res.data || []
  } catch {
    episodesList.value = []
  } finally {
    isLoadingEpisodes.value = false
  }
}

const save = async (statusOverride?: string, episodesOverride?: number) => {
  if (!requireSignIn()) return
  isSaving.value = true
  const item = activeItem.value
  const detail = detailedInfo.value || {}
  try {
    const payload = {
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
      next_air_date: detail.next_air_date || '',
      next_episode_name: detail.next_episode_name || '',
      media_status: detail.media_status || '',
      // A rated movie has been watched.
      status: mediaType.value === 'movie' && form.value.rating > 0 ? 'completed' : (statusOverride || form.value.status),
      rating: Math.min(10, Math.max(0, form.value.rating)),
      favorite: form.value.favorite,
      notes: form.value.notes,
      season_watched: selectedSeason.value || form.value.season_watched,
      episodes_watched: episodesOverride ?? form.value.episodes_watched,
      total_episodes: form.value.total_episodes || detail.total_episodes || 0
    }
    const res: any = await $fetch(useApiUrl('/api/me/library'), {
      method: 'POST',
      headers: { Authorization: `Bearer ${authStore.token}` },
      body: payload
    })
    if (res.data) {
      entry.value = res.data
      emit('saved', res.data)
      emit('toast', form.value.favorite ? 'Added to favorites.' : `Added to watchlist: ${payload.title}`)
    }
  } catch (err: any) {
    emit('toast', err?.data?.error || 'Failed to save to watchlist.')
  } finally {
    isSaving.value = false
  }
}

const { getMyCollections, createCollection, addToCollection, removeFromCollection } = useApi()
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
  try {
    const detailRes: any = await $fetch(useApiUrl('/api/detail'), { params: { id: tmdbId.value, type: mediaType.value } })
    if (detailRes.data) {
      detailedInfo.value = detailRes.data
      activeItem.value = { ...activeItem.value, ...detailRes.data }
      form.value.total_episodes = detailRes.data.total_episodes || 0
    }
    if (authStore.isAuth) {
      const check: any = await $fetch(useApiUrl(`/api/me/library/check/${tmdbId.value}`), {
        params: { type: mediaType.value },
        headers: { Authorization: `Bearer ${authStore.token}` }
      }).catch(() => null)
      if (check?.in_watchlist && check.data) {
        const d = check.data
        entry.value = d
        form.value = { ...form.value, status: d.status, rating: d.rating || 0, favorite: !!d.favorite, notes: d.notes || '', season_watched: d.season_watched || 1, episodes_watched: d.episodes_watched || 0 }
        selectedSeason.value = d.season_watched || 1
      }
    }
    if (isTv.value) await fetchSeasonEpisodes(selectedSeason.value)
  } finally {
    isFetchingDetail.value = false
  }
})
</script>

<style scoped>
.quick-add-bar {
  padding: 14px;
  border-radius: 10px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.quick-action-icon-row {
  display: flex;
  gap: 10px;
  width: 100%;
}

.icon-action-btn {
  flex: 1;
  height: 42px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-weight: 700;
  font-size: 0.85rem;
  cursor: pointer;
  transition: background 0.2s, border-color 0.2s, color 0.2s;
  padding: 0 14px;
  border: 1px solid var(--border-subtle);
}

.icon-action-btn.btn-primary-action {
  background: rgba(244, 239, 230, 0.06);
  color: var(--text-primary);
  border-color: var(--border-medium);
}

.icon-action-btn.btn-primary-action:hover {
  background: rgba(244, 239, 230, 0.12);
}

.icon-action-btn.btn-primary-action.in-watchlist {
  background: var(--accent);
  color: var(--accent-ink);
  border-color: var(--accent);
}

.icon-action-btn.btn-primary-action.in-watchlist:hover {
  background: var(--accent-hover);
}

.icon-action-btn.btn-secondary {
  background: rgba(244, 239, 230, 0.05);
  color: var(--text-secondary);
}

.icon-action-btn.btn-secondary:hover {
  background: rgba(244, 239, 230, 0.1);
  color: var(--text-primary);
}

.icon-action-btn.btn-secondary.active {
  background: var(--accent-subtle);
  border-color: var(--accent);
  color: var(--accent);
}

.action-svg {
  width: 20px;
  height: 20px;
}

.rating-input-row {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--border-subtle);
}

.collection-picker {
  margin-top: 12px;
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
</style>
