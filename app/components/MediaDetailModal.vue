<template>
  <div class="modal-overlay" @click.self="emit('close')">
    <div ref="dialogRef" class="modal-content header-bar detail-modal-content wide-modal animate-fade-in" role="dialog" aria-modal="true" :aria-label="title" tabindex="-1">
      <button class="close-btn-fixed" title="Close" aria-label="Close" @click="emit('close')">&times;</button>

      <div class="hero-backdrop-banner" :style="{ backgroundImage: `url(${backdropUrl})` }">
        <div class="hero-backdrop-gradient">
          <div class="hero-media-info">
            <h2 class="hero-media-title">{{ title }}</h2>
            <p v-if="detail?.tagline" class="hero-tagline">{{ detail.tagline }}</p>
            <p class="hero-meta">
              <span v-for="(part, n) in metaParts" :key="n" :class="part.cls">{{ part.text }}</span>
            </p>
            <a
              v-if="detail?.trailer?.key"
              class="trailer-btn"
              :href="`https://www.youtube.com/watch?v=${detail.trailer.key}`"
              target="_blank"
              rel="noopener"
            >
              <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><polygon points="6 4 20 12 6 20 6 4" /></svg>
              Watch trailer
            </a>
          </div>
        </div>
      </div>
      <div class="detail-body wide-grid">
        <div class="detail-left-col">
          <img :src="posterUrl" :alt="title" class="detail-poster-img" @error="onImageError" />

          <slot v-if="!wide" name="actions" />

          <p v-if="makers.length || director" class="made-by">
            <span>{{ isTv ? 'Created by' : 'Directed by' }}</span>
            <div v-if="makers.length" class="made-by-names">
              <template v-for="(person, n) in makers" :key="person.id">
                <NuxtLink :to="`/person/${person.id}`" class="person-link">{{ person.name }}</NuxtLink><template v-if="n < makers.length - 1">, </template>
              </template>
            </div>
            <template v-else>{{ director }}</template>
          </p>
        </div>

        <div class="detail-right-col">
          <div v-if="wide" class="actions-top">
            <slot name="actions" />
          </div>
          <p class="overview-text">{{ overview || 'No overview yet.' }}</p>

          <section v-if="castList.length" class="detail-section" aria-label="Cast">
            <h3 class="section-subtitle">Cast</h3>
            <ul class="cast-row">
              <li v-for="person in castList" :key="person.name + person.character">
                <component :is="person.id ? NuxtLink : 'div'" :to="person.id ? `/person/${person.id}` : undefined" class="cast-person">
                  <img v-if="person.profile_path" :src="`https://image.tmdb.org/t/p/w185${person.profile_path}`" alt="" loading="lazy" />
                  <span v-else class="cast-initials" aria-hidden="true">{{ initials(person.name) }}</span>
                  <strong>{{ person.name }}</strong>
                  <span>{{ person.character }}</span>
                </component>
              </li>
            </ul>
          </section>

          <section v-if="series && series.parts.length > 1" class="detail-section" aria-label="Film series">
            <h3 class="section-subtitle">{{ series.name }}</h3>
            <ul class="series-row">
              <li v-for="(part, n) in series.parts" :key="part.id">
                <button :class="{ current: part.id === media?.id }" :disabled="part.id === media?.id" @click="emit('open-title', { ...part, media_type: 'movie' })">
                  <img :src="getPosterUrl(part)" alt="" loading="lazy" @error="onImageError" />
                  <span class="series-name">{{ n + 1 }}. {{ part.title }}</span>
                  <span class="series-year">{{ formatYear(part.release_date) || 'Not dated yet' }}</span>
                </button>
              </li>
            </ul>
          </section>

          <div v-if="isTv" class="seasons-section">
            <div class="section-header-row">
              <h3 class="section-subtitle">Seasons & Episodes</h3>
              <span v-if="watchedCount !== null" class="watched-counter-badge">{{ watchedCount }} watched</span>
            </div>

            <div class="season-chips">
              <button
                v-for="s in seasonList"
                :key="s.number"
                :class="['season-chip', { active: selectedSeason === s.number }]"
                @click="emit('select-season', s.number)"
              >
                <strong>Season {{ s.number }}</strong>
                <span v-if="s.episodes || s.year">{{ [s.episodes && `${s.episodes} eps`, s.year].filter(Boolean).join(' · ') }}</span>
              </button>
            </div>

            <div v-if="loadingEpisodes" class="loading-state">
              <div class="spinner"></div>
              <span>Loading season {{ selectedSeason }}…</span>
            </div>

            <div v-else-if="episodesFailed" class="loading-state" role="alert">
              <span>Could not load season {{ selectedSeason }}.</span>
              <button type="button" class="btn-secondary" @click="emit('select-season', selectedSeason)">Try again</button>
            </div>

            <div v-else class="episodes-list">
              <div
                v-for="eps in episodes"
                :key="eps.episode_number"
                :class="['episode-item', 'surface', { watched: isEpisodeWatched(eps.episode_number) }]"
              >
                <div class="eps-banner-wrapper">
                  <img :src="stillUrl(eps.still_path)" alt="" class="eps-still-img" loading="lazy" @error="onStillError" />
                  <span class="eps-num-badge">E{{ eps.episode_number }}</span>
                </div>

                <div class="eps-info">
                  <div class="eps-header">
                    <h4 class="eps-name" :title="eps.name">{{ eps.name }}</h4>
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
  director?: string
  seasonsCount: number
  selectedSeason: number
  episodes: any[]
  loadingEpisodes: boolean
  episodesFailed?: boolean
  watchedCount?: number | null
  isEpisodeWatched: (episodeNumber: number) => boolean
  detail?: any
  series?: { name: string; parts: any[] } | null
}>(), {
  overview: '',
  status: '',
  voteAverage: 0,
  director: '',
  watchedCount: null
})

const emit = defineEmits<{
  close: []
  'select-season': [season: number]
  'toggle-episode': [episodeNumber: number]
  'open-title': [item: any]
}>()

const { getPosterUrl, getBackdropUrl, onImageError, formatYear } = useFormatters()

const posterUrl = computed(() => getPosterUrl(props.media))
const backdropUrl = computed(() => getBackdropUrl(props.media))
const year = computed(() => formatYear(props.media?.release_date || props.media?.first_air_date))

const NuxtLink = resolveComponent('NuxtLink')
const castList = computed(() => props.detail?.cast_list || [])
const makers = computed<{ id: number; name: string }[]>(() => props.detail?.makers || [])
const initials = (name: string) => name.split(' ').map((w) => w[0]).slice(0, 2).join('')

const runtimeText = computed(() => {
  const m = props.detail?.runtime || 0
  if (!m) return ''
  if (props.isTv) return `${m}m per episode`
  return m >= 60 ? `${Math.floor(m / 60)}h ${m % 60 ? `${m % 60}m` : ''}`.trim() : `${m}m`
})

// One line under the title: type, year, length, age rating, genres, TMDB score.
const metaParts = computed(() => {
  const d = props.detail || {}
  const parts: { text: string; cls?: string }[] = [{ text: props.isTv ? 'Series' : 'Movie' }]
  if (year.value) parts.push({ text: year.value })
  if (props.isTv && props.seasonsCount) parts.push({ text: `${props.seasonsCount} ${props.seasonsCount === 1 ? 'season' : 'seasons'}` })
  if (runtimeText.value) parts.push({ text: runtimeText.value })
  if (d.certification) parts.push({ text: d.certification_country && d.certification_country !== 'ID' ? `${d.certification} (${d.certification_country})` : d.certification, cls: 'cert' })
  if (d.genres?.length) parts.push({ text: d.genres.slice(0, 3).join(', ') })
  if (props.voteAverage) parts.push({ text: `★ ${props.voteAverage.toFixed(1)} TMDB`, cls: 'score' })
  if (props.status && props.isTv) parts.push({ text: props.status })
  return parts
})

const seasonList = computed(() => {
  const seasons = props.detail?.seasons || []
  if (seasons.length) {
    return seasons.map((s: any) => ({ number: s.season_number, episodes: s.episode_count, year: s.air_date ? formatYear(s.air_date) : '' }))
  }
  return Array.from({ length: props.seasonsCount }, (_, i) => ({ number: i + 1, episodes: 0, year: '' }))
})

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

const focusables = () => [...(dialogRef.value?.querySelectorAll<HTMLElement>(
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), iframe, [tabindex]:not([tabindex="-1"])'
) || [])].filter((el) => el.getClientRects().length > 0)

const onKey = (e: KeyboardEvent) => {
  if (e.key === 'Escape') return emit('close')
  if (e.key !== 'Tab') return
  // Tab goes round inside the dialog instead of on to the page behind it.
  const stops = focusables()
  if (!stops.length) return
  const first = stops[0], last = stops[stops.length - 1]
  const active = document.activeElement as HTMLElement | null
  const outside = !dialogRef.value?.contains(active)
  if (e.shiftKey && (outside || active === first || active === dialogRef.value)) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && (outside || active === last)) {
    e.preventDefault()
    first.focus()
  }
}

// While open, the page behind stays still and keyboard focus sits in the
// dialog; closing hands focus back to whatever opened it.
const dialogRef = ref<HTMLElement | null>(null)
let opener: HTMLElement | null = null
onMounted(() => {
  opener = document.activeElement as HTMLElement | null
  document.documentElement.classList.add('modal-open')
  dialogRef.value?.focus({ preventScroll: true })
  window.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  document.documentElement.classList.remove('modal-open')
  window.removeEventListener('keydown', onKey)
  if (opener?.isConnected) opener.focus({ preventScroll: true })
})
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
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.season-chip span {
  font-size: 0.7rem;
  font-weight: 500;
  opacity: 0.8;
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
  max-width: 100%;
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--text-primary);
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

.detail-modal-content:focus {
  outline: none;
}

.detail-modal-content.wide-modal {
  position: relative;
  width: 92vw;
  max-width: 1000px;
  max-height: 90vh;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 0;
  border-radius: 28px;
  overflow-x: hidden;
  background: var(--glass-sheen), var(--glass-fill-strong);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border: none;
  box-shadow: var(--glass-rim), 0 30px 80px rgba(0, 0, 0, 0.6);
}

.close-btn-fixed {
  position: absolute;
  top: 16px;
  right: 18px;
  z-index: 50;
  background: var(--glass-sheen), var(--glass-fill);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-rim), var(--glass-drop);
  border: none;
  color: #ffffff;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  font-size: 1.4rem;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s;
}

.close-btn-fixed:hover {
  background: var(--glass-sheen), rgba(255, 255, 255, 0.18);
}

.hero-backdrop-banner {
  display: flex;
  min-height: 260px;
  background-size: cover;
  background-position: center;
  position: relative;
}

.hero-backdrop-gradient {
  flex: 1;
  padding-top: 110px !important;
  background: linear-gradient(180deg, rgba(14, 16, 21, 0.15) 0%, rgba(14, 16, 21, 0.95) 90%, var(--bg-surface) 100%);
  display: flex;
  align-items: flex-end;
  padding: 24px 28px;
}

.hero-media-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: calc(100% - 48px);
}

.hero-media-title {
  font-size: 1.8rem;
  font-weight: 900;
  color: #ffffff;
  line-height: 1.15;
  word-break: break-word;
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
    min-height: 200px;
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

.hero-tagline {
  margin-top: 4px;
  color: var(--text-secondary);
  font-size: 0.95rem;
}

.hero-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 0;
  margin-top: 8px;
  color: var(--text-secondary);
  font-size: 0.85rem;
}

.hero-meta span + span::before {
  content: '·';
  margin: 0 8px;
  color: var(--text-muted);
}

.hero-meta .cert {
  padding: 0 6px;
  border: 1px solid var(--border-medium);
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 700;
}

.hero-meta .cert::before {
  display: none;
}

.hero-meta .cert + span::before,
.hero-meta span + .cert {
  margin-left: 8px;
}

.hero-meta .score {
  color: var(--accent-star);
  font-weight: 700;
}

.trailer-btn {
  align-self: flex-start;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 8px 14px;
  border-radius: 8px;
  background: rgba(244, 239, 230, 0.12);
  border: 1px solid rgba(244, 239, 230, 0.22);
  color: var(--text-primary);
  font-size: 0.85rem;
  font-weight: 700;
  text-decoration: none;
}

.trailer-btn:hover {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.trailer-btn svg {
  width: 14px;
  height: 14px;
}

.made-by {
  display: flex;
  flex-direction: column;
  gap: 2px;
  color: var(--text-primary);
  font-size: 0.88rem;
  font-weight: 600;
}

.made-by span {
  color: var(--text-muted);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.detail-section {
  margin-bottom: 20px;
}

.cast-row,
.series-row {
  display: flex;
  gap: 12px;
  overflow-x: auto;
  padding-bottom: 6px;
  list-style: none;
  scrollbar-width: thin;
}

.cast-row li {
  flex: 0 0 84px;
  font-size: 0.75rem;
}

.cast-person {
  display: flex;
  flex-direction: column;
  gap: 2px;
  color: inherit;
  text-decoration: none;
}

a.cast-person img,
a.cast-person .cast-initials {
  transition: transform 0.3s var(--ease-out), box-shadow 0.3s ease;
}

a.cast-person:hover img,
a.cast-person:hover .cast-initials {
  transform: translateY(-2px);
  box-shadow: 0 0 0 2px var(--accent);
}

a.cast-person:hover strong,
.person-link:hover {
  color: var(--accent);
}

.person-link {
  color: var(--text-primary);
  font-weight: 700;
  text-decoration: none;
}

.cast-row img,
.cast-initials {
  width: 84px;
  height: 104px;
  margin-bottom: 4px;
  border-radius: 8px;
  object-fit: cover;
  background: var(--bg-secondary);
}

.cast-initials {
  display: grid;
  place-items: center;
  color: var(--text-muted);
  font-size: 1.2rem;
  font-weight: 800;
}

.cast-row strong {
  color: var(--text-primary);
  line-height: 1.25;
}

.cast-row span {
  color: var(--text-muted);
  line-height: 1.25;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.series-row li {
  flex: 0 0 104px;
}

.series-row button {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 0;
  border: none;
  background: none;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.75rem;
  text-align: left;
  cursor: pointer;
}

.series-row img {
  width: 100%;
  aspect-ratio: 2 / 3;
  margin-bottom: 4px;
  border-radius: 8px;
  border: 2px solid transparent;
  object-fit: cover;
}

.series-row button:hover img {
  border-color: var(--border-medium);
}

.series-row button.current {
  cursor: default;
}

.series-row button.current img {
  border-color: var(--accent);
}

.series-name {
  font-weight: 700;
  line-height: 1.25;
}

.series-year {
  color: var(--text-muted);
}
</style>
