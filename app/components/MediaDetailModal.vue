<template>
  <div class="modal-overlay" @click.self="emit('close')">
    <div class="modal-content header-bar detail-modal-content wide-modal animate-fade-in" role="dialog" aria-modal="true" :aria-label="title">
      <button class="close-btn-fixed" title="Close" aria-label="Close" @click="emit('close')">&times;</button>

      <div class="hero-backdrop-banner" :style="{ backgroundImage: `url(${backdropUrl})` }">
        <div class="hero-backdrop-gradient">
          <div class="hero-media-info">
            <div class="banner-badges">
              <span :class="['badge', isTv ? 'badge-tv' : 'badge-movie']">{{ isTv ? 'TV Show' : 'Movie' }}</span>
              <span v-if="voteAverage" class="hero-rating-badge">
                <svg class="icon-star-gold" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                  <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
                </svg>
                {{ voteAverage.toFixed(1) }} / 10 TMDB
              </span>
              <span v-if="userRating && userRating > 0" class="hero-rating-badge user-rating-hero-badge">{{ userRating }} / 10 yours</span>
            </div>
            <h2 class="hero-media-title">{{ title }}</h2>
            <p class="hero-media-subtitle">
              {{ year }}<span v-if="status"> • {{ status }}</span>
            </p>
          </div>
        </div>
      </div>

      <div class="detail-body wide-grid">
        <div class="detail-left-col">
          <img :src="posterUrl" :alt="title" class="detail-poster-img" @error="onImageError" />

          <slot v-if="!wide" name="actions" />

          <div v-if="loadingMeta" class="loading-state">
            <div class="spinner"></div>
            <span>Loading cast...</span>
          </div>
          <div v-else-if="director || cast || isTv" class="meta-info-box surface">
            <p v-if="director">
              <strong>Director / Creator:</strong> <br>
              <span class="highlight-text">{{ director }}</span>
            </p>
            <p v-if="cast">
              <strong>Main Cast:</strong> <br>
              {{ cast }}
            </p>
            <p v-if="isTv">
              <strong>Total Episodes:</strong> {{ totalEpisodes || 'TBA' }} eps ({{ seasonsCount }} season{{ seasonsCount > 1 ? 's' : '' }})
            </p>
          </div>
        </div>

        <div class="detail-right-col">
          <div v-if="wide" class="actions-top">
            <slot name="actions" />
          </div>
          <h4 class="section-subtitle">Overview</h4>
          <p class="overview-text">{{ overview || 'No overview yet.' }}</p>

          <div v-if="isTv" class="seasons-section">
            <div class="section-header-row">
              <h4 class="section-subtitle">Seasons & Episodes</h4>
              <span v-if="watchedCount !== null" class="watched-counter-badge">{{ watchedCount }} watched</span>
            </div>

            <div class="season-chips">
              <button
                v-for="s in seasonsCount"
                :key="s"
                :class="['season-chip', { active: selectedSeason === s }]"
                @click="emit('select-season', s)"
              >
                Season {{ s }}
              </button>
            </div>

            <div v-if="loadingEpisodes" class="loading-state">
              <div class="spinner"></div>
              <span>Loading season {{ selectedSeason }}...</span>
            </div>

            <div v-else class="episodes-list">
              <div
                v-for="eps in episodes"
                :key="eps.episode_number"
                :class="['episode-item', 'surface', { watched: isEpisodeWatched(eps.episode_number) }]"
              >
                <div class="eps-banner-wrapper">
                  <img :src="stillUrl(eps.still_path)" :alt="eps.name" class="eps-still-img" loading="lazy" @error="onStillError" />
                  <span class="eps-num-badge">E{{ eps.episode_number }}</span>
                </div>

                <div class="eps-info">
                  <div class="eps-header">
                    <h5 class="eps-name">{{ eps.name }}</h5>
                    <span v-if="eps.air_date" class="eps-date">Aired {{ eps.air_date }}</span>
                  </div>
                  <p v-if="eps.overview" class="eps-overview">{{ eps.overview }}</p>
                </div>

                <button
                  :class="['eps-check-btn', { active: isEpisodeWatched(eps.episode_number) }]"
                  :title="isEpisodeWatched(eps.episode_number) ? 'Mark unwatched' : 'Mark watched'"
                  :aria-label="`${isEpisodeWatched(eps.episode_number) ? 'Mark unwatched' : 'Mark watched'}: episode ${eps.episode_number}`"
                  @click="emit('toggle-episode', eps.episode_number)"
                >
                  <svg v-if="isEpisodeWatched(eps.episode_number)" class="check-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" aria-hidden="true">
                    <polyline points="20 6 9 17 4 12"></polyline>
                  </svg>
                  <svg v-else class="plus-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                    <line x1="12" y1="5" x2="12" y2="19"></line>
                    <line x1="5" y1="12" x2="19" y2="12"></line>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Detail view of a movie or show. The parent owns the data and the episode
// requests; its controls come through the `actions` slot, shown at the top of
// the text column on wide screens and under the poster on phones.
const wide = ref(true)
let wideQuery: MediaQueryList | null = null
const onWideChange = () => { wide.value = !!wideQuery?.matches }
onMounted(() => {
  wideQuery = window.matchMedia('(min-width: 769px)')
  onWideChange()
  wideQuery.addEventListener('change', onWideChange)
})
onBeforeUnmount(() => wideQuery?.removeEventListener('change', onWideChange))

const props = withDefaults(defineProps<{
  media: any
  title: string
  overview?: string
  status?: string
  isTv: boolean
  voteAverage?: number
  userRating?: number
  director?: string
  cast?: string
  totalEpisodes?: number
  loadingMeta?: boolean
  seasonsCount: number
  selectedSeason: number
  episodes: any[]
  loadingEpisodes: boolean
  watchedCount?: number | null
  isEpisodeWatched: (episodeNumber: number) => boolean
}>(), {
  overview: '',
  status: '',
  voteAverage: 0,
  userRating: 0,
  director: '',
  cast: '',
  totalEpisodes: 0,
  loadingMeta: false,
  watchedCount: null
})

const emit = defineEmits<{
  close: []
  'select-season': [season: number]
  'toggle-episode': [episodeNumber: number]
}>()

const { getPosterUrl, getBackdropUrl, onImageError, formatYear } = useFormatters()

const posterUrl = computed(() => getPosterUrl(props.media))
const backdropUrl = computed(() => getBackdropUrl(props.media))
const year = computed(() => formatYear(props.media?.release_date || props.media?.first_air_date))

const stillUrl = (path?: string) => {
  if (!path || path === 'null' || path === 'undefined') return '/poster-placeholder.svg'
  if (path.startsWith('http://') || path.startsWith('https://')) return path
  if (path.startsWith('/uploads/') || path.startsWith('uploads/')) return useApiUrl(path)
  return `https://image.tmdb.org/t/p/w300${path.startsWith('/') ? path : '/' + path}`
}

const onStillError = (e: Event) => {
  const img = e.target as HTMLImageElement
  if (img && !img.src.includes('-placeholder.svg')) img.src = '/poster-placeholder.svg'
}

const onKey = (e: KeyboardEvent) => {
  if (e.key === 'Escape') emit('close')
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<style scoped>
.check-svg {
  width: 20px;
  height: 20px;
}

.detail-poster-img {
  width: 100%;
  border-radius: 10px;
  object-fit: cover;
  aspect-ratio: 2 / 3;
  border: 1px solid var(--border-subtle);
}

.detail-right-col {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.meta-info-box {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid var(--border-subtle);
  padding: 12px;
  border-radius: 8px;
  font-size: 0.82rem;
  color: var(--text-secondary);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.highlight-text {
  color: #ffffff;
  font-weight: 600;
}

.overview-text {
  font-size: 0.88rem;
  color: var(--text-secondary);
  line-height: 1.6;
  margin-bottom: 20px;
}

.seasons-section {
  margin-top: 12px;
}

.section-header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.section-subtitle {
  font-size: 1rem;
  font-weight: 700;
  color: #ffffff;
  margin-bottom: 6px;
}

.watched-counter-badge {
  font-size: 0.78rem;
  color: var(--accent);
  font-weight: 700;
  background: var(--accent-subtle);
  padding: 3px 10px;
  border-radius: 6px;
  border: 1px solid var(--border-accent);
}

.season-chips {
  display: flex;
  gap: 6px;
  overflow-x: auto;
  padding-bottom: 6px;
  margin-bottom: 14px;
}

.season-chip {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.season-chip.active {
  background: var(--accent);
  color: var(--accent-ink);
  border-color: var(--accent);
}

.episodes-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 420px;
  overflow-y: auto;
  overflow-x: hidden;
  padding-right: 4px;
}

.episode-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.025);
  border: 1px solid var(--border-subtle);
  min-width: 0;
}

.episode-item:hover {
  border-color: rgba(255, 255, 255, 0.14);
  background: rgba(255, 255, 255, 0.045);
}

.episode-item.watched {
  border-color: rgba(34, 197, 94, 0.35);
  background: rgba(34, 197, 94, 0.06);
}

.eps-banner-wrapper {
  position: relative;
  width: 100px;
  height: 58px;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
  background: #161a20;
  border: 1px solid rgba(255, 255, 255, 0.06);
}

.eps-still-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.eps-num-badge {
  position: absolute;
  bottom: 3px;
  left: 3px;
  background: rgba(14, 16, 21, 0.9);
  color: #ffffff;
  font-size: 0.68rem;
  font-weight: 700;
  padding: 1px 4px;
  border-radius: 3px;
}

.eps-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.eps-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.eps-name {
  font-size: 0.86rem;
  font-weight: 700;
  color: #ffffff;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin: 0;
}

.eps-date {
  font-size: 0.72rem;
  color: var(--text-muted);
  white-space: nowrap;
  flex-shrink: 0;
}

.eps-overview {
  font-size: 0.75rem;
  color: var(--text-secondary);
  line-height: 1.35;
  margin: 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.eps-check-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 1.5px solid var(--border-subtle);
  background: rgba(255, 255, 255, 0.04);
  color: var(--text-muted);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  flex-shrink: 0;
  padding: 0;
}

.eps-check-btn:hover {
  border-color: var(--accent);
  color: #ffffff;
  transform: scale(1.08);
  background: rgba(240, 169, 59, 0.15);
}

.eps-check-btn.active {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.eps-check-btn .check-svg, .eps-check-btn .plus-svg {
  width: 18px;
  height: 18px;
}

.icon-star-gold {
  width: 13px;
  height: 13px;
  color: var(--accent-star);
}

.hero-rating-badge {
  color: #ffffff;
  font-weight: 700;
  font-size: 0.84rem;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.detail-modal-content.wide-modal {
  position: relative;
  width: 92vw;
  max-width: 1000px;
  max-height: 90vh;
  overflow-y: auto;
  padding: 0;
  border-radius: 16px;
  overflow-x: hidden;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  box-shadow: 0 25px 60px -15px rgba(0, 0, 0, 0.95);
}

.close-btn-fixed {
  position: absolute;
  top: 16px;
  right: 18px;
  z-index: 50;
  background: rgba(14, 16, 21, 0.85);
  backdrop-filter: blur(8px);
  border: 1px solid var(--border-subtle);
  color: #ffffff;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  font-size: 1.4rem;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s;
}

.close-btn-fixed:hover {
  background: var(--accent);
  border-color: var(--accent);
}

.hero-backdrop-banner {
  height: 240px;
  background-size: cover;
  background-position: center;
  position: relative;
}

.hero-backdrop-gradient {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(14, 16, 21, 0.15) 0%, rgba(14, 16, 21, 0.95) 90%, var(--bg-surface) 100%);
  display: flex;
  align-items: flex-end;
  padding: 24px 28px;
}

.banner-badges {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.hero-media-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: calc(100% - 48px);
}

.hero-rating-badge {
  color: #ffffff;
  font-weight: 700;
  font-size: 0.84rem;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.hero-media-title {
  font-size: 1.8rem;
  font-weight: 900;
  color: #ffffff;
  line-height: 1.15;
  word-break: break-word;
}

.hero-media-subtitle {
  font-size: 0.85rem;
  color: var(--text-muted);
}

.detail-body.wide-grid {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 24px;
  padding: 24px 28px;
}

.detail-left-col {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 28px;
  color: var(--text-secondary);
  font-size: 0.85rem;
}

.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid var(--border-medium);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 768px) {
  .detail-poster-img {
    max-width: 140px;
  }

  .meta-info-box {
    width: 100%;
  }

  .episode-item {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    min-width: 0;
  }

  .eps-banner-wrapper {
    width: 80px;
    height: 48px;
    flex-shrink: 0;
  }

  .eps-info {
    flex: 1;
    min-width: 0;
  }

  .eps-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 1px;
  }

  .eps-name {
    font-size: 0.8rem;
  }

  .eps-date {
    font-size: 0.68rem;
  }

  .eps-overview {
    display: none;
  }

  .eps-check-btn {
    width: 32px;
    height: 32px;
    flex-shrink: 0;
  }

  .detail-modal-content.wide-modal {
    width: 100vw;
    height: 100vh;
    max-height: 100vh;
    border-radius: 0;
    border: none;
  }

  .hero-backdrop-banner {
    height: 180px;
  }

  .hero-backdrop-gradient {
    padding: 16px 18px;
  }

  .hero-media-title {
    font-size: 1.3rem;
  }

  .close-btn-fixed {
    top: 12px;
    right: 12px;
    width: 32px;
    height: 32px;
    font-size: 1.2rem;
  }

  .detail-body.wide-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
    padding: 18px 16px 36px 16px;
  }
}

.actions-top {
  margin-bottom: 20px;
}
</style>
