<template>
  <div class="stats-page">
    <header class="stats-head">
      <h1>{{ year ? `What you finished in ${year}` : "What you've watched" }}</h1>
      <p v-if="stats && !year && !nothingYet" class="lede">
        {{ stats.total_entries }} titles in your library, {{ stats.by_status.completed || 0 }} of them finished.
      </p>
      <p v-else-if="stats && year" class="lede">
        {{ plural(stats.movies_completed, 'movie') }} and {{ stats.series_completed }} series finished in {{ year }}.
      </p>
      <nav v-if="years.length" class="year-tabs" aria-label="Period">
        <button :class="['year-tab', { active: !year }]" :aria-pressed="!year" @click="load()">All time</button>
        <button
          v-for="y in years"
          :key="y"
          :class="['year-tab', { active: year === y }]"
          :aria-pressed="year === y"
          @click="load(y)"
        >
          {{ y }}
        </button>
      </nav>
    </header>

    <p v-if="loading && !stats" class="state">Loading your stats…</p>
    <LoadFailed v-else-if="error" :title="error" @retry="load(year)" />

    <div v-else-if="nothingYet" class="empty-note">
      <h2>Nothing to count yet</h2>
      <p>Finish a title or tick off an episode in your library, and your hours, ratings and genres add up here.</p>
      <div class="empty-actions">
        <NuxtLink v-if="stats?.total_entries" to="/watchlist" class="btn-primary">Open your library</NuxtLink>
        <NuxtLink v-else to="/" class="btn-primary">Find something to watch</NuxtLink>
      </div>
    </div>

    <template v-else-if="stats">
      <section class="figures" aria-label="Totals">
        <div class="figure">
          <span class="figure-label">Watched</span>
          <span class="figure-value">{{ hours }}<small> h</small></span>
          <span class="figure-note">{{ timeNote }}</span>
        </div>
        <div class="figure">
          <span class="figure-label">Movies finished</span>
          <span class="figure-value">{{ stats.movies_completed }}</span>
          <span class="figure-note">{{ stats.series_completed }} series finished</span>
        </div>
        <div class="figure">
          <span class="figure-label">Episodes</span>
          <span class="figure-value">{{ stats.episodes_watched }}</span>
          <span class="figure-note">{{ year ? 'ticked off that year' : 'across every show' }}</span>
        </div>
        <div class="figure">
          <span class="figure-label">Average rating</span>
          <span class="figure-value">{{ stats.rated_count ? stats.average_rating.toFixed(1) : '–' }}<small> / 10</small></span>
          <span class="figure-note">from {{ plural(stats.rated_count, 'rating') }}</span>
        </div>
      </section>

      <p v-if="!year && (stats.current_streak || stats.longest_streak > 1)" class="streak-line">
        <template v-if="stats.current_streak > 1">{{ stats.current_streak }} days in a row with something watched.</template>
        <template v-else-if="stats.current_streak === 1">You watched something today or yesterday.</template>
        <template v-if="stats.longest_streak > 1"> Longest run: {{ stats.longest_streak }} days.</template>
      </p>
      <NuxtLink v-if="reviewYear" :to="`/review/${reviewYear}`" class="review-link">
        <span>Your {{ reviewYear }} in review</span>
        <span aria-hidden="true">→</span>
      </NuxtLink>

      <div class="panels">
        <section class="panel panel-wide">
          <h2>Finished per month</h2>
          <p class="panel-sub">{{ year ? `Movies and series you finished, January to December ${year}.` : 'Movies and series you finished, last 12 months.' }}</p>
          <div class="bars" role="img" :aria-label="monthSummary">
            <div
              v-for="m in months"
              :key="m.key"
              class="bar-col"
              tabindex="0"
              :aria-label="`${m.long}: ${m.count} finished`"
            >
              <span class="bar" :style="{ height: barHeight(m.count, monthMax) }">
                <span class="bar-value" v-if="m.count && m.count === monthMax">{{ m.count }}</span>
              </span>
              <span class="bar-tip">{{ m.long }} · {{ m.count }} finished</span>
              <span class="bar-label">{{ m.short }}</span>
            </div>
          </div>
          <table class="visually-hidden">
            <caption>Titles finished per month</caption>
            <tr v-for="m in months" :key="m.key"><th scope="row">{{ m.long }}</th><td>{{ m.count }}</td></tr>
          </table>
        </section>

        <section class="panel">
          <h2>How you rate</h2>
          <p class="panel-sub">Ratings rounded up to the whole number.</p>
          <div class="bars bars-tight" role="img" :aria-label="ratingSummary">
            <div
              v-for="(n, i) in stats.rating_distribution"
              :key="i"
              class="bar-col"
              tabindex="0"
              :aria-label="`Rated ${i + 1}: ${n} titles`"
            >
              <span class="bar" :style="{ height: barHeight(n, ratingMax) }">
                <span class="bar-value" v-if="n && n === ratingMax">{{ n }}</span>
              </span>
              <span class="bar-tip">Rated {{ i + 1 }} · {{ n }} titles</span>
              <span class="bar-label">{{ i + 1 }}</span>
            </div>
          </div>
          <table class="visually-hidden">
            <caption>Number of titles per rating</caption>
            <tr v-for="(n, i) in stats.rating_distribution" :key="i"><th scope="row">{{ i + 1 }}</th><td>{{ n }}</td></tr>
          </table>
        </section>

        <section class="panel">
          <template v-if="!year">
            <h2>Library</h2>
            <p class="panel-sub">Every title by its current status.</p>
            <ul class="rows">
              <li v-for="s in statuses" :key="s.key">
                <span class="row-name">{{ s.label }}</span>
                <span class="row-track"><span class="row-fill" :style="{ width: share(s.count, stats.total_entries) }"></span></span>
                <span class="row-count">{{ s.count }}</span>
              </li>
            </ul>
          </template>

          <h2 :class="{ 'panel-gap': !year }">Top genres</h2>
          <p class="panel-sub">{{ year ? `From the titles finished in ${year}.` : 'From what you watched or are watching.' }}</p>
          <ol v-if="stats.top_genres.length" class="genres">
            <li v-for="g in stats.top_genres" :key="g.name">
              <span>{{ g.name }}</span>
              <span class="row-count">{{ g.count }}</span>
            </li>
          </ol>
          <p v-else class="panel-sub">Genres show up once the titles are looked up on TMDB.</p>
        </section>
      </div>

      <p v-if="year" class="footnote">
        A year counts the movies finished in it and the episodes you ticked off in it.
        Episodes ticked off before Cinelog kept episode dates count in the year their
        show was completed.
      </p>
      <p v-if="stats.movies_missing_runtime" class="footnote">
        {{ plural(stats.movies_missing_runtime, 'finished movie') }} without a runtime yet, left out of the hours above.
        They are looked up on TMDB in the background, so the total grows on its own.
      </p>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { UserStats } from '~/composables/useApi'

definePageMeta({ middleware: 'auth' })

useHead({ title: 'Stats · Cinelog' })

const api = useApi()

const stats = ref<UserStats | null>(null)
const loading = ref(true)
const error = ref('')

const hours = computed(() => Math.round(stats.value?.watch_hours || 0))
const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

const timeNote = computed(() => {
  const minutes = stats.value?.watch_minutes || 0
  const total = minutes < 24 * 60 ? `${minutes} minutes in all` : `about ${(minutes / 60 / 24).toFixed(1)} days`
  const rewatches = stats.value?.rewatches || 0
  return rewatches ? `${total}, ${rewatches} ${rewatches === 1 ? 'rewatch' : 'rewatches'} included` : total
})

const monthFmtShort = new Intl.DateTimeFormat('en', { month: 'short' })
const monthFmtLong = new Intl.DateTimeFormat('en', { month: 'long', year: 'numeric' })

const months = computed(() => (stats.value?.completed_by_month || []).map(m => {
  const [y, mo] = m.month.split('-').map(Number)
  const d = new Date(y, mo - 1, 1)
  return { key: m.month, count: m.count, short: monthFmtShort.format(d), long: monthFmtLong.format(d) }
}))
const monthMax = computed(() => Math.max(0, ...months.value.map(m => m.count)))
const ratingMax = computed(() => Math.max(0, ...(stats.value?.rating_distribution || [])))

const monthSummary = computed(() => months.value.map(m => `${m.short} ${m.count}`).join(', '))
const ratingSummary = computed(() => (stats.value?.rating_distribution || []).map((n, i) => `${i + 1}: ${n}`).join(', '))

const statuses = computed(() => {
  const by = stats.value?.by_status || {}
  return [
    { key: 'watching', label: 'Watching' },
    { key: 'completed', label: 'Watched' },
    { key: 'plan_to_watch', label: 'Want to watch' },
    { key: 'on_hold', label: 'On hold' },
    { key: 'dropped', label: 'Dropped' }
  ].map(s => ({ ...s, count: by[s.key] || 0 }))
})

// Bars keep a visible stub at zero so an empty month still reads as a month.
const barHeight = (n: number, max: number) => (max ? `${Math.max((n / max) * 100, n ? 4 : 1.5)}%` : '1.5%')
const share = (n: number, total: number) => (total ? `${(n / total) * 100}%` : '0%')

const year = ref<number | undefined>()
const reviewYear = computed(() => year.value || years.value[0])
const years = ref<number[]>([])
// All time with nothing finished, ticked off or rated: a page of zeros says
// less than a pointer to where the numbers come from.
const nothingYet = computed(() => {
  const s = stats.value
  return !!s && !year.value && s.movies_completed + s.series_completed + s.episodes_watched + s.rated_count === 0
})

const load = async (y?: number) => {
  loading.value = true
  error.value = ''
  try {
    const res = await api.getStats(y)
    stats.value = res.data
    year.value = y
    years.value = res.data.available_years || []
  } catch (e: any) {
    error.value = e?.data?.error || 'Could not load your stats'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
})
</script>

<style scoped>
.stats-page {
  max-width: 1100px;
  margin: 0 auto;
  padding: 40px 24px 80px;
}

.stats-head h1 {
  font-size: clamp(2rem, 4vw, 3rem);
  line-height: 1.05;
}

.lede {
  margin-top: 10px;
  color: var(--text-secondary);
  font-size: 1rem;
}

.year-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 18px;
}

.year-tab {
  background: transparent;
  border: 1px solid var(--border-medium);
  color: var(--text-secondary);
  border-radius: 999px;
  padding: 6px 14px;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
  font-variant-numeric: tabular-nums;
}

.year-tab:hover {
  color: var(--text-primary);
}

.year-tab.active {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.state {
  margin-top: 40px;
  color: var(--text-secondary);
}

.figures {
  margin-top: 36px;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-top: 1px solid var(--border-medium);
  border-bottom: 1px solid var(--border-subtle);
}

.figure {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 20px 20px 22px 0;
}

.figure + .figure {
  padding-left: 20px;
  border-left: 1px solid var(--border-subtle);
}

.figure-label {
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--text-muted);
}

.figure-value {
  font-family: var(--font-heading);
  font-size: 2.6rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.05;
  font-variant-numeric: tabular-nums;
}

.figure-value small {
  font-family: var(--font-body);
  font-size: 0.95rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.figure-note {
  font-size: 0.82rem;
  color: var(--text-secondary);
}

.panels {
  margin-top: 28px;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.panel {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 22px 22px 18px;
  min-width: 0;
}

.panel-wide {
  grid-column: 1 / -1;
}

.panel h2 {
  font-size: 1.25rem;
}

.panel-gap {
  margin-top: 26px;
}

.panel-sub {
  margin-top: 4px;
  font-size: 0.82rem;
  color: var(--text-muted);
}

.bars {
  margin-top: 18px;
  padding-top: 20px;
  height: 200px;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
  gap: 2px;
  border-bottom: 1px solid var(--border-medium);
}

.bars-tight {
  height: 170px;
}

.bar-col {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  align-items: center;
  height: 100%;
  outline: none;
  cursor: default;
}

.bar {
  position: relative;
  width: min(70%, 34px);
  background: var(--accent);
  border-radius: 4px 4px 0 0;
  transition: filter 0.15s ease;
}

/* Sits above the bar without taking height from the column, so bar heights stay proportional. */
.bar-value {
  position: absolute;
  bottom: calc(100% + 4px);
  left: 50%;
  transform: translateX(-50%);
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
}

.bar-label {
  position: absolute;
  bottom: -22px;
  font-size: 0.7rem;
  color: var(--text-muted);
}

.bar-tip {
  position: absolute;
  bottom: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
  padding: 5px 8px;
  border-radius: 5px;
  background: var(--bg-surface-hover);
  border: 1px solid var(--border-medium);
  color: var(--text-primary);
  font-size: 0.75rem;
  white-space: nowrap;
  pointer-events: none;
  display: none;
  z-index: 2;
}

/* Tips on the outer bars open inwards so they stay on screen. */
.bar-col:nth-child(-n + 2) .bar-tip {
  left: 0;
  transform: none;
}

.bar-col:nth-last-child(-n + 2) .bar-tip {
  left: auto;
  right: 0;
  transform: none;
}

.bar-col:hover .bar,
.bar-col:focus-visible .bar {
  filter: brightness(1.15);
}

.bar-col:hover .bar-tip,
.bar-col:focus-visible .bar-tip {
  display: block;
}

.bar-col:focus-visible .bar-label {
  color: var(--accent);
}

.panel > .bars {
  margin-bottom: 26px;
}

.rows,
.genres {
  list-style: none;
  margin-top: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rows li {
  display: grid;
  grid-template-columns: 7.5rem minmax(0, 1fr) 2.5rem;
  align-items: center;
  gap: 12px;
  font-size: 0.88rem;
}

.row-name {
  color: var(--text-secondary);
}

.row-track {
  height: 8px;
  border-radius: 4px;
  background: var(--bg-surface-hover);
  overflow: hidden;
}

.row-fill {
  display: block;
  height: 100%;
  background: var(--accent);
  border-radius: 4px;
}

.row-count {
  text-align: right;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.genres li {
  display: flex;
  justify-content: space-between;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-subtle);
  font-size: 0.92rem;
}

.footnote {
  margin-top: 22px;
  font-size: 0.82rem;
  color: var(--text-muted);
  max-width: 62ch;
}

@media (max-width: 760px) {
  .stats-page {
    padding: 28px 16px 60px;
  }

  .figures {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .figure:nth-child(3) {
    padding-left: 0;
    border-left: none;
  }

  .figure:nth-child(n + 3) {
    border-top: 1px solid var(--border-subtle);
  }

  .figure-value {
    font-size: 2rem;
  }

  .panels {
    grid-template-columns: minmax(0, 1fr);
  }

  .bar-label {
    font-size: 0.62rem;
  }
}

.streak-line {
  margin-top: 16px;
  color: var(--text-secondary);
  font-size: 0.9rem;
}

.review-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 20px;
  padding: 16px 20px;
  border-radius: 12px;
  border: 1px solid var(--border-accent);
  background: linear-gradient(100deg, rgba(240, 169, 59, 0.16), rgba(240, 169, 59, 0.02) 70%);
  color: var(--text-primary);
  font-family: var(--font-heading);
  font-size: 1.1rem;
  font-weight: 800;
  text-decoration: none;
}

.review-link:hover {
  border-color: var(--accent);
}
</style>
