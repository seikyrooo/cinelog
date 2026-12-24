<template>
  <div class="universe-page">
    <NuxtLink to="/" class="back-link">← Explore</NuxtLink>

    <div v-if="loading" class="state">Loading…</div>
    <div v-else-if="error" class="state">{{ error }}</div>

    <template v-else-if="universe">
      <header class="universe-head">
        <div>
          <h1>{{ universe.name }}</h1>
          <p class="lede">{{ universe.description }}</p>
          <p class="counts">
            {{ universe.items.length }} titles
            <template v-if="authStore.isAuth"> · {{ savedCount }} in your library</template>
          </p>
        </div>
        <button v-if="authStore.isAuth" class="btn-secondary" :disabled="savingCollection" @click="saveAsCollection">
          {{ savedCollectionId ? 'Saved to collections' : 'Save as a collection' }}
        </button>
      </header>

      <div v-if="hasBothTypes" class="type-tabs" role="tablist" aria-label="Show">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          role="tab"
          :aria-selected="typeFilter === tab.value"
          :class="['type-tab', { active: typeFilter === tab.value }]"
          @click="typeFilter = tab.value"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="poster-grid">
        <PosterCard
          v-for="item in shown"
          :key="`${item.media_type}-${item.id}`"
          :item="item"
          :entry="library.statusOf(item)"
          :quick-add="authStore.isAuth"
          @open="detailItem = $event"
          @add="quickSave"
        />
      </div>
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

const route = useRoute()
const authStore = useAuthStore()
const library = useLibraryStatus()
const { createCollection } = useApi()

const universe = ref<any>(null)
const loading = ref(true)
const error = ref('')
const detailItem = ref<any>(null)
const typeFilter = ref<'all' | 'movie' | 'tv'>('all')
const savingCollection = ref(false)
const savedCollectionId = ref<number | null>(null)
const toast = ref('')

const tabs = [
  { value: 'all', label: 'All' },
  { value: 'movie', label: 'Movies' },
  { value: 'tv', label: 'Series' }
] as const

const hasBothTypes = computed(() => {
  const types = new Set((universe.value?.items || []).map((i: any) => i.media_type))
  return types.size > 1
})

const shown = computed(() => {
  const items = universe.value?.items || []
  return typeFilter.value === 'all' ? items : items.filter((i: any) => i.media_type === typeFilter.value)
})

const savedCount = computed(() => (universe.value?.items || []).filter((i: any) => library.statusOf(i)).length)

const quickSave = async (item: any) => {
  try {
    await library.quickSave(item)
    showToast(`Saved to Want to watch: ${item.title || item.name}`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save it.')
  }
}

const showToast = (message: string) => {
  toast.value = message
  setTimeout(() => { toast.value = '' }, 3000)
}

const saveAsCollection = async () => {
  if (savedCollectionId.value) {
    navigateTo(`/collections/${savedCollectionId.value}`)
    return
  }
  savingCollection.value = true
  try {
    const res = await createCollection({
      name: universe.value.name,
      description: universe.value.description,
      items: universe.value.items
    })
    savedCollectionId.value = res.data.id
    showToast(`Saved "${universe.value.name}" with ${res.data.count} titles.`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save the collection.')
  } finally {
    savingCollection.value = false
  }
}

onMounted(async () => {
  authStore.initAuth()
  try {
    const [res] = await Promise.all([
      $fetch<any>(useApiUrl(`/api/universes/${route.params.slug}`)),
      library.load()
    ])
    universe.value = res.data
    useHead({ title: `${res.data.name} · Cinelog` })
  } catch (err: any) {
    error.value = err?.statusCode === 404 ? 'There is no universe with this name.' : 'Could not load this universe from TMDB. Try again later.'
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.universe-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding-bottom: 40px;
}

.back-link {
  align-self: flex-start;
  color: var(--text-secondary);
  font-size: 0.85rem;
  text-decoration: none;
}

.back-link:hover {
  color: var(--accent);
}

.universe-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.universe-head h1 {
  font-size: clamp(1.8rem, 4vw, 2.6rem);
  font-weight: 800;
  letter-spacing: -0.02em;
}

.lede {
  margin-top: 4px;
  color: var(--text-secondary);
}

.counts {
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.type-tabs {
  display: flex;
  gap: 6px;
}

.type-tab {
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: transparent;
  color: var(--text-secondary);
  font-weight: 600;
  cursor: pointer;
}

.type-tab.active {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.poster-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 16px;
}

.state {
  padding: 60px 0;
  text-align: center;
  color: var(--text-secondary);
}

.toast {
  position: fixed;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 3000;
  padding: 10px 16px;
  border-radius: 8px;
  background: var(--bg-surface);
  border: 1px solid var(--border-accent);
  color: var(--text-primary);
  font-size: 0.88rem;
}

@media (max-width: 600px) {
  .poster-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}
</style>
