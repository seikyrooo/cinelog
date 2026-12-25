<template>
  <section class="diary" aria-labelledby="diary-title">
    <header class="diary-head">
      <div>
        <h2 id="diary-title">{{ monthLabel }}</h2>
        <p class="sub">{{ summary }}</p>
      </div>
      <div class="month-nav">
        <button class="btn-secondary" aria-label="Previous month" @click="step(-1)">←</button>
        <button class="btn-secondary" :disabled="isCurrentMonth" aria-label="Next month" @click="step(1)">→</button>
      </div>
    </header>

    <p v-if="loading" class="empty">Loading…</p>
    <LoadFailed v-else-if="failed" :title="`Could not load ${monthLabel}`" @retry="load" />
    <p v-else-if="!days.length" class="empty">
      Nothing logged in {{ monthLabel }}. Ticked episodes, finished titles and rewatches show up here.
    </p>

    <div v-for="day in days" :key="day.date" class="day">
      <h3 class="day-label">{{ dayLabel(day.date) }}</h3>
      <button
        v-for="item in day.items"
        :key="`${item.kind}-${item.entry_id}`"
        class="row surface"
        @click="emit('open', { id: item.tmdb_id, media_type: item.media_type, title: item.title, poster_path: item.poster_path })"
      >
        <img :src="posterOf(item)" alt="" loading="lazy" @error="onImageError" />
        <span class="row-text">
          <strong>{{ item.title }}</strong>
          <span>{{ describe(item) }}</span>
        </span>
        <span v-if="item.rating && item.kind !== 'episodes'" class="rating">★ {{ item.rating }}</span>
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { DiaryDay, DiaryItem } from '~/composables/useApi'

// What the user watched, one month at a time.
const emit = defineEmits<{ open: [title: any] }>()

const { getDiary } = useApi()
const { getPosterUrl, onImageError } = useFormatters()

const monthKey = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
const month = ref(monthKey(new Date()))
const days = ref<DiaryDay[]>([])
const loading = ref(true)

const isCurrentMonth = computed(() => month.value >= monthKey(new Date()))
const monthLabel = computed(() => {
  const [y, m] = month.value.split('-').map(Number)
  return new Date(y, m - 1, 1).toLocaleDateString('en-GB', { month: 'long', year: 'numeric' })
})

const summary = computed(() => {
  let episodes = 0
  let movies = 0
  let shows = 0
  for (const day of days.value) {
    for (const item of day.items) {
      if (item.kind === 'episodes') episodes += item.episodes || 0
      else if (item.media_type === 'movie') movies++
      else shows++
    }
  }
  const parts = [
    episodes && `${episodes} ${episodes === 1 ? 'episode' : 'episodes'}`,
    movies && `${movies} ${movies === 1 ? 'movie' : 'movies'}`,
    shows && `${shows} series finished`
  ].filter(Boolean)
  return parts.length ? parts.join(', ') : 'A month of what you watched'
})

// Paging through months can outrun the API; only the month shown last may
// fill the list.
const failed = ref(false)
let run = 0
const load = async () => {
  const current = ++run
  loading.value = true
  failed.value = false
  try {
    const res = await getDiary(month.value)
    if (current === run) days.value = res.days
  } catch {
    if (current !== run) return
    days.value = []
    failed.value = true
  } finally {
    if (current === run) loading.value = false
  }
}

const step = (delta: number) => {
  const [y, m] = month.value.split('-').map(Number)
  month.value = monthKey(new Date(y, m - 1 + delta, 1))
  load()
}

const dayLabel = (date: string) => {
  const [y, m, d] = date.split('-').map(Number)
  return new Date(y, m - 1, d).toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long' })
}

const describe = (item: DiaryItem) => {
  if (item.kind === 'episodes') return item.episodes === 1 ? '1 episode' : `${item.episodes} episodes`
  if (item.kind === 'rewatch') return 'Watched again'
  return item.media_type === 'tv' ? 'Finished the series' : 'Watched'
}

const posterOf = (item: DiaryItem) => getPosterUrl({ poster_path: item.poster_path })

onMounted(load)
</script>

<style scoped>
.diary {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.diary-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12px;
}

.diary-head h2 {
  font-size: 1.3rem;
  font-weight: 800;
}

.sub {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 0.88rem;
}

.month-nav {
  display: flex;
  gap: 6px;
}

.month-nav button {
  min-width: 40px;
}

.empty {
  padding: 32px 0;
  color: var(--text-secondary);
  text-align: center;
}

.day {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.day-label {
  color: var(--text-muted);
  font-size: 0.78rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px;
  border-radius: 10px;
  border: 1px solid var(--border-subtle);
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.row:hover {
  border-color: var(--accent);
}

.row img {
  width: 40px;
  height: 60px;
  border-radius: 6px;
  object-fit: cover;
  flex-shrink: 0;
}

.row-text {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.row-text strong {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-text span {
  color: var(--text-secondary);
  font-size: 0.85rem;
}

.rating {
  color: var(--accent-star);
  font-size: 0.85rem;
  font-weight: 700;
}
</style>
