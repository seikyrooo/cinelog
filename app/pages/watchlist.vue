<template>
  <div class="library-page">
    <div v-if="toastMessage" class="toast-notification animate-fade-in" role="status" aria-live="polite">
      <svg class="toast-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
        <polyline points="22 4 12 14.01 9 11.01"></polyline>
      </svg>
      <span>{{ toastMessage }}</span>
    </div>

    <div class="mode-switcher surface" role="tablist" aria-label="Library">
      <button
        v-for="t in tabs"
        :key="t.value"
        role="tab"
        :aria-selected="tab === t.value"
        :class="['mode-tab', { active: tab === t.value }]"
        @click="tab = t.value"
      >
        {{ t.label }}
        <span v-if="t.value === 'upcoming' && upcomingCount" class="count">{{ upcomingCount }}</span>
      </button>
    </div>

    <div v-if="(tab === 'tv' || tab === 'movie') && ofType.length" class="list-tools">
      <input
        v-model="filterText"
        type="search"
        class="list-filter"
        :placeholder="tab === 'tv' ? 'Filter shows by title' : 'Filter movies by title'"
        aria-label="Filter by title"
      />
      <label class="list-sort">
        <span>Sort</span>
        <select v-model="sortBy">
          <option value="recent">Last watched</option>
          <option value="added">Recently added</option>
          <option value="title">Title</option>
          <option value="rating">Your rating</option>
        </select>
      </label>
    </div>

    <div v-if="isLoading" class="state">Loading your library…</div>

    <template v-else-if="tab === 'tv' || tab === 'movie'">
      <div v-if="sections.length" class="list-chips" role="tablist" aria-label="Status">
        <button
          v-for="section in sections"
          :key="section.key"
          role="tab"
          :aria-selected="current?.key === section.key"
          :class="['list-chip', { active: current?.key === section.key }]"
          @click="list = section.key"
        >
          {{ section.title }} <span>{{ section.items.length }}</span>
        </button>
      </div>

      <template v-if="current">
        <p v-if="current.hint" class="section-hint">{{ current.hint }}</p>
        <div v-if="tab === 'tv'" class="show-stack">
          <ShowCard
            v-for="entry in current.items"
            :key="entry.id"
            :entry="entry"
            :next="nextEpisode.next(entry)"
            :checkable="current.key !== 'finished'"
            :swipeable="current.key === 'next'"
            @open="openDetail(entry)"
            @watched="markNextEpisode(entry)"
          />
        </div>
        <div v-else class="poster-grid">
          <PosterCard
            v-for="entry in current.items"
            :key="entry.id"
            :item="asTitle(entry)"
            :entry="current.key === 'paused' ? entry : null"
            @open="openDetail(entry)"
          >
            <template #meta>
              {{ formatYear(entry.movie?.release_date) }}<template v-if="entry.rating"> · ★ {{ entry.rating }} yours</template>
            </template>
            <div v-if="current.key === 'done'" class="rewatch-row">
              <span>{{ entry.rewatch_count ? `Seen ${entry.rewatch_count + 1}×` : 'Seen once' }}</span>
              <button :aria-label="`Log a rewatch of ${entry.movie?.title} today`" @click.stop="logRewatch(entry)">+ Rewatch</button>
            </div>
          </PosterCard>
        </div>
        <p v-if="!current.items.length" class="state">
          <template v-if="filterText">Nothing here matches "{{ filterText }}".</template>
          <template v-else>{{ current.empty }}</template>
        </p>
      </template>

      <div v-if="!ofType.length" class="state">
        {{ tab === 'tv' ? 'No shows yet. Add one from Explore and its next episode shows up here.' : 'No movies yet.' }}
        <NuxtLink to="/" class="btn-primary">{{ tab === 'tv' ? 'Browse shows' : 'Browse movies' }}</NuxtLink>
      </div>
    </template>

    <UpcomingList v-else-if="tab === 'upcoming'" :entries="watchlist" :syncing="isSyncing" @open="openDetail" @sync="syncAirDates" />

    <DiaryView v-else @open="detailItem = $event" />

    <TitleDetail
      v-if="detailItem"
      :key="`${detailItem.media_type}-${detailItem.id}`"
      :item="detailItem"
      @open="detailItem = $event"
      @close="detailItem = null"
      @saved="onSaved"
      @removed="onRemoved"
      @toast="showToast"
    />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

useHead({ title: 'Watchlist · Cinelog' })

const authStore = useAuthStore()
const api = useApi()
const nextEpisode = useNextEpisode()
const { formatYear } = useFormatters()

type Tab = 'tv' | 'movie' | 'upcoming' | 'diary'
const tabs: { value: Tab; label: string }[] = [
  { value: 'tv', label: 'Shows' },
  { value: 'movie', label: 'Movies' },
  { value: 'upcoming', label: 'Coming up' },
  { value: 'diary', label: 'Diary' }
]

// The open tab lives in the URL (?tab=diary) so it can be linked and survives a reload.
const route = useRoute()
const router = useRouter()
const tab = computed<Tab>({
  get: () => (tabs.some((t) => t.value === route.query.tab) ? route.query.tab as Tab : 'tv'),
  set: (value) => router.replace({ query: value === 'tv' ? {} : { tab: value } })
})
const watchlist = ref<any[]>([])
const isLoading = ref(true)
const isSyncing = ref(false)
const detailItem = ref<any>(null)
const toastMessage = ref('')
const filterText = ref('')
const sortBy = ref<'recent' | 'added' | 'title' | 'rating'>('recent')

let toastTimer: ReturnType<typeof setTimeout> | undefined
const showToast = (message: string) => {
  toastMessage.value = message
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toastMessage.value = '' }, 3500)
}

const sortKeys: Record<typeof sortBy.value, (a: any, b: any) => number> = {
  recent: (a, b) => (b.last_watched_at || b.updated_at || '').localeCompare(a.last_watched_at || a.updated_at || ''),
  added: (a, b) => (b.created_at || '').localeCompare(a.created_at || ''),
  title: (a, b) => (a.movie?.title || '').localeCompare(b.movie?.title || ''),
  rating: (a, b) => (b.rating || 0) - (a.rating || 0)
}

const ofType = computed(() => watchlist.value.filter((e) => e.movie?.media_type === tab.value))

// Every section goes through the same title filter and sort order.
const shown = computed(() => {
  const q = filterText.value.trim().toLowerCase()
  const items = q ? ofType.value.filter((e) => (e.movie?.title || '').toLowerCase().includes(q)) : ofType.value
  return [...items].sort(sortKeys[sortBy.value])
})

const paused = (e: any) => e.status === 'on_hold' || e.status === 'dropped'

type Section = { key: string; title: string; hint?: string; empty: string; items: any[] }

// Each tab splits its titles by status; one list shows at a time, picked with
// the chips and kept in the URL (?list=done).
const sections = computed<Section[]>(() => {
  if (!ofType.value.length) return []
  const items = shown.value
  if (tab.value === 'tv') {
    return [
      { key: 'next', title: 'Watch next', hint: 'Tick the episode or swipe a card right when you have seen it.', empty: 'Nothing in progress. Start a show from Want to watch or Explore.', items: items.filter((e) => !nextEpisode.isFinished(e) && !paused(e)) },
      { key: 'done', title: 'Finished', empty: 'No finished shows yet.', items: items.filter((e) => nextEpisode.isFinished(e)) },
      { key: 'paused', title: 'On hold or dropped', empty: 'Nothing on hold.', items: items.filter((e) => !nextEpisode.isFinished(e) && paused(e)) }
    ]
  }
  return [
    { key: 'next', title: 'Want to watch', empty: 'Nothing queued. Save movies from Explore.', items: items.filter((e) => !e.status || e.status === 'plan_to_watch' || e.status === 'watching') },
    { key: 'done', title: 'Watched', empty: 'No watched movies yet.', items: items.filter((e) => e.status === 'completed') },
    { key: 'paused', title: 'On hold or dropped', empty: 'Nothing on hold.', items: items.filter(paused) }
  ]
})

const list = computed({
  get: () => (route.query.list as string) || 'next',
  set: (value) => router.replace({ query: { ...route.query, list: value === 'next' ? undefined : value } })
})
const current = computed(() => sections.value.find((s) => s.key === list.value) || sections.value[0])

const upcomingCount = computed(() => {
  const now = new Date().toISOString().slice(0, 10)
  return watchlist.value.filter((e) => {
    const m = e.movie || {}
    return (m.media_type === 'tv' && m.next_air_date >= now && e.status !== 'dropped') ||
      (m.media_type === 'movie' && m.release_date > now && e.status !== 'completed')
  }).length
})

// The detail works with TMDB titles, so a library entry is opened as its title.
const asTitle = (entry: any) => ({ ...entry.movie, id: entry.movie?.tmdb_id })
const openDetail = (entry: any) => { detailItem.value = asTitle(entry) }

const fetchLibrary = async () => {
  try {
    const res = await api.getLibrary()
    watchlist.value = res.data || []
    nextEpisode.load(watchlist.value)
  } catch {
    showToast('Could not load your library.')
  } finally {
    isLoading.value = false
  }
}

const onSaved = (entry: any) => {
  const i = watchlist.value.findIndex((e) => e.id === entry.id)
  if (i >= 0) watchlist.value[i] = entry
  else watchlist.value.unshift(entry)
  if (entry.movie?.media_type === 'tv') nextEpisode.load([entry])
}

const onRemoved = (title: { id: number; media_type: string }) => {
  watchlist.value = watchlist.value.filter((e) => !(e.movie?.tmdb_id === title.id && e.movie?.media_type === title.media_type))
}

const markNextEpisode = async (entry: any) => {
  const code = nextEpisode.next(entry).code
  try {
    const res = await api.incrementLibraryProgress(entry.id)
    onSaved(res.data)
    showToast(res.data.status === 'completed' ? `Finished ${entry.movie?.title}` : `Watched ${code} of ${entry.movie?.title}`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save the episode.')
  }
}

const logRewatch = async (entry: any) => {
  try {
    await api.addRewatch(entry.id)
    entry.rewatch_count = (entry.rewatch_count || 0) + 1
    showToast(`Rewatch of ${entry.movie?.title} logged for today. Change the date in its details.`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not log the rewatch.')
  }
}

const syncAirDates = async () => {
  isSyncing.value = true
  try {
    const res = await api.syncRadar()
    showToast(res.message || 'Air dates checked.')
    await fetchLibrary()
  } catch {
    showToast('Could not check air dates. Try again.')
  } finally {
    isSyncing.value = false
  }
}

onMounted(() => {
  authStore.initAuth()
  if (!authStore.isAuth) {
    navigateTo('/login')
    return
  }
  fetchLibrary()
})
</script>

<style scoped>
.library-page {
  display: flex;
  flex-direction: column;
  gap: 18px;
  max-width: 900px;
  margin: 0 auto;
  padding-bottom: 40px;
}

.toast-notification {
  position: fixed;
  top: 80px;
  right: 24px;
  z-index: 10000;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 20px;
  border-radius: 8px;
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 0.88rem;
  font-weight: 700;
}

.toast-icon {
  width: 18px;
  height: 18px;
}

.mode-switcher {
  display: flex;
  gap: 6px;
  align-self: center;
  width: 100%;
  max-width: 480px;
  padding: 4px;
  border-radius: 10px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.mode-tab {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 9px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.mode-tab.active {
  background: var(--accent);
  color: var(--accent-ink);
}

.count {
  min-width: 20px;
  padding: 1px 6px;
  border-radius: 10px;
  background: var(--accent-ink);
  color: var(--accent);
  font-size: 0.7rem;
}

.mode-tab:not(.active) .count {
  background: var(--accent);
  color: var(--accent-ink);
}

.list-tools {
  display: flex;
  align-items: center;
  gap: 10px;
}

.list-filter {
  flex: 1;
  min-width: 0;
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.88rem;
}

.list-filter:focus,
.list-sort select:focus {
  outline: none;
  border-color: var(--accent);
}

.list-sort {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-muted);
  font-size: 0.8rem;
}

.list-sort select {
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.85rem;
}

.list-chips {
  display: flex;
  gap: 8px;
  overflow-x: auto;
  scrollbar-width: none;
}

.list-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid var(--border-medium);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.82rem;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
}

.list-chip span {
  color: var(--text-muted);
  font-weight: 600;
}

.list-chip.active {
  border-color: var(--text-primary);
  background: var(--text-primary);
  color: var(--bg-primary);
}

.list-chip.active span {
  color: inherit;
  opacity: 0.7;
}

.section-hint {
  margin-top: -4px;
  color: var(--text-muted);
  font-size: 0.8rem;
}

.show-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.poster-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 14px;
}

.state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  padding: 48px 0;
  color: var(--text-secondary);
  text-align: center;
}

@media (max-width: 600px) {
  .mode-tab {
    padding: 8px 4px;
    font-size: 0.8rem;
  }

  .toast-notification {
    top: auto;
    left: 16px;
    right: 16px;
    bottom: 20px;
  }

  .poster-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}

.rewatch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 0 10px 10px;
  color: var(--text-muted);
  font-size: 0.72rem;
}

.rewatch-row button {
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid var(--border-medium);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
}

.rewatch-row button:hover {
  border-color: var(--accent);
  color: var(--accent);
}
</style>
