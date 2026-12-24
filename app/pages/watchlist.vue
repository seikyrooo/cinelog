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

    <template v-else-if="tab === 'tv'">
      <section v-for="section in showSections" :key="section.title" class="section">
        <h2 :class="['section-title', { lead: section.lead }]">{{ section.title }}</h2>
        <p v-if="section.hint" class="section-hint">{{ section.hint }}</p>
        <div class="show-stack">
          <ShowCard
            v-for="entry in section.items"
            :key="entry.id"
            :entry="entry"
            :next="nextEpisode.next(entry)"
            :checkable="section.checkable"
            :swipeable="section.lead"
            @open="openDetail(entry)"
            @watched="markNextEpisode(entry)"
          />
        </div>
      </section>
      <div v-if="!showSections.length" class="state">
        <template v-if="filterText">No show matches "{{ filterText }}".</template>
        <template v-else>
          No shows yet. Add one from Explore and its next episode shows up here.
          <NuxtLink to="/" class="btn-primary">Browse shows</NuxtLink>
        </template>
      </div>
    </template>

    <template v-else-if="tab === 'movie'">
      <section v-for="section in movieSections" :key="section.title" class="section">
        <h2 :class="['section-title', { lead: section.lead }]">{{ section.title }}</h2>
        <div class="poster-grid">
          <PosterCard
            v-for="entry in section.items"
            :key="entry.id"
            :item="asTitle(entry)"
            :entry="section.showStatus ? entry : null"
            @open="openDetail(entry)"
          >
            <template #meta>
              {{ formatYear(entry.movie?.release_date) }}<template v-if="entry.rating"> · ★ {{ entry.rating }} yours</template>
            </template>
          </PosterCard>
        </div>
      </section>
      <div v-if="!movieSections.length" class="state">
        <template v-if="filterText">No movie matches "{{ filterText }}".</template>
        <template v-else>
          No movies yet.
          <NuxtLink to="/" class="btn-primary">Browse movies</NuxtLink>
        </template>
      </div>
    </template>

    <UpcomingList v-else-if="tab === 'upcoming'" :entries="watchlist" :syncing="isSyncing" @open="openDetail" @sync="syncAirDates" />

    <DiaryView v-else @open="detailItem = $event" />

    <TitleDetail
      v-if="detailItem"
      :item="detailItem"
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

const showSections = computed(() => [
  {
    title: 'Watch next',
    lead: true,
    checkable: true,
    hint: 'Tick the episode or swipe a card right when you have seen it.',
    items: shown.value.filter((e) => !nextEpisode.isFinished(e) && !paused(e))
  },
  { title: 'On hold or dropped', checkable: true, items: shown.value.filter((e) => !nextEpisode.isFinished(e) && paused(e)) },
  { title: 'Finished', items: shown.value.filter((e) => nextEpisode.isFinished(e)) }
].filter((s) => s.items.length))

const movieSections = computed(() => [
  { title: 'Want to watch', lead: true, items: shown.value.filter((e) => !e.status || e.status === 'plan_to_watch' || e.status === 'watching') },
  { title: 'On hold or dropped', showStatus: true, items: shown.value.filter(paused) },
  { title: 'Watched', items: shown.value.filter((e) => e.status === 'completed') }
].filter((s) => s.items.length))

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

.section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.section-title {
  align-self: flex-start;
  color: var(--text-secondary);
  font-family: var(--font-body);
  font-size: 0.75rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.section-title.lead {
  padding: 3px 10px;
  border-radius: 6px;
  background: var(--accent);
  color: var(--accent-ink);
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
    left: 16px;
    right: 16px;
    top: 70px;
  }

  .poster-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}
</style>
