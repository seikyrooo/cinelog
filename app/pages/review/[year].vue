<template>
  <div class="review">
    <NuxtLink to="/stats" class="back-link">← Stats</NuxtLink>

    <p v-if="loading" class="state">Putting your year together…</p>
    <LoadFailed v-else-if="loadFailed" :title="`Could not load your ${year}`" @retry="load" />
    <p v-else-if="!stats" class="state">There is no year in review at this address.</p>
    <p v-else-if="!hasAnything" class="state">
      Nothing finished in {{ year }} yet. Mark titles as watched and this page fills itself in.
    </p>

    <template v-else>
      <section class="panel opener">
        <p class="kicker">{{ year }} in review</p>
        <h1>
          <span class="big">{{ hours }}</span>
          <span class="unit">{{ hours === 1 ? 'hour' : 'hours' }}</span>
        </h1>
        <p class="line">
          of movies and series, about {{ days }} {{ days === 1 ? 'day' : 'days' }} of screen time<template v-if="stats.rewatches">, {{ stats.rewatches }} {{ stats.rewatches === 1 ? 'rewatch' : 'rewatches' }} included</template>.
        </p>
      </section>

      <section class="panel counts" aria-label="Totals">
        <div>
          <span class="num">{{ stats.movies_completed }}</span>
          <span>{{ stats.movies_completed === 1 ? 'movie' : 'movies' }}</span>
        </div>
        <div>
          <span class="num">{{ stats.series_completed }}</span>
          <span>series finished</span>
        </div>
        <div>
          <span class="num">{{ stats.episodes_watched }}</span>
          <span>{{ stats.episodes_watched === 1 ? 'episode' : 'episodes' }}</span>
        </div>
      </section>

      <section v-if="h?.first" class="panel bookends">
        <div>
          <p class="kicker">First of the year</p>
          <button class="bookend" @click="open(h.first)">
            <img :src="poster(h.first)" alt="" @error="onImageError" />
            <span>
              <strong>{{ h.first.title }}</strong>
              <small>{{ day(h.first.finished_at) }}</small>
            </span>
          </button>
        </div>
        <div v-if="h.last && h.last.title !== h.first.title">
          <p class="kicker">Latest</p>
          <button class="bookend" @click="open(h.last)">
            <img :src="poster(h.last)" alt="" @error="onImageError" />
            <span>
              <strong>{{ h.last.title }}</strong>
              <small>{{ day(h.last.finished_at) }}</small>
            </span>
          </button>
        </div>
      </section>

      <section v-if="busiest" class="panel">
        <p class="kicker">{{ peaks.length > 1 ? 'Busiest months' : 'Busiest month' }}</p>
        <h2>{{ peakNames }}, with {{ busiest.count }} {{ busiest.count === 1 ? 'title' : 'titles' }} finished{{ peaks.length > 1 ? ' each' : '' }}</h2>
        <div class="months" role="img" :aria-label="monthSummary">
          <div v-for="m in months" :key="m.key" class="month">
            <span class="bar" :class="{ peak: m.count === busiest.count }" :style="{ height: `${m.count ? Math.max(8, (m.count / busiest.count) * 100) : 3}%` }" />
            <span class="label">{{ m.short }}</span>
          </div>
        </div>
      </section>

      <section v-if="h && h.active_days" class="panel">
        <p class="kicker">Showing up</p>
        <h2>
          You watched something on {{ h.active_days === 1 ? 'one day' : `${h.active_days} days` }} of {{ year }}<template v-if="h.longest_streak > 1">, {{ h.longest_streak }} of them in a row</template>.
        </h2>
      </section>

      <section v-if="stats.top_genres.length" class="panel">
        <p class="kicker">What you kept coming back to</p>
        <ol class="genres">
          <li v-for="(g, i) in stats.top_genres.slice(0, 3)" :key="g.name">
            <span class="rank">{{ i + 1 }}</span>
            <span class="genre">{{ g.name }}</span>
            <span class="count">{{ g.count }} {{ g.count === 1 ? 'title' : 'titles' }}</span>
          </li>
        </ol>
      </section>

      <section v-if="h?.top_rated.length" class="panel">
        <p class="kicker">Your highest ratings</p>
        <h2 v-if="stats.rated_count">You rated {{ stats.rated_count }} {{ stats.rated_count === 1 ? 'title' : 'titles' }}, {{ stats.average_rating.toFixed(1) }} on average.</h2>
        <ol class="top">
          <li v-for="(t, i) in h.top_rated" :key="`${t.media_type}-${t.tmdb_id}`">
            <button @click="open(t)">
              <img :src="poster(t)" alt="" loading="lazy" @error="onImageError" />
              <span class="rank">{{ i + 1 }}</span>
              <strong>{{ t.title }}</strong>
              <small>★ {{ t.rating }}</small>
            </button>
          </li>
        </ol>
      </section>

      <nav v-if="otherYears.length" class="other-years" aria-label="Other years">
        <span>Other years</span>
        <NuxtLink v-for="y in otherYears" :key="y" :to="`/review/${y}`">{{ y }}</NuxtLink>
      </nav>
    </template>

    <TitleDetail
      v-if="detailItem"
      :key="`${detailItem.media_type}-${detailItem.id}`"
      :item="detailItem"
      @open="detailItem = $event"
      @close="detailItem = null"
    />
  </div>
</template>

<script setup lang="ts">
import type { HighlightTitle, UserStats } from '~/composables/useApi'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const { getStats } = useApi()
const { getPosterUrl, onImageError } = useFormatters()

const year = computed(() => Number(route.params.year))
useHead({ title: () => `${year.value} in review · Cinelog` })

const stats = ref<UserStats | null>(null)
const loading = ref(true)
const detailItem = useTitleDialog()

const h = computed(() => stats.value?.highlights)
const hours = computed(() => Math.round(stats.value?.watch_hours || 0))
const days = computed(() => Math.round((stats.value?.watch_minutes || 0) / 60 / 24))
const hasAnything = computed(() => !!stats.value && (stats.value.movies_completed + stats.value.series_completed + stats.value.episodes_watched > 0))
const otherYears = computed(() => (stats.value?.available_years || []).filter((y) => y !== year.value))

const months = computed(() => (stats.value?.completed_by_month || []).map((m) => {
  const [y, mo] = m.month.split('-').map(Number)
  const date = new Date(y, mo - 1, 1)
  return {
    key: m.month,
    count: m.count,
    short: date.toLocaleDateString('en-GB', { month: 'narrow' }),
    long: date.toLocaleDateString('en-GB', { month: 'long' })
  }
}))
const busiest = computed(() => months.value.reduce<(typeof months.value)[number] | null>((best, m) => (m.count && (!best || m.count > best.count) ? m : best), null))
const peaks = computed(() => months.value.filter((m) => busiest.value && m.count === busiest.value.count))
const peakNames = computed(() => {
  const names = peaks.value.map((m) => m.long)
  return names.length > 1 ? `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}` : names[0]
})
const monthSummary = computed(() => months.value.map((m) => `${m.long} ${m.count}`).join(', '))

const poster = (t: HighlightTitle) => getPosterUrl({ poster_path: t.poster_path })
const day = (iso: string) => new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'long' })
const open = (t: HighlightTitle) => { detailItem.value = { id: t.tmdb_id, media_type: t.media_type, title: t.title, poster_path: t.poster_path } }

const loadFailed = ref(false)
const load = async () => {
  loading.value = true
  loadFailed.value = false
  try {
    stats.value = Number.isInteger(year.value) ? (await getStats(year.value)).data : null
  } catch {
    stats.value = null
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

watch(year, load)
onMounted(() => {
  load()
})
</script>

<style scoped>
.review {
  max-width: 760px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding-bottom: 40px;
}

.back-link {
  color: var(--text-secondary);
  font-size: 0.88rem;
  text-decoration: none;
}

.state {
  padding: 64px 0;
  color: var(--text-secondary);
  text-align: center;
}

.panel {
  padding: 28px;
  border-radius: 16px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
}

.kicker {
  margin-bottom: 10px;
  color: var(--accent);
  font-size: 0.75rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

h2 {
  font-size: clamp(1.3rem, 3.6vw, 1.9rem);
  font-weight: 800;
  line-height: 1.2;
}

.opener {
  padding: 48px 28px;
  border-color: var(--border-accent);
  background:
    radial-gradient(120% 90% at 0% 0%, rgba(240, 169, 59, 0.22), transparent 60%),
    var(--bg-surface);
}

.opener h1 {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 4px 14px;
  line-height: 0.9;
}

.big {
  color: var(--accent);
  font-size: clamp(4.5rem, 16vw, 8.5rem);
  font-weight: 900;
  letter-spacing: -0.04em;
}

.unit {
  font-size: clamp(1.6rem, 5vw, 2.6rem);
  font-weight: 800;
}

.line {
  max-width: 34ch;
  margin-top: 16px;
  color: var(--text-secondary);
  font-size: 1.05rem;
}

.counts {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.counts div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  color: var(--text-secondary);
  font-size: 0.9rem;
}

.num {
  color: var(--text-primary);
  font-family: var(--font-heading);
  font-size: clamp(2rem, 7vw, 3.2rem);
  font-weight: 900;
  line-height: 1;
}

.bookends {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.bookend,
.top button {
  padding: 0;
  border: none;
  background: none;
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.bookend {
  display: flex;
  align-items: center;
  gap: 14px;
}

.bookend img {
  width: 64px;
  aspect-ratio: 2 / 3;
  border-radius: 8px;
  object-fit: cover;
}

.bookend span {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.bookend strong {
  font-size: 1.05rem;
}

.bookend small,
.top small {
  color: var(--text-muted);
}

.months {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 6px;
  height: 140px;
  margin-top: 22px;
}

.month {
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  align-items: center;
  gap: 6px;
}

.bar {
  width: 100%;
  max-width: 28px;
  border-radius: 4px 4px 0 0;
  background: rgba(244, 239, 230, 0.16);
}

.bar.peak {
  background: var(--accent);
}

.label {
  color: var(--text-muted);
  font-size: 0.72rem;
}

.genres {
  display: flex;
  flex-direction: column;
  gap: 10px;
  list-style: none;
}

.genres li {
  display: grid;
  grid-template-columns: 2.2rem minmax(0, 1fr) auto;
  align-items: baseline;
  gap: 10px;
}

.genres .rank {
  color: var(--accent);
  font-family: var(--font-heading);
  font-size: 1.6rem;
  font-weight: 900;
}

.genres .genre {
  font-family: var(--font-heading);
  font-size: clamp(1.3rem, 4vw, 1.8rem);
  font-weight: 800;
}

.genres .count {
  color: var(--text-muted);
  font-size: 0.85rem;
}

.top {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  margin-top: 18px;
  list-style: none;
}

.top button {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
  font-size: 0.82rem;
}

.top img {
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: 8px;
  object-fit: cover;
}

.top .rank {
  position: absolute;
  top: 6px;
  left: 6px;
  min-width: 24px;
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 900;
  text-align: center;
}

.other-years {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.other-years a {
  color: var(--text-secondary);
  font-weight: 700;
}

@media (max-width: 600px) {
  .panel {
    padding: 22px 18px;
  }

  .bookends {
    grid-template-columns: minmax(0, 1fr);
  }

  .top {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
</style>
