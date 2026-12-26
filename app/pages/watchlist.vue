<template>
  <div class="library-page">
    <h1 class="visually-hidden">Library</h1>

    <div v-lens class="mode-switcher glass" role="tablist" aria-label="Library">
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
      <label class="list-filter glass">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" /></svg>
        <input
          v-model="filterText"
          type="search"
          placeholder="Filter by title"
          aria-label="Filter by title"
        />
      </label>
      <label class="list-sort glass">
        <span class="visually-hidden">Sort by</span>
        <select v-model="sortBy">
          <option value="recent">Last watched</option>
          <option value="added">Recently added</option>
          <option value="title">Title</option>
          <option value="rating">Your rating</option>
        </select>
      </label>
    </div>

    <div v-if="isLoading" class="state">Loading your library…</div>

    <LoadFailed v-else-if="loadFailed" title="Could not load your library" @retry="retryLibrary" />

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
        <h2 class="visually-hidden">{{ current.title }}</h2>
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

definePageMeta({ middleware: 'auth' })

const { showToast } = useToast()

useHead({ title: 'Library · Cinelog' })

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
const detailItem = useTitleDialog()
const filterText = ref('')
const sortBy = ref<'recent' | 'added' | 'title' | 'rating'>('recent')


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

// Episode names and stills are only drawn on the show cards in view.
watch(() => (tab.value === 'tv' ? current.value?.items : null), (items) => {
  if (items?.length) nextEpisode.load(items)
}, { immediate: true })

// The first title in the open list lights the page behind the glass.
const setAmbient = useAmbient()
watchEffect(() => {
  const lit = (tab.value === 'tv' || tab.value === 'movie') && current.value?.items.find((e: any) => e.movie?.backdrop_path)
  setAmbient(lit ? `https://image.tmdb.org/t/p/w300${lit.movie.backdrop_path}` : '')
})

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

const loadFailed = ref(false)
const fetchLibrary = async () => {
  try {
    const res = await api.getLibrary()
    watchlist.value = res.data || []
    loadFailed.value = false
  } catch {
    loadFailed.value = true
  } finally {
    isLoading.value = false
  }
}

const retryLibrary = () => {
  isLoading.value = true
  fetchLibrary()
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

.mode-switcher {
  display: flex;
  gap: 2px;
  align-self: center;
  width: 100%;
  max-width: 480px;
  padding: 4px;
  border-radius: var(--radius-control);
}

.mode-tab {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 9px;
  border: none;
  border-radius: var(--radius-control);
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
  color: var(--text-primary);
}

.count {
  min-width: 20px;
  padding: 1px 6px;
  border-radius: 10px;
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 0.7rem;
}

.list-tools {
  display: flex;
  align-items: center;
  gap: 10px;
}

.list-filter {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  border-radius: var(--radius-control);
  color: var(--text-muted);
}

.list-filter svg {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.list-filter input {
  flex: 1;
  min-width: 0;
  padding: 10px 0;
  border: none;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.88rem;
}

.list-filter input:focus,
.list-sort select:focus {
  outline: none;
  box-shadow: none !important;
}

.list-filter:focus-within,
.list-sort:focus-within {
  box-shadow: var(--glass-rim), 0 0 0 2px var(--accent), var(--glass-drop);
}

.list-sort {
  position: relative;
  flex-shrink: 0;
  border-radius: var(--radius-control);
}

/* A chevron drawn over the native arrow, which the appearance reset hides. */
.list-sort::before {
  content: '';
  position: absolute;
  top: 50%;
  right: 16px;
  width: 7px;
  height: 7px;
  border-right: 2px solid var(--text-secondary);
  border-bottom: 2px solid var(--text-secondary);
  transform: translateY(-70%) rotate(45deg);
  pointer-events: none;
}

.list-sort select {
  appearance: none;
  padding: 10px 38px 10px 16px;
  border: none;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.86rem;
  font-weight: 600;
  cursor: pointer;
}

.list-sort option {
  background: var(--bg-surface);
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
  padding: 7px 13px;
  border-radius: 999px;
  border: none;
  background: rgba(255, 255, 255, 0.05);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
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
