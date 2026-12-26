<template>
  <div class="explore-page">
    <SpotlightHero
      v-if="featuredShow && !isSearchMode"
      :item="featuredShow"
      :entry="library.statusOf(featuredShow)"
      @open="openSaveModal"
      @add="quickAddToWatchlist"
    />
    <div v-else-if="shelvesLoading && !isSearchMode" class="sk spotlight-placeholder" aria-hidden="true"></div>

    <ContinueWatching
      v-if="authStore.isAuth && !isSearchMode && upNext.length"
      :entries="upNext"
      :coming-up="airingSoon.length"
      :marking-id="markingId"
      @open="openSaveModal"
      @mark="markNextEpisode"
    />

    <section class="search-section" aria-labelledby="search-heading">
      <div class="search-bar-wrapper">
        <div class="search-box glass" role="search" aria-label="Search movies and TV shows">
          <div class="search-input-field">
            <svg class="search-leading-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              ref="searchInputRef"
              v-model="searchQuery"
              @keyup.enter="handleSearch"
              type="text"
              enterkeyhint="search"
              placeholder="Search movies, TV shows, anime…"
              class="search-input"
              aria-label="Search movies and TV shows"
              aria-keyshortcuts="/"
            />
            <kbd v-if="!searchQuery" class="search-kbd" aria-hidden="true">/</kbd>
            <button 
              v-if="searchQuery" 
              @click="clearSearch" 
              class="search-clear-inline" 
              title="Clear search text"
              aria-label="Clear search text"
            >
              ✕
            </button>
          </div>

          <div class="search-controls">
            <div v-lens class="filter-type">
              <button 
                v-for="t in mediaTypes" 
                :key="t.value"
                @click="selectedType = t.value; if (searchQuery.trim()) handleSearch();"
                :class="['type-btn', { active: selectedType === t.value }]"
                :aria-pressed="selectedType === t.value"
              >
                {{ t.label }}
              </button>
            </div>

            <button @click="handleSearch" class="btn-primary search-action-btn">
              <svg class="icon-inline" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="11" cy="11" r="8"></circle>
                <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
              </svg>
              <span>Search</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <div v-if="isSearching" class="loading-state">
      <div class="spinner"></div>
      <p>Searching…</p>
    </div>

    <section v-else-if="isSearchMode" class="results-section" aria-labelledby="results-title">
      <div class="results-header">
        <div>
          <h2 v-if="searchFailed" id="results-title">Search for "{{ searchedFor }}"</h2>
          <h2 v-else id="results-title">{{ searchResults.length }} {{ searchResults.length === 1 ? 'result' : 'results' }} for "{{ searchedFor }}"</h2>
          <p class="results-sub">Open a title for its overview, cast and episodes.</p>
        </div>
        <div class="results-actions">
          <label class="results-sort">
            <span>Order</span>
            <select v-model="searchSort" @change="handleSearch">
              <option value="relevant">Best match</option>
              <option value="popular">Most popular</option>
              <option value="newest">Newest</option>
            </select>
          </label>
          <button @click="clearSearch" class="btn-secondary text-sm">
            <span>Clear search</span>
          </button>
        </div>
      </div>

      <LoadFailed v-if="searchFailed" title="The search did not go through" @retry="handleSearch" />

      <div v-else-if="searchResults.length === 0" class="empty-state surface" role="status">
        <h2>No results</h2>
        <p>Nothing matches "{{ searchedFor }}".</p>
        <button @click="clearSearch" class="btn-primary" style="margin-top: 14px;">Back</button>
      </div>

      <div v-else class="media-grid">
        <SearchResultCard
          v-for="item in searchResults"
          :key="`${item.media_type}-${item.id}`"
          :item="item"
          :entry="library.statusOf(item)"
          @open="openSaveModal"
          @add="quickAddToWatchlist"
          @favorite="quickToggleFavorite"
        />
      </div>
    </section>

    <div v-else class="discovery-container">
      
      <LoadFailed v-if="feedsState === 'failed'" title="Could not load titles from TMDB" @retry="loadDiscoveryFeeds" />

      <TitleShelf
        v-if="shelvesLoading || trendingList.length"
        id="shelf-trending"
        title="Trending now"
        subtitle="Movies and shows getting the most attention on TMDB this week"
        :loading="shelvesLoading"
        :items="unsaved(trendingList)"
        :status-of="library.statusOf"
        :quick-add="authStore.isAuth"
        @open="openSaveModal"
        @add="quickAddToWatchlist"
      />

      <TitleShelf
        v-if="recommendations.length"
        id="shelf-for-you"
        title="For you"
        :subtitle="`Because you liked ${listNames(recommendationSeeds)}`"
      >
        <PosterCard
          v-for="item in recommendations"
          :key="`${item.media_type}-${item.id}`"
          :item="item"
          :entry="library.statusOf(item)"
          :quick-add="authStore.isAuth"
          class="shelf-item"
          @open="openSaveModal"
          @add="quickAddToWatchlist"
        >
          <template v-if="item.because?.length" #meta>Like {{ item.because[0] }}</template>
          <button class="dismiss-btn" :aria-label="`Not interested in ${item.title || item.name}`" @click.stop="dismissRecommendation(item)">
            Not interested
          </button>
        </PosterCard>
      </TitleShelf>

      <TitleShelf
        v-if="shelvesLoading || popularMovies.length"
        id="shelf-movies"
        title="Popular movies"
        subtitle="Most popular on TMDB right now"
        :loading="shelvesLoading"
        :items="unsaved(popularMovies)"
        :status-of="library.statusOf"
        :quick-add="authStore.isAuth"
        @open="openSaveModal"
        @add="quickAddToWatchlist"
      />

      <TitleShelf
        v-if="shelvesLoading || popularShows.length"
        id="shelf-tv"
        title="Popular series"
        subtitle="Most popular shows on TMDB right now"
        :loading="shelvesLoading"
        :items="unsaved(popularShows)"
        :status-of="library.statusOf"
        :quick-add="authStore.isAuth"
        @open="openSaveModal"
        @add="quickAddToWatchlist"
      />

      <TitleShelf
        v-if="universes.length"
        id="shelf-universes"
        title="Universes"
        subtitle="Film series and studios, every title in release order"
        wide
      >
        <UniverseCard v-for="u in universes" :key="u.slug" :universe="u" />
      </TitleShelf>

      <TitleShelf
        v-if="shelvesLoading || topRatedList.length"
        id="shelf-toprated"
        title="Top rated"
        subtitle="Highest TMDB user scores"
        :loading="shelvesLoading"
        :items="unsaved(topRatedList)"
        :status-of="library.statusOf"
        :quick-add="authStore.isAuth"
        @open="openSaveModal"
        @add="quickAddToWatchlist"
      />

    </div>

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
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useAuthStore } from '~/stores/auth'

const { showToast } = useToast()

const authStore = useAuthStore()

const searchQuery = ref('')
const selectedType = ref('all')
const isSearching = ref(false)
const isSearchMode = ref(false)
const searchResults = ref<any[]>([])
const searchSort = ref<'relevant' | 'popular' | 'newest'>('relevant')
const searchedFor = ref('')
const searchFailed = ref(false)

const trendingList = ref<any[]>([])
const popularMovies = ref<any[]>([])
const popularShows = ref<any[]>([])
const topRatedList = ref<any[]>([])
const feedsState = ref<'loading' | 'ready' | 'failed'>('loading')
// Titles already in the library when the page loaded stay out of the shelves
// and the spotlight; ones saved during this visit stay, showing their status.
const savedAtLoad = ref(new Set<string>())
const libraryReady = ref(false)
const unsaved = (items: any[]) => items.filter((i) => !savedAtLoad.value.has(`${i.media_type}:${i.id}`))
// Placeholders hold the spotlight and the shelves until both the titles and
// the library are in, so nothing shows only to be swapped out a moment later.
const shelvesLoading = computed(() => feedsState.value !== 'failed' && (feedsState.value === 'loading' || !libraryReady.value))
const featuredShow = computed(() => {
  if (shelvesLoading.value) return null
  const pool = unsaved(trendingList.value)
  return pool.find((item: any) => item.backdrop_path) || pool[0] || null
})

// The spotlight's backdrop also lights the page behind the glass header.
const setAmbient = useAmbient()
watchEffect(() => {
  const path = featuredShow.value?.backdrop_path
  setAmbient(path && !isSearchMode.value ? `https://image.tmdb.org/t/p/w300${path}` : '')
})

const mediaTypes = [
  { label: 'All', value: 'all' },
  { label: 'Movies', value: 'movie' },
  { label: 'Series', value: 'tv' }
]

const detailItem = useTitleDialog()

const api = useApi()
const library = useLibraryStatus()
const signIn = useSignIn()
const userLibrary = computed(() => Object.values(library.entries.value))
const markingId = ref<number | null>(null)

const entryTotal = (entry: any) => entry.total_episodes || entry.movie?.total_episodes || 0

// Series in progress, most recently watched first.
const upNext = computed(() => userLibrary.value
  .filter(e => e.status === 'watching' && e.movie?.media_type === 'tv')
  .filter(e => !entryTotal(e) || (e.episodes_watched || 0) < entryTotal(e))
  .sort((a, b) => (b.last_watched_at || b.updated_at || '').localeCompare(a.last_watched_at || a.updated_at || ''))
  .slice(0, 6))

const todayKey = () => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

// Shows in the library with a known next air date from today on, soonest first.
const airingSoon = computed(() => {
  const today = todayKey()
  return userLibrary.value
    .filter(e => e.movie?.next_air_date && e.movie.next_air_date >= today && e.status !== 'dropped')
    .sort((a, b) => a.movie.next_air_date.localeCompare(b.movie.next_air_date))
})

const markNextEpisode = async (entry: any) => {
  markingId.value = entry.id
  try {
    const res = await api.incrementLibraryProgress(entry.id)
    const updated = res?.data
    library.remember({ ...entry, ...updated, movie: updated?.movie?.id ? updated.movie : entry.movie })
    showToast(`${entry.movie?.title}: episode ${(entry.episodes_watched || 0) + 1} watched.`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not update progress.')
  } finally {
    markingId.value = null
  }
}

// "/" jumps to the search box, unless the visitor is already typing somewhere.
const searchInputRef = ref<HTMLInputElement | null>(null)
const focusSearch = (e: KeyboardEvent) => {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey) return
  const el = e.target as HTMLElement
  if (el.closest('input, textarea, select, [contenteditable="true"]') || document.querySelector('[role="dialog"]')) return
  e.preventDefault()
  searchInputRef.value?.focus()
}
onBeforeUnmount(() => window.removeEventListener('keydown', focusSearch))

onMounted(async () => {
  if (import.meta.client) {
    authStore.initAuth()
  }
  window.addEventListener('keydown', focusSearch)
  await Promise.all([
    loadDiscoveryFeeds(),
    loadLibrary(),
    loadRecommendations(),
    loadUniverses()
  ])
})

const recommendations = ref<any[]>([])
const recommendationSeeds = ref<string[]>([])
const universes = ref<any[]>([])

const loadRecommendations = async () => {
  if (!authStore.token) {
    recommendations.value = []
    return
  }
  const res = await api.getRecommendations().catch(() => null)
  recommendations.value = res?.data || []
  recommendationSeeds.value = res?.seeds || []
}

// The card leaves at once; undo, or a failed save, puts it back where it was.
const dismissRecommendation = async (item: any) => {
  const at = recommendations.value.indexOf(item)
  const putBack = () => {
    if (!recommendations.value.includes(item)) recommendations.value.splice(Math.max(at, 0), 0, item)
  }
  recommendations.value = recommendations.value.filter((r) => r !== item)
  const name = item.title || item.name
  try {
    await api.dismissRecommendation(item)
    showToast(`${name} won't be suggested again.`, async () => {
      putBack()
      await api.undoDismissRecommendation(item).catch(() => {
        recommendations.value = recommendations.value.filter((r) => r !== item)
        showToast(`Could not bring back ${name}. Try again.`)
      })
    })
  } catch {
    putBack()
    showToast('Could not save that. Try again.')
  }
}

const loadUniverses = async () => {
  const res: any = await $fetch(useApiUrl('/api/universes')).catch(() => null)
  universes.value = res?.data || []
}

// "A", "A and B", "A, B and C"
const listNames = (names: string[]) => {
  if (names.length <= 1) return names[0] || ''
  return `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`
}

watch(() => authStore.token, () => {
  loadRecommendations()
  loadLibrary()
})

const loadLibrary = async () => {
  const markSaved = () => {
    savedAtLoad.value = new Set(userLibrary.value.map((e: any) => `${e.movie?.media_type}:${e.movie?.tmdb_id}`))
  }
  // What another page already loaded hides saved titles at once; the fresh copy follows.
  if (userLibrary.value.length) {
    markSaved()
    libraryReady.value = true
  }
  await library.load()
  markSaved()
  libraryReady.value = true
}

const quickAddToWatchlist = async (item: any) => {
  if (!authStore.isAuth) {
    showToast('Sign in to save titles.')
    signIn()
    return
  }
  if (library.statusOf(item)) {
    openSaveModal(item)
    return
  }
  try {
    const entry = await library.quickSave(item)
    showToast(`Saved to Want to watch: ${item.title || item.name}`, async () => {
      try {
        await api.deleteLibraryItem(entry.id)
        library.forget({ id: Number(item.id), media_type: item.media_type || 'movie' })
      } catch {
        showToast(`Could not undo. ${item.title || item.name} is still in Want to watch.`)
      }
    })
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save it.')
  }
}

const quickToggleFavorite = async (item: any) => {
  if (!authStore.isAuth) {
    showToast('Sign in to keep favorites.')
    signIn()
    return
  }
  const existing = library.statusOf(item)
  const title = item.title || item.name
  try {
    if (existing) {
      await api.updateLibraryItem(existing.id, { favorite: !existing.favorite })
      library.remember({ ...existing, favorite: !existing.favorite })
      showToast(existing.favorite ? `Removed ${title} from favorites.` : `Added ${title} to favorites.`)
    } else {
      // A favorite has been seen: a movie counts as watched, a series as being watched.
      await library.quickSave(item, { status: item.media_type === 'tv' ? 'watching' : 'completed', favorite: true })
      showToast(`Added ${title} to favorites.`)
    }
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not update favorites.')
  }
}

// The four TMDB shelves load together. The API answers with an empty list
// when TMDB does not respond, so a shelf with nothing in it stays out, and
// when all four come back empty the page says so instead of showing nothing.
const loadDiscoveryFeeds = async () => {
  feedsState.value = 'loading'
  const titles = (path: string, params: Record<string, string>) =>
    $fetch<any>(useApiUrl(path), { params }).then((res) => res?.data || [], () => [])
  const [trending, movies, shows, topRated] = await Promise.all([
    titles('/api/trending', { type: 'all', time: 'week' }),
    titles('/api/discover', { type: 'movie', sort: 'popularity.desc' }),
    titles('/api/discover', { type: 'tv', sort: 'popularity.desc' }),
    titles('/api/discover', { type: 'movie', sort: 'vote_average.desc' })
  ])
  trendingList.value = trending
  popularMovies.value = movies
  popularShows.value = shows
  topRatedList.value = topRated
  feedsState.value = [trending, movies, shows, topRated].some((list) => list.length) ? 'ready' : 'failed'
}

// The search lives in the address (?q=…&type=…&sort=…), so a reload, a shared
// link or Back from a person page comes back to the same results. Only the
// newest request may fill the results.
const route = useRoute()
const router = useRouter()
let searchRun = 0
let requested = ''
const searchKey = (q: string, type: string, sort: string) => `${q}|${type}|${sort}`

const handleSearch = async () => {
  const query = searchQuery.value.trim()
  if (!query) {
    clearSearch()
    return
  }

  const run = ++searchRun
  isSearching.value = true
  isSearchMode.value = true
  searchFailed.value = false
  requested = searchKey(query, selectedType.value, searchSort.value)
  router.replace({
    query: {
      q: query,
      type: selectedType.value === 'all' ? undefined : selectedType.value,
      sort: searchSort.value === 'relevant' ? undefined : searchSort.value
    }
  })

  try {
    const res: any = await $fetch(useApiUrl('/api/search'), {
      params: { q: query, type: selectedType.value, sort: searchSort.value }
    })
    if (run !== searchRun) return
    searchResults.value = res.data || []
  } catch {
    if (run !== searchRun) return
    searchResults.value = []
    searchFailed.value = true
  } finally {
    if (run === searchRun) {
      searchedFor.value = query
      isSearching.value = false
    }
  }
}

const clearSearch = () => {
  searchRun++
  requested = ''
  searchQuery.value = ''
  searchedFor.value = ''
  searchFailed.value = false
  isSearching.value = false
  isSearchMode.value = false
  searchResults.value = []
  if (route.query.q) router.replace({ query: {} })
}

// Follows the address when it changes from outside: a reload, Back, or the
// Explore link, which drops the query.
watch(() => [route.query.q, route.query.type, route.query.sort], ([q, type, sort]) => {
  const text = typeof q === 'string' ? q.trim() : ''
  if (!text) {
    if (isSearchMode.value) clearSearch()
    return
  }
  const t = mediaTypes.some((m) => m.value === type) ? String(type) : 'all'
  const o = ['popular', 'newest'].includes(String(sort)) ? (sort as 'popular' | 'newest') : 'relevant'
  if (searchKey(text, t, o) === requested) return
  searchQuery.value = text
  selectedType.value = t
  searchSort.value = o
  handleSearch()
}, { immediate: true })



const openSaveModal = (item: any) => {
  detailItem.value = { ...item }
}
</script>

<style scoped>
.explore-page {
  display: flex;
  flex-direction: column;
  gap: 36px;
}

/* Same footprint as the spotlight, so the page does not jump when it arrives. */
.spotlight-placeholder {
  min-height: 460px;
  border-radius: 22px;
}

@media (max-width: 768px) {
  .spotlight-placeholder {
    min-height: 380px;
  }
}

.icon-inline {
  width: 16px;
  height: 16px;
}

/* Spotlight */
/* Search bar */
.search-section {
  margin-bottom: 36px;
}

.search-bar-wrapper {
  max-width: 840px;
  margin: 0 auto;
  width: 100%;
}

.search-box {
  display: flex;
  align-items: center;
  padding: 6px 6px 6px 18px;
  gap: 12px;
  border-radius: var(--radius-control);
  transition: box-shadow 0.3s var(--ease-out);
}

.search-box:hover {
  transform: none;
}

.search-box:focus-within {
  box-shadow: var(--glass-rim), 0 0 0 2px var(--accent), var(--glass-drop);
}

.search-input-field {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

.search-leading-icon {
  width: 18px;
  height: 18px;
  color: var(--text-muted);
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  min-width: 0;
  background: transparent;
  border: none;
  color: #ffffff;
  font-size: 0.95rem;
  padding: 10px 0;
  outline: none;
  font-family: inherit;
}

.search-input::placeholder {
  color: var(--text-muted);
}

.search-kbd {
  display: none;
  padding: 1px 7px;
  border-radius: 6px;
  box-shadow: inset 0 0 0 1px var(--border-subtle);
  color: var(--text-muted);
  font-family: inherit;
  font-size: 0.78rem;
  font-weight: 700;
}

/* The shortcut hint only where there is a keyboard to press it on. */
@media (hover: hover) and (pointer: fine) {
  .search-input:not(:focus) + .search-kbd {
    display: inline-block;
  }
}

.search-clear-inline {
  background: transparent;
  border: none;
  color: var(--text-muted);
  font-size: 0.85rem;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.search-clear-inline:hover {
  color: #ffffff;
  background: rgba(255, 255, 255, 0.1);
}

.search-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.filter-type {
  display: flex;
  gap: 2px;
  background: rgba(0, 0, 0, 0.25);
  padding: 3px;
  border-radius: var(--radius-control);
  --lens-inset: 3px;
}

.type-btn {
  background: transparent;
  border: none;
  color: var(--text-secondary);
  padding: 7px 14px;
  border-radius: var(--radius-control);
  font-weight: 600;
  font-size: 0.8rem;
  cursor: pointer;
  transition: color 0.2s ease;
  white-space: nowrap;
}

.type-btn.active {
  color: var(--text-primary);
  font-weight: 700;
}

.search-action-btn {
  padding: 9px 18px;
  border-radius: 25px;
  font-size: 0.88rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

/* Shelves */
.discovery-container {
  display: flex;
  flex-direction: column;
  gap: 40px;
}

/* Search results */
.results-section {
  display: grid;
  gap: 20px;
}

.results-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.results-header h2 {
  font-size: 1.4rem;
  font-weight: 800;
  color: #ffffff;
}

.results-sub {
  color: var(--text-muted);
  font-size: 0.86rem;
  margin-top: 2px;
}

.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 20px;
}

/* The title button's hit area covers the card; the quick actions sit above it. */

.empty-state {
  max-width: 500px;
  margin: 32px auto;
  padding: 32px;
  text-align: center;
  background: var(--bg-surface);
}

.empty-state h2 {
  font-size: 1.3rem;
  margin-bottom: 6px;
  color: #ffffff;
}

.empty-state p {
  color: var(--text-secondary);
  font-size: 0.88rem;
}

.loading-state {
  text-align: center;
  padding: 40px;
  color: var(--text-secondary);
}

.text-sm {
  font-size: 0.78rem;
  padding: 6px 12px;
}

/* Small screens */
@media (max-width: 768px) {
  .explore-page {
    gap: 20px;
  }

  .search-section {
    margin-bottom: 20px;
  }

  .search-box {
    flex-direction: column;
    border-radius: 16px;
    padding: 12px 14px;
    gap: 12px;
    background: rgba(20, 20, 26, 0.85);
  }

  .search-input-field {
    width: 100%;
    padding-bottom: 4px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  }

  .search-input {
    font-size: 0.95rem;
  }

  .search-controls {
    width: 100%;
    justify-content: space-between;
    gap: 8px;
  }

  .filter-type {
    flex: 1;
    justify-content: space-between;
  }

  .type-btn {
    flex: 1;
    text-align: center;
    padding: 7px 6px;
    font-size: 0.76rem;
  }

  .search-action-btn {
    padding: 8px 16px;
    font-size: 0.82rem;
  }

  .results-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .media-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
}

/* Up next (signed in) */
.dismiss-btn {
  margin: 0 10px 10px;
  padding: 5px 0;
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font: inherit;
  font-size: 0.72rem;
  font-weight: 600;
  cursor: pointer;
}

.dismiss-btn:hover {
  border-color: var(--border-medium);
  color: var(--text-primary);
}

.results-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.results-sort {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-muted);
  font-size: 0.8rem;
}

.results-sort select {
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.85rem;
}
</style>
