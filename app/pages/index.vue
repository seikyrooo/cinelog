<template>
  <div class="explore-page">
    <div v-if="toastMessage" class="toast-notification animate-fade-in" role="status" aria-live="polite">
      <svg class="toast-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
        <polyline points="22 4 12 14.01 9 11.01"></polyline>
      </svg>
      <span>{{ toastMessage }}</span>
      <button v-if="toastUndo" class="toast-undo" @click="runUndo">Undo</button>
    </div>


    <section 
      v-if="featuredShow && !isSearchMode" 
      class="featured-hero-banner" 
      :style="getBackdropStyle(featuredShow)" 
      aria-label="Spotlight"
    >
      <div class="featured-gradient-overlay">
        <div class="featured-content">
          <div class="featured-badges">
            <span class="badge-featured-pill">
              <svg class="icon-inline" viewBox="0 0 24 24" fill="currentColor">
                <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
              </svg>
              SPOTLIGHT
            </span>
            <span :class="['badge', featuredShow.media_type === 'tv' ? 'badge-tv' : 'badge-movie']">
              {{ featuredShow.media_type === 'tv' ? 'TV Series' : 'Movie' }}
            </span>
            <span class="hero-rating-badge" v-if="featuredShow.vote_average">
              <svg class="icon-star-gold" viewBox="0 0 24 24" fill="currentColor">
                <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
              </svg>
              {{ featuredShow.vote_average.toFixed(1) }} / 10 TMDB
            </span>
            <span class="hero-year-badge">
              {{ formatYear(featuredShow.release_date || featuredShow.first_air_date) }}
            </span>
          </div>

          <h1 class="featured-title">{{ featuredShow.title || featuredShow.name }}</h1>
          <p class="featured-overview">{{ truncateText(featuredShow.overview, 180) }}</p>

          <div class="featured-actions">
            <button @click="openSaveModal(featuredShow)" class="btn-primary btn-hero-play">
              <svg class="icon-inline" viewBox="0 0 24 24" fill="currentColor">
                <polygon points="5 3 19 12 5 21 5 3"></polygon>
              </svg>
              <span>Details</span>
            </button>
            <button v-if="getUserMediaStatus(featuredShow)" class="btn-secondary btn-hero-info" @click="openSaveModal(featuredShow)">
              <span>{{ entryLabel(getUserMediaStatus(featuredShow)) }}</span>
            </button>
            <button v-else class="btn-secondary btn-hero-info" @click="quickAddToWatchlist(featuredShow)">
              <svg class="icon-inline" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="12" y1="5" x2="12" y2="19"></line>
                <line x1="5" y1="12" x2="19" y2="12"></line>
              </svg>
              <span>Want to watch</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <section v-if="authStore.isAuth && !isSearchMode && upNext.length" class="home-next" aria-label="Continue watching">
      <div v-if="upNext.length" class="next-block">
        <div class="next-head">
          <h2>Continue watching</h2>
          <NuxtLink v-if="airingSoon.length" to="/watchlist?tab=upcoming" class="next-all">
            {{ airingSoon.length }} coming up →
          </NuxtLink>
          <NuxtLink v-else to="/watchlist" class="next-all">Library →</NuxtLink>
        </div>
        <ul class="next-list">
          <li v-for="entry in upNext" :key="entry.id" class="next-item">
            <button class="next-poster" :aria-label="`Open ${entry.movie?.title}`" @click="openSaveModal({ ...entry.movie, id: entry.movie?.tmdb_id })">
              <img :src="getImageUrl(entry.movie)" alt="" loading="lazy" @error="onImageError" />
            </button>
            <div class="next-body">
              <span class="next-title">{{ entry.movie?.title }}</span>
              <span class="next-meta">
                Episode {{ (entry.episodes_watched || 0) + 1 }}<template v-if="entryTotal(entry)"> of {{ entryTotal(entry) }}</template>
              </span>
              <span v-if="entryTotal(entry)" class="next-track">
                <span class="next-fill" :style="{ width: `${Math.min(100, ((entry.episodes_watched || 0) / entryTotal(entry)) * 100)}%` }"></span>
              </span>
            </div>
            <button
              class="next-mark"
              :disabled="markingId === entry.id"
              :aria-label="`Mark episode ${(entry.episodes_watched || 0) + 1} of ${entry.movie?.title} as watched`"
              @click="markNextEpisode(entry)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </button>
          </li>
        </ul>
      </div>

    </section>

    <section class="search-section" aria-labelledby="search-heading">
      <div class="search-bar-wrapper">
        <div class="search-box surface" role="search" aria-label="Search movies and TV shows">
          <div class="search-input-field">
            <svg class="search-leading-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input 
              v-model="searchQuery" 
              @keyup.enter="handleSearch"
              type="text" 
              placeholder="Search movies, TV shows, anime..." 
              class="search-input"
              aria-label="Search query"
            />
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
            <div class="filter-type">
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
      <p>Searching...</p>
    </div>

    <section v-else-if="isSearchMode" class="results-section" aria-labelledby="results-title">
      <div class="results-header">
        <div>
          <h2 id="results-title">{{ searchResults.length }} {{ searchResults.length === 1 ? 'result' : 'results' }} for "{{ searchQuery }}"</h2>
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

      <div v-if="searchResults.length === 0" class="empty-state surface" role="status">
        <h2>No results</h2>
        <p>Nothing matches "{{ searchQuery }}".</p>
        <button @click="clearSearch" class="btn-primary" style="margin-top: 14px;">Back</button>
      </div>

      <div v-else class="media-grid">
        <div 
          v-for="item in searchResults" 
          :key="'search-' + item.id" 
          class="media-card surface clickable"
          @click="openSaveModal(item)"
          role="button"
          tabindex="0"
          @keyup.enter="openSaveModal(item)"
        >
          <div class="poster-wrapper">
            <img 
              :src="getImageUrl(item)" 
              :alt="item.title || item.name" 
              class="poster-img"
              @error="onImageError"
            />
            <span :class="['badge', item.media_type === 'tv' ? 'badge-tv' : 'badge-movie', 'type-badge']">
              {{ item.media_type === 'tv' ? 'TV' : 'Movie' }}
            </span>
            <span v-if="item.vote_average" class="rating-badge">
              <svg class="icon-star-gold" viewBox="0 0 24 24" fill="currentColor">
                <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
              </svg>
              {{ item.vote_average.toFixed(1) }}
            </span>

            <span v-if="getUserMediaStatus(item)" :class="['status-pill', getUserMediaStatus(item)?.status]">
              {{ entryLabel(getUserMediaStatus(item)) }}
            </span>
          </div>

          <div class="card-info">
            <h3 class="media-title">{{ item.title || item.name }}</h3>
            <p class="release-date">{{ formatYear(item.release_date || item.first_air_date) }}</p>
            <p class="overview">{{ truncateText(item.overview, 75) }}</p>

            <div class="card-quick-actions" @click.stop>
              <button
                @click.stop="quickAddToWatchlist(item)"
                :class="['btn-card-quick', 'btn-quick-watchlist', { 'in-watchlist': isInWatchlist(item) }]"
                :title="isInWatchlist(item) ? 'Open to change the status' : 'Save to Want to watch'"
              >
                <svg v-if="!isInWatchlist(item)" class="btn-icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                  <line x1="12" y1="5" x2="12" y2="19"></line>
                  <line x1="5" y1="12" x2="19" y2="12"></line>
                </svg>
                <span>{{ isInWatchlist(item) ? entryLabel(getUserMediaStatus(item)) : 'Watchlist' }}</span>
              </button>

              <button
                @click.stop="quickToggleFavorite(item)"
                :class="['btn-card-quick', 'btn-quick-fav', { 'is-favorite': isFavorite(item) }]"
                :title="isFavorite(item) ? 'Remove from favorites' : 'Add to favorites'"
                :aria-label="isFavorite(item) ? 'Remove from favorites' : 'Add to favorites'"
                :aria-pressed="isFavorite(item)"
              >
                <svg class="btn-icon-svg" viewBox="0 0 24 24" :fill="isFavorite(item) ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" aria-hidden="true">
                  <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z" />
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <div v-else class="discovery-container">
      
      <TitleShelf
        id="shelf-trending"
        title="Trending now"
        subtitle="Movies and shows getting the most attention on TMDB this week"
        :items="unsaved(trendingList)"
        :status-of="getUserMediaStatus"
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
          :entry="getUserMediaStatus(item)"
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
        id="shelf-movies"
        title="Popular movies"
        subtitle="Most popular on TMDB right now"
        :items="unsaved(popularMovies)"
        :status-of="getUserMediaStatus"
        :quick-add="authStore.isAuth"
        @open="openSaveModal"
        @add="quickAddToWatchlist"
      />

      <TitleShelf
        id="shelf-tv"
        title="Popular series"
        subtitle="Most popular shows on TMDB right now"
        :items="unsaved(popularShows)"
        :status-of="getUserMediaStatus"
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
        <NuxtLink
          v-for="u in universes"
          :key="u.slug"
          :to="`/universes/${u.slug}`"
          class="universe-card"
        >
          <img v-if="u.backdrop_path" :src="getBackdropUrl(u.backdrop_path)" alt="" class="universe-img" loading="lazy" />
          <span class="universe-text">
            <strong>{{ u.name }}</strong>
            <small>{{ u.count }} titles</small>
          </span>
        </NuxtLink>
      </TitleShelf>

      <TitleShelf
        id="shelf-toprated"
        title="Top rated"
        subtitle="Highest TMDB user scores"
        :items="unsaved(topRatedList)"
        :status-of="getUserMediaStatus"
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
      @saved="rememberEntry"
      @removed="forgetEntry"
      @toast="showToast"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

const searchQuery = ref('')
const selectedType = ref('all')
const isSearching = ref(false)
const isSearchMode = ref(false)
const searchResults = ref<any[]>([])
const toastMessage = ref('')
const searchSort = ref<'relevant' | 'popular' | 'newest'>('relevant')

// Shown until the first TMDB response arrives
const DEFAULT_TRENDING = [
  {
    id: 66732,
    title: 'Stranger Things',
    name: 'Stranger Things',
    media_type: 'tv',
    overview: 'When a young boy vanishes, a small town uncovers a mystery involving secret experiments, terrifying supernatural forces, and one strange little girl.',
    poster_path: '/uOOtwVbSr4QDjAGIifLDwpb2Pdl.jpg',
    backdrop_path: '/56v2KjBlU4XaOv9rVYEQypROD7P.jpg',
    vote_average: 8.6,
    first_air_date: '2016-07-15'
  },
  {
    id: 872585,
    title: 'Oppenheimer',
    name: 'Oppenheimer',
    media_type: 'movie',
    overview: 'The story of J. Robert Oppenheimer’s role in the development of the atomic bomb during World War II.',
    poster_path: '/8Gxv8gSFCU0XGDykEGv7zR1n2ua.jpg',
    backdrop_path: '/neeNHeXjMF5fXoCJRsOmkNGC7q.jpg',
    vote_average: 8.1,
    release_date: '2023-07-19'
  },
  {
    id: 100088,
    title: 'The Last of Us',
    name: 'The Last of Us',
    media_type: 'tv',
    overview: 'Twenty years after modern civilization has been destroyed, Joel, a hardened survivor, is hired to smuggle Ellie, a 14-year-old girl, out of an oppressive quarantine zone.',
    poster_path: '/dmo6TYuuJgaYinXBPjrgG9mB5od.jpg',
    backdrop_path: '/lY2DhbA7Hy44fAKddr06UrXWWaQ.jpg',
    vote_average: 8.6,
    first_air_date: '2023-01-15'
  },
  {
    id: 693134,
    title: 'Dune: Part Two',
    name: 'Dune: Part Two',
    media_type: 'movie',
    overview: 'Follow the mythic journey of Paul Atreides as he unites with Chani and the Fremen while on a path of revenge against the conspirators who destroyed his family.',
    poster_path: '/6izwz7rsy95ARzTR3poZ8H6c5pp.jpg',
    backdrop_path: '/eZ239CUp1d6OryZEBPnO2n87gMG.jpg',
    vote_average: 8.2,
    release_date: '2024-02-27'
  },
  {
    id: 94605,
    title: 'Arcane',
    name: 'Arcane',
    media_type: 'tv',
    overview: 'Amid the stark discord of twin cities Piltover and Zaun, two sisters fight on rival sides of a war between magic technologies and clashing convictions.',
    poster_path: '/fqldf2t8ztc9aiwn3k6mlX3tvRT.jpg',
    backdrop_path: '/q8eejQcg1bAqImEV8jh8RtBD4uH.jpg',
    vote_average: 8.8,
    first_air_date: '2021-11-06'
  },
  {
    id: 157336,
    title: 'Interstellar',
    name: 'Interstellar',
    media_type: 'movie',
    overview: 'The adventures of a group of explorers who make use of a newly discovered wormhole to surpass the limitations on human space travel and conquer the vast distances involved in an interstellar voyage.',
    poster_path: '/yQvGrMoipbRoddT0ZR8tPoR7NfX.jpg',
    backdrop_path: '/5XNQBqnBwPA9yT0jZ0p3s8bbLh0.jpg',
    vote_average: 8.4,
    release_date: '2014-11-05'
  },
  {
    id: 76479,
    title: 'The Boys',
    name: 'The Boys',
    media_type: 'tv',
    overview: 'A fun and irreverent take on what happens when superheroes, who are as popular as celebrities, as influential as politicians and as revered as gods, abuse their superpowers rather than use them for good.',
    poster_path: '/in1R2dDc421JxsoRWaIIAqVI2KE.jpg',
    backdrop_path: '/n6vVs6z8obNbExdD3QHTr4Utu1Z.jpg',
    vote_average: 8.5,
    first_air_date: '2019-07-26'
  },
  {
    id: 27205,
    title: 'Inception',
    name: 'Inception',
    media_type: 'movie',
    overview: 'Cobb, a skilled thief who commits corporate espionage by infiltrating the subconscious of his targets is offered a chance to regain his old life as payment for a task considered to be impossible: "inception".',
    poster_path: '/xlaY2zyzMfkhk0HSC5VUwzoZPU1.jpg',
    backdrop_path: '/8ZTVqvKDQ8emSGUEMjsS4yHAwrp.jpg',
    vote_average: 8.4,
    release_date: '2010-07-15'
  }
]

const trendingList = ref<any[]>([...DEFAULT_TRENDING])
const popularMovies = ref<any[]>([...DEFAULT_TRENDING.filter(m => m.media_type === 'movie')])
const popularShows = ref<any[]>([...DEFAULT_TRENDING.filter(m => m.media_type === 'tv')])
const topRatedList = ref<any[]>([...DEFAULT_TRENDING])
// Titles already in the library when the page loaded stay out of the shelves
// and the spotlight; ones saved during this visit stay, showing their status.
const savedAtLoad = ref(new Set<string>())
const unsaved = (items: any[]) => items.filter((i) => !savedAtLoad.value.has(`${i.media_type}:${i.id}`))
const featuredShow = computed(() => {
  const pool = unsaved(trendingList.value)
  return pool.find((item: any) => item.backdrop_path) || pool[0] || null
})

const mediaTypes = [
  { label: 'All', value: 'all' },
  { label: 'Movies', value: 'movie' },
  { label: 'TV Series', value: 'tv' }
]

const detailItem = ref<any>(null)

const userWatchlistMap = ref<Record<string, any>>({})
const api = useApi()
const userLibrary = ref<any[]>([])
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
    userLibrary.value = userLibrary.value.map(e => (e.id === entry.id ? { ...e, ...updated, movie: updated?.movie?.id ? updated.movie : e.movie } : e))
    showToast(`${entry.movie?.title}: episode ${(entry.episodes_watched || 0) + 1} watched.`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not update progress.')
  } finally {
    markingId.value = null
  }
}

onMounted(async () => {
  if (import.meta.client) {
    authStore.initAuth()
  }
  await Promise.all([
    loadDiscoveryFeeds(),
    loadUserWatchlistMap(),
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
  const res: any = await $fetch(useApiUrl('/api/me/recommendations'), {
    headers: { Authorization: `Bearer ${authStore.token}` }
  }).catch(() => null)
  recommendations.value = res?.data || []
  recommendationSeeds.value = res?.seeds || []
}

const dismissRecommendation = async (item: any) => {
  recommendations.value = recommendations.value.filter((r) => !(r.id === item.id && r.media_type === item.media_type))
  try {
    await $fetch(useApiUrl('/api/me/recommendations/dismiss'), {
      method: 'POST',
      headers: { Authorization: `Bearer ${authStore.token}` },
      body: { tmdb_id: item.id, media_type: item.media_type }
    })
    showToast(`You won't see ${item.title || item.name} here again.`)
  } catch {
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

watch(() => authStore.token, (newToken) => {
  loadRecommendations()
  if (newToken) {
    loadUserWatchlistMap()
  } else {
    userWatchlistMap.value = {}
    userLibrary.value = []
  }
})

const loadUserWatchlistMap = async () => {
  let token = authStore.token
  if (!token && import.meta.client) {
    token = localStorage.getItem('cinelog_token')
  }
  if (!token) {
    userWatchlistMap.value = {}
    userLibrary.value = []
    return
  }
  try {
    const res: any = await $fetch(useApiUrl('/api/user/watchlist'), {
      headers: { Authorization: `Bearer ${token}` }
    }).catch(() => null)

    const list = res?.data || []
    userLibrary.value = list
    const map: Record<string, any> = {}
    for (const item of list) {
      const tmdbId = item.movie?.tmdb_id || item.tmdb_id || item.movie?.id || item.id
      const mediaType = item.movie?.media_type || item.media_type || 'movie'
      if (tmdbId) {
        map[`${tmdbId}_${mediaType}`] = item
        map[`${tmdbId}`] = item
      }
    }
    userWatchlistMap.value = map
    savedAtLoad.value = new Set(list.map((e: any) => `${e.movie?.media_type}:${e.movie?.tmdb_id}`))
  } catch (err) {
    console.error('Failed to load user watchlist map:', err)
  }
}

const getUserMediaStatus = (item: any) => {
  if (!item) return null
  const id = item.id || item.tmdb_id || item.movie?.tmdb_id || item.movie?.id
  const type = item.media_type || item.movie?.media_type || 'movie'
  if (!id) return null
  return userWatchlistMap.value[`${id}_${type}`] || userWatchlistMap.value[`${id}`] || null
}

const isInWatchlist = (item: any) => !!getUserMediaStatus(item)
const isFavorite = (item: any) => !!getUserMediaStatus(item)?.favorite

const quickAddToWatchlist = async (item: any) => {
  let token = authStore.token
  if (!token && import.meta.client) {
    token = localStorage.getItem('cinelog_token')
  }
  if (!token) {
    showToast('Please sign in to add to your watchlist.')
    router.push('/login')
    return
  }

  const existing = getUserMediaStatus(item)
  if (existing) {
    openSaveModal(item)
    return
  }

  try {
    const payload = {
      tmdb_id: Number(item.id || item.tmdb_id),
      media_type: item.media_type || 'movie',
      title: item.title || item.name || '',
      overview: item.overview || '',
      poster_path: item.poster_path || '',
      backdrop_path: item.backdrop_path || '',
      release_date: item.release_date || item.first_air_date || '',
      vote_average: item.vote_average || 0,
      status: 'plan_to_watch',
      favorite: false
    }

    const res: any = await $fetch(useApiUrl('/api/user/watchlist'), {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      body: payload
    })

    if (res?.data) {
      const id = item.id || item.tmdb_id
      const type = item.media_type || 'movie'
      userWatchlistMap.value[`${id}_${type}`] = res.data
      userWatchlistMap.value[`${id}`] = res.data
      showToast(`Saved to Want to watch: ${payload.title}`, async () => {
        await api.deleteLibraryItem(res.data.id).catch(() => null)
        forgetEntry({ id: Number(id), media_type: type })
      })
    }
  } catch (err: any) {
    console.error('Quick add to watchlist error:', err)
    showToast(err?.data?.error || 'Failed to add to watchlist.')
  }
}

const quickToggleFavorite = async (item: any) => {
  let token = authStore.token
  if (!token && import.meta.client) {
    token = localStorage.getItem('cinelog_token')
  }
  if (!token) {
    showToast('Please sign in first.')
    router.push('/login')
    return
  }

  const existing = getUserMediaStatus(item)
  const newFavStatus = !existing?.favorite

  try {
    if (existing?.id) {
      const res: any = await $fetch(useApiUrl(`/api/user/watchlist/${existing.id}`), {
        method: 'PUT',
        headers: { Authorization: `Bearer ${token}` },
        body: { favorite: newFavStatus }
      })

      if (res?.data) {
        existing.favorite = newFavStatus
        const id = item.id || item.tmdb_id
        const type = item.media_type || 'movie'
        userWatchlistMap.value[`${id}_${type}`] = existing
        userWatchlistMap.value[`${id}`] = existing
        showToast(newFavStatus ? `Added "${item.title || item.name}" to favorites.` : `Removed from favorites.`)
      }
    } else {
      const payload = {
        tmdb_id: Number(item.id || item.tmdb_id),
        media_type: item.media_type || 'movie',
        title: item.title || item.name || '',
        overview: item.overview || '',
        poster_path: item.poster_path || '',
        backdrop_path: item.backdrop_path || '',
        release_date: item.release_date || item.first_air_date || '',
        vote_average: item.vote_average || 0,
        // A favorite has been seen: a movie counts as watched, a series as being watched.
        status: (item.media_type || 'movie') === 'tv' ? 'watching' : 'completed',
        favorite: true
      }

      const res: any = await $fetch(useApiUrl('/api/user/watchlist'), {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}` },
        body: payload
      })

      if (res?.data) {
        const id = item.id || item.tmdb_id
        const type = item.media_type || 'movie'
        userWatchlistMap.value[`${id}_${type}`] = res.data
        userWatchlistMap.value[`${id}`] = res.data
        showToast(`Added "${payload.title}" to favorites.`)
      }
    }
  } catch (err: any) {
    console.error('Quick toggle favorite error:', err)
    showToast(err?.data?.error || 'Failed to update favorite.')
  }
}

const loadDiscoveryFeeds = async () => {
  try {
    const [trendingRes, popMoviesRes, popShowsRes, topRatedRes]: any[] = await Promise.all([
      $fetch(useApiUrl('/api/trending'), { params: { type: 'all', time: 'week' } }).catch(() => ({ data: [] })),
      $fetch(useApiUrl('/api/discover'), { params: { type: 'movie', sort: 'popularity.desc' } }).catch(() => ({ data: [] })),
      $fetch(useApiUrl('/api/discover'), { params: { type: 'tv', sort: 'popularity.desc' } }).catch(() => ({ data: [] })),
      $fetch(useApiUrl('/api/discover'), { params: { type: 'movie', sort: 'vote_average.desc' } }).catch(() => ({ data: [] }))
    ])

    if (trendingRes?.data?.length > 0) trendingList.value = trendingRes.data
    if (popMoviesRes?.data?.length > 0) popularMovies.value = popMoviesRes.data
    if (popShowsRes?.data?.length > 0) popularShows.value = popShowsRes.data
    if (topRatedRes?.data?.length > 0) topRatedList.value = topRatedRes.data

    if (trendingList.value.length > 0) {
    }
  } catch (err) {
    console.error('Failed to load discovery feeds', err)
  }
}

const toastUndo = ref<(() => Promise<void>) | null>(null)
let toastTimer: ReturnType<typeof setTimeout> | undefined

const showToast = (msg: string, undo: (() => Promise<void>) | null = null) => {
  toastMessage.value = msg
  toastUndo.value = undo
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toastMessage.value = ''
    toastUndo.value = null
  }, undo ? 6000 : 3500)
}

const runUndo = async () => {
  const undo = toastUndo.value
  toastMessage.value = ''
  toastUndo.value = null
  await undo?.()
}

const handleSearch = async () => {
  const query = searchQuery.value.trim()
  if (!query) {
    clearSearch()
    return
  }

  isSearching.value = true
  isSearchMode.value = true

  try {
    const res: any = await $fetch(useApiUrl('/api/search'), {
      params: {
        q: query,
        type: selectedType.value,
        sort: searchSort.value
      }
    })
    searchResults.value = res.data || []
  } catch (err) {
    console.error(err)
    searchResults.value = []
  } finally {
    isSearching.value = false
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  isSearchMode.value = false
  searchResults.value = []
}

const { getPosterUrl, getImageUrl, getBackdropUrl, onImageError, padZero, formatYear, entryLabel } = useFormatters()

const getPoster = (itemOrPath: any) => getPosterUrl(itemOrPath)

const getBackdropStyle = (media: any) => {
  return { backgroundImage: `url(${getBackdropUrl(media)})` }
}

const truncateText = (text: string, len: number) => {
  if (!text) return ''
  return text.length > len ? text.substring(0, len) + '...' : text
}

const openSaveModal = (item: any) => {
  detailItem.value = { ...item }
}

const forgetEntry = (title: { id: number; media_type: string }) => {
  delete userWatchlistMap.value[`${title.id}_${title.media_type}`]
  delete userWatchlistMap.value[`${title.id}`]
}

// Keeps the cards' "in watchlist" marks in step with what the detail saved.
const rememberEntry = (entry: any) => {
  const id = entry?.movie?.tmdb_id
  const type = entry?.movie?.media_type || 'movie'
  if (!id) return
  userWatchlistMap.value[`${id}_${type}`] = entry
  userWatchlistMap.value[`${id}`] = entry
}
</script>

<style scoped>
.explore-page {
  display: flex;
  flex-direction: column;
  gap: 36px;
}

.toast-notification {
  position: fixed;
  top: 80px;
  right: 24px;
  z-index: 10000;
  background: var(--accent);
  color: var(--accent-ink);
  padding: 12px 20px;
  border-radius: 8px;
  font-weight: 700;
  font-size: 0.88rem;
  display: flex;
  align-items: center;
  gap: 10px;
}

.toast-icon {
  width: 18px;
  height: 18px;
}

.icon-inline {
  width: 16px;
  height: 16px;
}

.icon-star-gold {
  width: 13px;
  height: 13px;
  color: var(--accent-star);
}

/* Spotlight */
.featured-hero-banner {
  position: relative;
  min-height: 460px;
  border-radius: 18px;
  overflow: hidden;
  background-size: cover;
  background-position: center top;
  border: none !important;
  box-shadow: 0 30px 60px -15px rgba(0, 0, 0, 0.95), 0 0 40px -10px rgba(240, 169, 59, 0.15);
}

.featured-gradient-overlay {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(90deg, #0b0d11 0%, rgba(14, 16, 21, 0.94) 38%, rgba(14, 16, 21, 0.5) 70%, rgba(14, 16, 21, 0.8) 100%),
    linear-gradient(180deg, rgba(14, 16, 21, 0.02) 0%, rgba(14, 16, 21, 0.4) 50%, #0b0d11 100%);
  display: flex;
  align-items: flex-end;
  padding: 44px 48px;
}

.featured-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 660px;
}

.featured-badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.badge-featured-pill {
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 0.72rem;
  font-weight: 900;
  letter-spacing: 0.08em;
  padding: 4px 10px;
  border-radius: 4px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.hero-rating-badge {
  color: #ffffff;
  font-weight: 700;
  font-size: 0.84rem;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.hero-year-badge {
  color: var(--text-muted);
  font-size: 0.82rem;
  font-weight: 600;
}

.featured-title {
  font-size: clamp(2rem, 4.2vw, 3.4rem);
  font-weight: 900;
  color: #ffffff;
  line-height: 1.05;
  letter-spacing: -0.02em;
  text-shadow: 0 4px 20px rgba(0, 0, 0, 0.9);
}

.featured-overview {
  color: #e2e8f0;
  font-size: 0.95rem;
  line-height: 1.65;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.95);
}

.featured-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.btn-hero-primary {
  padding: 12px 24px;
  font-size: 0.95rem;
}

.btn-hero-info {
  padding: 12px 20px;
  font-size: 0.95rem;
}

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
  padding: 6px 8px 6px 16px;
  gap: 12px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 50px;
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.5);
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px rgba(240, 169, 59, 0.2), 0 12px 40px rgba(0, 0, 0, 0.7);
  background: rgba(255, 255, 255, 0.05);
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
  gap: 3px;
  background: rgba(255, 255, 255, 0.04);
  padding: 3px;
  border-radius: 8px;
}

.type-btn {
  background: transparent;
  border: none;
  color: var(--text-secondary);
  padding: 6px 12px;
  border-radius: 6px;
  font-weight: 600;
  font-size: 0.8rem;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.type-btn.active {
  background: var(--accent);
  color: var(--accent-ink);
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

.media-card {
  overflow: hidden;
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}

.media-card:hover {
  border-color: var(--border-accent);
  transform: translateY(-4px);
  box-shadow: 0 12px 25px -5px rgba(0, 0, 0, 0.8);
}

.poster-wrapper {
  position: relative;
  width: 100%;
  padding-top: 148%;
  overflow: hidden;
  background: #161a20;
}

.poster-img {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.media-card:hover .poster-img {
  transform: scale(1.05);
}

.type-badge {
  position: absolute;
  top: 8px;
  left: 8px;
}

.rating-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  background: rgba(14, 16, 21, 0.88);
  backdrop-filter: blur(6px);
  color: #ffffff;
  font-weight: 700;
  font-size: 0.72rem;
  padding: 3px 6px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 1px solid var(--border-subtle);
}

.card-info {
  padding: 12px;
  display: flex;
  flex-direction: column;
  flex: 1;
  background: var(--bg-surface);
}

.media-title {
  font-size: 0.95rem;
  font-weight: 700;
  margin-bottom: 2px;
  color: #ffffff;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.release-date {
  font-size: 0.78rem;
  color: var(--text-muted);
  margin-bottom: 6px;
}

.overview {
  font-size: 0.78rem;
  color: var(--text-secondary);
  line-height: 1.4;
  margin-bottom: 12px;
  flex: 1;
}

.btn-card-action {
  font-size: 0.8rem;
  padding: 8px 12px;
  border-radius: 6px;
}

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

/* Detail modal */
.modal-overlay {
  position: fixed !important;
  inset: 0 !important;
  top: 0 !important;
  left: 0 !important;
  width: 100vw !important;
  height: 100vh !important;
  background: rgba(0, 0, 0, 0.85) !important;
  backdrop-filter: blur(12px) !important;
  -webkit-backdrop-filter: blur(12px) !important;
  z-index: 9999 !important;
  display: flex !important;
  align-items: center !important;
  justify-content: center !important;
  padding: 20px !important;
}

.hero-rating-badge {
  color: #ffffff;
  font-weight: 700;
  font-size: 0.84rem;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.star-rating-selector {
  display: flex;
  align-items: center;
  gap: 3px;
  flex-wrap: wrap;
}

.star-icon {
  font-size: 1.15rem;
  color: #3f3f46;
  cursor: pointer;
  transition: color 0.15s;
}

.star-icon.active {
  color: var(--accent-star);
}

.rating-number {
  margin-left: 6px;
  font-size: 0.8rem;
  color: var(--accent-star);
  font-weight: 700;
}

.review-input-group {
  margin-bottom: 12px;
}

.review-input-group label {
  font-size: 0.78rem;
  color: var(--text-secondary);
  font-weight: 600;
  display: block;
  margin-bottom: 4px;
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
    padding: 7px 16px;
    border-radius: 8px;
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

  .card-info {
    padding: 10px;
  }

  .overview {
    display: none;
  }

  .featured-hero-banner {
    min-height: 380px;
    border-radius: 12px;
  }

  .featured-gradient-overlay {
    padding: 24px 18px;
  }

  .featured-title {
    font-size: 1.75rem;
  }

  .featured-overview {
    font-size: 0.86rem;
    -webkit-line-clamp: 3;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .featured-actions {
    flex-direction: column;
    gap: 10px;
  }

  .modal-overlay {
    padding: 0 !important;
  }  .quick-buttons-row {
    flex-direction: column;
  }  .eps-toggle-btn {
    grid-column: 2;
    align-self: flex-start;
    padding: 5px 10px;
    font-size: 0.74rem;
  }
}

.card-quick-actions {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 6px;
  margin-top: 8px;
}

.btn-card-quick {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 7px 8px;
  border-radius: 5px;
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid var(--border-medium);
  background: rgba(244, 239, 230, 0.05);
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.btn-card-quick:hover {
  background: rgba(255, 255, 255, 0.15);
  transform: translateY(-1px);
}

.btn-quick-watchlist.in-watchlist {
  background: var(--accent) !important;
  color: var(--accent-ink) !important;
  border-color: var(--accent) !important;
  box-shadow: 0 4px 14px rgba(240, 169, 59, 0.45) !important;
}

.btn-quick-watchlist.in-watchlist:hover {
  background: var(--accent-hover) !important;
  box-shadow: 0 6px 18px rgba(240, 169, 59, 0.6) !important;
}

.btn-quick-fav.is-favorite {
  background: rgba(240, 169, 59, 0.25) !important;
  border-color: var(--accent) !important;
  color: #ff5252 !important;
  box-shadow: 0 2px 10px rgba(240, 169, 59, 0.3) !important;
}

.btn-icon-svg {
  width: 13px;
  height: 13px;
  flex-shrink: 0;
}

/* Up next (signed in) */
.home-next {
  display: grid;
}

.next-block {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 18px 18px 8px;
  min-width: 0;
}

.next-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}

.next-head h2 {
  font-size: 1.35rem;
}

.next-all {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--accent);
  text-decoration: none;
}

.next-list {
  list-style: none;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  column-gap: 18px;
}

.next-item {
  display: grid;
  grid-template-columns: 46px minmax(0, 1fr) 38px;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-top: 1px solid var(--border-subtle);
}

.next-poster {
  padding: 0;
  border: none;
  background: none;
  cursor: pointer;
}

.next-poster img {
  display: block;
  width: 46px;
  height: 69px;
  object-fit: cover;
  border-radius: 4px;
  background: var(--bg-surface);
}

.next-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.next-title {
  font-weight: 700;
  font-size: 0.92rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.next-meta {
  font-size: 0.78rem;
  color: var(--text-secondary);
  font-variant-numeric: tabular-nums;
}

.next-track {
  height: 4px;
  border-radius: 2px;
  background: var(--bg-surface-hover);
  overflow: hidden;
}

.next-fill {
  display: block;
  height: 100%;
  background: var(--accent);
}

.next-mark {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: 1px solid var(--border-medium);
  background: transparent;
  color: var(--text-primary);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.next-mark svg {
  width: 16px;
  height: 16px;
}

.next-mark:hover:not(:disabled),
.next-mark:focus-visible {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.next-mark:disabled {
  opacity: 0.5;
  cursor: wait;
}

@media (max-width: 900px) {
  .home-next {
    grid-template-columns: minmax(0, 1fr);
  }

  .next-list {
    grid-template-columns: minmax(0, 1fr);
  }
}

.universe-card {
  position: relative;
  display: flex;
  align-items: flex-end;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  color: var(--text-primary);
  text-decoration: none;
  transition: border-color 0.2s;
}

.universe-card:hover,
.universe-card:focus-visible {
  border-color: var(--accent);
}

.universe-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.universe-text {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 28px 14px 12px;
  background: linear-gradient(to top, rgba(14, 16, 21, 0.95), rgba(14, 16, 21, 0));
}

.universe-text strong {
  font-family: var(--font-heading);
  font-size: 1.05rem;
}

.universe-text small {
  color: var(--text-secondary);
  font-size: 0.78rem;
}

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

@media (max-width: 600px) {
  .toast-notification {
    top: auto;
    left: 16px;
    right: 16px;
    bottom: 20px;
  }
}

.toast-undo {
  margin-left: 6px;
  padding: 3px 10px;
  border: 1px solid currentColor;
  border-radius: 6px;
  background: transparent;
  color: inherit;
  font: inherit;
  font-weight: 800;
  cursor: pointer;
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
