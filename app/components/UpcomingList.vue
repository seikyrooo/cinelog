<template>
  <section class="upcoming" aria-labelledby="upcoming-title">
    <header class="upcoming-head">
      <div>
        <h2 id="upcoming-title">Coming up</h2>
        <p class="sub">New episodes of your shows and release dates of movies you want to watch.</p>
      </div>
      <div class="head-actions">
        <button class="btn-secondary" :disabled="syncing" @click="emit('sync')">
          {{ syncing ? 'Checking…' : 'Check air dates' }}
        </button>
        <button v-if="dated.length" class="btn-secondary" @click="downloadCalendar">Add to calendar (.ics)</button>
      </div>
    </header>

    <p v-if="!dated.length && !returning.length" class="empty">
      Nothing announced yet. Air dates show up here as soon as TMDB has them.
    </p>

    <div v-for="group in groups" :key="group.date" class="day">
      <h3 :class="['day-label', { soon: group.soon }]">{{ group.label }}</h3>
      <button v-for="row in group.rows" :key="row.entry.id" class="row surface" @click="emit('open', row.entry)">
        <img :src="getPosterUrl(row.entry)" alt="" loading="lazy" @error="onImageError" />
        <span class="row-text">
          <strong>{{ row.entry.movie?.title }}</strong>
          <span>{{ row.what }}</span>
        </span>
      </button>
    </div>

    <div v-if="returning.length" class="day">
      <h3 class="day-label">Returning, no date yet</h3>
      <button v-for="entry in returning" :key="entry.id" class="row surface" @click="emit('open', entry)">
        <img :src="getPosterUrl(entry)" alt="" loading="lazy" @error="onImageError" />
        <span class="row-text">
          <strong>{{ entry.movie?.title }}</strong>
          <span>{{ entry.movie?.media_status }}</span>
        </span>
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
// What is coming for the titles in the library, grouped by day, and the same
// dates as an .ics file for a calendar app.
const props = defineProps<{ entries: any[]; syncing?: boolean }>()
const emit = defineEmits<{ open: [entry: any]; sync: [] }>()

const { getPosterUrl, onImageError } = useFormatters()

const today = () => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const dated = computed(() => {
  const from = today()
  const rows: { date: string; entry: any; what: string }[] = []
  for (const entry of props.entries) {
    const m = entry.movie || {}
    if (m.media_type === 'tv' && m.next_air_date && m.next_air_date >= from && entry.status !== 'dropped') {
      rows.push({ date: m.next_air_date, entry, what: m.next_episode_name ? `New episode: ${m.next_episode_name}` : 'New episode' })
    }
    if (m.media_type === 'movie' && m.release_date && m.release_date > from && entry.status !== 'completed') {
      rows.push({ date: m.release_date, entry, what: 'Release' })
    }
  }
  return rows.sort((a, b) => a.date.localeCompare(b.date))
})

const returning = computed(() => props.entries.filter((entry) => {
  const m = entry.movie || {}
  return m.media_type === 'tv' && !(m.next_air_date && m.next_air_date >= today()) && entry.status !== 'dropped' &&
    ['Returning Series', 'In Production', 'Planned'].includes(m.media_status)
}))

const dayLabel = (date: string) => {
  const [y, mo, d] = date.split('-').map(Number)
  const day = new Date(y, mo - 1, d)
  const now = new Date()
  now.setHours(0, 0, 0, 0)
  const diff = Math.round((day.getTime() - now.getTime()) / 86400000)
  if (diff === 0) return { label: 'Today', soon: true }
  if (diff === 1) return { label: 'Tomorrow', soon: true }
  const opts: Intl.DateTimeFormatOptions = diff < 7
    ? { weekday: 'long', day: 'numeric', month: 'long' }
    : { day: 'numeric', month: 'long', year: day.getFullYear() === now.getFullYear() ? undefined : 'numeric' }
  return { label: day.toLocaleDateString('en-GB', opts), soon: diff < 7 }
}

const groups = computed(() => {
  const out: { date: string; label: string; soon: boolean; rows: typeof dated.value }[] = []
  for (const row of dated.value) {
    let group = out[out.length - 1]
    if (!group || group.date !== row.date) {
      group = { date: row.date, ...dayLabel(row.date), rows: [] }
      out.push(group)
    }
    group.rows.push(row)
  }
  return out
})

// All-day events; the UID keeps a re-import from adding the same date twice.
const downloadCalendar = () => {
  const esc = (s: string) => s.replace(/[\\,;]/g, (c) => `\\${c}`).replace(/\n/g, '\\n')
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace(/\.\d+/, '')
  const lines = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//Cinelog//Upcoming//EN', 'CALSCALE:GREGORIAN']
  for (const row of dated.value) {
    const start = row.date.replace(/-/g, '')
    const [y, m, d] = row.date.split('-').map(Number)
    const next = new Date(Date.UTC(y, m - 1, d + 1)).toISOString().slice(0, 10).replace(/-/g, '')
    lines.push(
      'BEGIN:VEVENT',
      `UID:cinelog-${row.entry.movie?.media_type}-${row.entry.movie?.tmdb_id}-${start}`,
      `DTSTAMP:${stamp}`,
      `DTSTART;VALUE=DATE:${start}`,
      `DTEND;VALUE=DATE:${next}`,
      `SUMMARY:${esc(`${row.entry.movie?.title}: ${row.what}`)}`,
      'END:VEVENT'
    )
  }
  lines.push('END:VCALENDAR')
  const url = URL.createObjectURL(new Blob([lines.join('\r\n')], { type: 'text/calendar' }))
  const a = document.createElement('a')
  a.href = url
  a.download = 'cinelog-upcoming.ics'
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
.upcoming {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.upcoming-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.upcoming-head h2 {
  font-size: 1.3rem;
  font-weight: 800;
}

.sub {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 0.88rem;
}

.head-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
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

.day-label.soon {
  color: var(--accent);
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
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
