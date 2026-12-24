<template>
  <div class="person-page">
    <div v-if="loading" class="person-hero" aria-busy="true">
      <div class="person-photo sk"></div>
      <div class="hero-text">
        <div class="sk sk-title"></div>
        <div class="sk sk-line"></div>
        <div class="sk sk-line"></div>
      </div>
    </div>

    <div v-else-if="!person" class="missing">
      <h1>Person not found</h1>
      <p>TMDB has no one under this link, or it could not be reached.</p>
      <NuxtLink to="/" class="btn-secondary">Back to Explore</NuxtLink>
    </div>

    <template v-else>
      <header class="person-hero">
        <img v-if="person.profile_path" :src="`https://image.tmdb.org/t/p/w342${person.profile_path}`" :alt="person.name" class="person-photo" />
        <div v-else class="person-photo initials" aria-hidden="true">{{ initials }}</div>

        <div class="hero-text">
          <h1>{{ person.name }}</h1>
          <p class="facts">
            <span v-for="(f, n) in facts" :key="n">{{ f }}</span>
          </p>
        </div>

        <div class="hero-more">
          <p v-if="person.biography" :class="['bio', { open: bioOpen }]">{{ person.biography }}</p>
          <button v-if="person.biography.length > 420" class="more" @click="bioOpen = !bioOpen">
            {{ bioOpen ? 'Show less' : 'Read more' }}
          </button>
          <p v-if="loggedCount" class="logged">
            You have <strong>{{ loggedCount }}</strong> of {{ firstName }}'s titles in your library.
          </p>
        </div>
      </header>

      <TitleShelf
        v-if="knownFor.length"
        id="known-for"
        title="Known for"
        :items="knownFor"
        :status-of="library.statusOf"
        :quick-add="authStore.isAuth"
        @open="open"
        @add="quickAdd"
      />

      <section class="filmography" aria-labelledby="filmography-title">
        <div class="film-head">
          <h2 id="filmography-title">Filmography</h2>
          <div class="film-controls">
            <div v-if="departments.length > 1" v-lens class="segmented glass" role="tablist" aria-label="Department">
              <button
                v-for="d in departments"
                :key="d.name"
                role="tab"
                :aria-selected="dept === d.name"
                :class="{ active: dept === d.name }"
                @click="dept = d.name"
              >
                {{ d.name }} <span>{{ d.count }}</span>
              </button>
            </div>
            <div v-if="hasBothTypes" v-lens class="segmented glass" role="tablist" aria-label="Type">
              <button
                v-for="t in types"
                :key="t.value"
                role="tab"
                :aria-selected="type === t.value"
                :class="{ active: type === t.value }"
                @click="type = t.value"
              >
                {{ t.label }}
              </button>
            </div>
          </div>
        </div>

        <ol class="film-list">
          <li v-for="group in byYear" :key="group.year" class="film-year">
            <span class="year">{{ group.year }}</span>
            <ul>
              <li v-for="c in group.items" :key="`${c.media_type}-${c.id}`" class="film-row">
                <button class="row-main" @click="open(c)">
                  <img :src="getPosterUrl(c)" alt="" loading="lazy" @error="onImageError" />
                  <span class="row-text">
                    <strong>{{ c.title }}</strong>
                    <span>{{ roleLine(c) }}</span>
                  </span>
                </button>
                <span v-if="library.statusOf(c)" class="row-status">{{ entryLabel(library.statusOf(c)) }}</span>
                <button
                  v-else-if="authStore.isAuth"
                  class="row-add"
                  :aria-label="`Save ${c.title} as want to watch`"
                  @click="quickAdd(c)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
                </button>
                <span v-if="c.vote_average" class="row-score">★ {{ c.vote_average.toFixed(1) }}</span>
              </li>
            </ul>
          </li>
        </ol>
      </section>
    </template>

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
    <div v-if="toast" class="toast" role="status">{{ toast }}</div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import type { Person, PersonCredit } from '~/composables/useApi'

const route = useRoute()
const authStore = useAuthStore()
const library = useLibraryStatus()
const { getPerson } = useApi()
const { getPosterUrl, onImageError, entryLabel } = useFormatters()
const setAmbient = useAmbient()

const person = ref<Person | null>(null)
const loading = ref(true)
const bioOpen = ref(false)
const dept = ref('')
const type = ref<'all' | 'movie' | 'tv'>('all')
const detailItem = ref<any>(null)

useHead(() => ({ title: person.value ? `${person.value.name} · Cinelog` : 'Cinelog' }))

const credits = computed<PersonCredit[]>(() => person.value?.credits || [])
const initials = computed(() => (person.value?.name || '').split(' ').map((w) => w[0]).slice(0, 2).join(''))
const firstName = computed(() => (person.value?.name || '').split(' ')[0])

const longDate = (iso: string) =>
  new Date(`${iso}T12:00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' })

const yearsBetween = (from: string, to?: string) => {
  const a = new Date(from)
  const b = to ? new Date(to) : new Date()
  let years = b.getFullYear() - a.getFullYear()
  if (b.getMonth() < a.getMonth() || (b.getMonth() === a.getMonth() && b.getDate() < a.getDate())) years--
  return years
}

const facts = computed(() => {
  const p = person.value
  if (!p) return []
  const out: string[] = []
  if (p.known_for_department) out.push(p.known_for_department === 'Acting' ? 'Actor' : p.known_for_department)
  if (p.birthday) {
    out.push(p.deathday
      ? `${longDate(p.birthday)} to ${longDate(p.deathday)} (aged ${yearsBetween(p.birthday, p.deathday)})`
      : `Born ${longDate(p.birthday)} (age ${yearsBetween(p.birthday)})`)
  }
  if (p.place_of_birth) out.push(p.place_of_birth)
  return out
})

// Departments by number of titles, the one TMDB knows them for first.
const departments = computed(() => {
  const counts: Record<string, number> = {}
  for (const c of credits.value) for (const d of c.departments) counts[d] = (counts[d] || 0) + 1
  const known = person.value?.known_for_department
  return Object.entries(counts)
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) => (b.name === known ? 1 : 0) - (a.name === known ? 1 : 0) || b.count - a.count)
})

const inDept = computed(() => credits.value.filter((c) => c.departments.includes(dept.value)))
const hasBothTypes = computed(() => inDept.value.some((c) => c.media_type === 'tv') && inDept.value.some((c) => c.media_type === 'movie'))
const types = [
  { value: 'all', label: 'All' },
  { value: 'movie', label: 'Movies' },
  { value: 'tv', label: 'Series' },
] as const

const shown = computed(() => inDept.value.filter((c) => type.value === 'all' || c.media_type === type.value))

const byYear = computed(() => {
  const groups: { year: string; items: PersonCredit[] }[] = []
  for (const c of shown.value) {
    const year = c.release_date ? c.release_date.slice(0, 4) : 'No date'
    const last = groups[groups.length - 1]
    if (last && last.year === year) last.items.push(c)
    else groups.push({ year, items: [c] })
  }
  return groups
})

// The best-known titles in their main department, by number of TMDB votes.
const knownFor = computed(() =>
  [...(inDept.value.length ? inDept.value : credits.value)]
    .filter((c) => c.poster_path)
    .sort((a, b) => (b.vote_count || 0) - (a.vote_count || 0))
    .slice(0, 12)
)

const loggedCount = computed(() => credits.value.filter((c) => library.statusOf(c)).length)

const roleLine = (c: PersonCredit) => {
  if (dept.value === 'Acting') {
    const as = c.character ? `as ${c.character}` : 'Cast'
    return c.media_type === 'tv' && c.episodes ? `${as} · ${c.episodes} ${c.episodes === 1 ? 'episode' : 'episodes'}` : as
  }
  return c.jobs.join(', ')
}

const open = (c: any) => {
  detailItem.value = { ...c, name: c.title }
}

const toast = ref('')
let toastTimer: ReturnType<typeof setTimeout> | undefined
const showToast = (message: string) => {
  toast.value = message
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toast.value = '' }, 3000)
}

const quickAdd = async (c: any) => {
  try {
    library.remember(await library.quickSave(c))
    showToast(`Saved to Want to watch: ${c.title}`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save it.')
  }
}

const load = async () => {
  loading.value = true
  person.value = null
  bioOpen.value = false
  try {
    person.value = (await getPerson(String(route.params.id))).data
    dept.value = departments.value[0]?.name || 'Acting'
    const lead = knownFor.value.find((c) => c.backdrop_path)
    const photo = person.value.profile_path
    setAmbient(lead ? `https://image.tmdb.org/t/p/w300${lead.backdrop_path}` : photo ? `https://image.tmdb.org/t/p/w185${photo}` : '')
  } catch {
    person.value = null
  } finally {
    loading.value = false
  }
}

watch(dept, () => { type.value = 'all' })
watch(() => route.params.id, () => {
  detailItem.value = null
  load()
})

onMounted(() => {
  authStore.initAuth()
  library.load()
  load()
})
</script>

<style scoped>
.person-page {
  display: flex;
  flex-direction: column;
  gap: 44px;
  max-width: 1080px;
  margin: 0 auto;
  width: 100%;
  padding-top: 16px;
}

.person-hero {
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  grid-template-areas:
    'photo text'
    'photo more';
  grid-template-rows: auto 1fr;
  column-gap: 36px;
  align-items: start;
}

.person-photo {
  grid-area: photo;
}

.hero-text {
  grid-area: text;
}

.hero-more {
  grid-area: more;
}

.person-photo {
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: 22px;
  object-fit: cover;
  background: var(--bg-surface);
  box-shadow: 0 24px 50px rgba(0, 0, 0, 0.5);
}

.person-photo.initials {
  display: grid;
  place-items: center;
  color: var(--accent);
  font-family: var(--font-heading);
  font-size: 3rem;
  font-weight: 800;
}

.hero-text h1 {
  font-size: clamp(2.2rem, 5.5vw, 3.8rem);
  line-height: 1;
  letter-spacing: -0.035em;
  text-wrap: balance;
}

.facts {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 0;
  margin-top: 14px;
  color: var(--text-secondary);
  font-size: 0.92rem;
}

.facts span:not(:last-child)::after {
  content: '·';
  margin: 0 8px;
  color: var(--text-muted);
}

.bio {
  max-width: 68ch;
  margin-top: 18px;
  color: var(--text-primary);
  font-size: 0.98rem;
  line-height: 1.65;
  white-space: pre-line;
  display: -webkit-box;
  -webkit-line-clamp: 5;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.bio.open {
  display: block;
}

.more {
  margin-top: 6px;
  padding: 0;
  border: none;
  background: none;
  color: var(--accent);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 700;
  cursor: pointer;
}

.logged {
  margin-top: 18px;
  color: var(--text-secondary);
  font-size: 0.9rem;
}

.logged strong {
  color: var(--accent);
}

/* Filmography */
.film-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 18px;
}

.film-head h2 {
  font-size: 1.5rem;
  letter-spacing: -0.02em;
}

.film-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  max-width: 100%;
}

.segmented {
  display: flex;
  gap: 2px;
  max-width: 100%;
  padding: 4px;
  border-radius: var(--radius-control);
  overflow-x: auto;
  scrollbar-width: none;
}

.segmented button {
  flex-shrink: 0;
  padding: 7px 14px;
  border: none;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.84rem;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.2s ease;
}

.segmented button span {
  margin-left: 3px;
  color: var(--text-muted);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.segmented button.active,
.segmented button:hover {
  color: var(--text-primary);
}

.film-list {
  list-style: none;
}

.film-year {
  display: grid;
  grid-template-columns: 76px minmax(0, 1fr);
  gap: 16px;
  padding: 14px 0;
  border-top: 1px solid var(--border-subtle);
}

.year {
  padding-top: 14px;
  color: var(--text-muted);
  font-family: var(--font-heading);
  font-size: 1.05rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.film-year ul {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.film-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 6px 8px 6px 6px;
  border-radius: 14px;
  transition: background 0.2s ease;
}

.film-row:hover {
  background: rgba(255, 255, 255, 0.04);
}

.row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 0;
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.row-main img {
  flex-shrink: 0;
  width: 44px;
  aspect-ratio: 2 / 3;
  border-radius: 8px;
  object-fit: cover;
  background: var(--bg-surface);
}

.row-text {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.row-text strong {
  color: var(--text-primary);
  font-size: 0.96rem;
  line-height: 1.3;
}

.row-main:hover strong {
  color: var(--accent);
}

.row-text span {
  color: var(--text-muted);
  font-size: 0.82rem;
  line-height: 1.35;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-status {
  flex-shrink: 0;
  padding: 4px 10px;
  border-radius: var(--radius-control);
  background: rgba(240, 169, 59, 0.14);
  color: var(--accent);
  font-size: 0.72rem;
  font-weight: 800;
  white-space: nowrap;
}

.row-add {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.06);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.1);
  color: var(--text-secondary);
  cursor: pointer;
}

.row-add:hover {
  background: var(--accent);
  color: var(--accent-ink);
}

.row-add svg {
  width: 15px;
  height: 15px;
}

.row-score {
  flex-shrink: 0;
  width: 52px;
  color: var(--accent-star);
  font-size: 0.82rem;
  font-weight: 700;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

/* Loading and missing */
.sk {
  border-radius: 10px;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0.09), rgba(255, 255, 255, 0.04));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}

.sk-title {
  width: 60%;
  height: 48px;
  margin-bottom: 18px;
}

.sk-line {
  height: 14px;
  margin-bottom: 10px;
}

@keyframes shimmer {
  from { background-position: 100% 0; }
  to { background-position: -100% 0; }
}

.missing {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  padding: 40px 0;
}

.missing p {
  color: var(--text-secondary);
}

@media (max-width: 700px) {
  .person-page {
    gap: 32px;
    padding-top: 4px;
  }

  .person-hero {
    grid-template-columns: 104px minmax(0, 1fr);
    grid-template-areas:
      'photo text'
      'more more';
    grid-template-rows: auto auto;
    column-gap: 18px;
    align-items: center;
  }

  .hero-text h1 {
    font-size: 2rem;
  }

  .facts {
    flex-direction: column;
    margin-top: 8px;
    font-size: 0.84rem;
  }

  .facts span::after {
    display: none;
  }

  .bio {
    margin-top: 20px;
  }

  .person-photo {
    border-radius: 16px;
  }

  .film-year {
    grid-template-columns: 1fr;
    gap: 4px;
  }

  .year {
    padding-top: 4px;
  }

  .row-score {
    display: none;
  }
}
</style>
