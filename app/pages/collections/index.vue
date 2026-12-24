<template>
  <div class="collections-page">
    <header class="page-head">
      <div>
        <h1>Collections</h1>
        <p class="lede">Lists of titles apart from your watchlist: a marathon plan, a genre, films to show a friend.</p>
      </div>
      <button v-if="!creating" class="btn-primary" @click="creating = true">New collection</button>
    </header>

    <form v-if="creating" class="create-form surface" @submit.prevent="create">
      <label>
        Name
        <input v-model="form.name" maxlength="80" required placeholder="Christmas films" />
      </label>
      <label>
        Description <span class="optional">optional</span>
        <textarea v-model="form.description" maxlength="500" rows="2" />
      </label>
      <label class="check">
        <input v-model="form.is_public" type="checkbox" />
        Show it on my public profile
      </label>
      <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>
      <div class="form-actions">
        <button type="submit" class="btn-primary" :disabled="saving || !form.name.trim()">Create</button>
        <button type="button" class="btn-secondary" @click="creating = false">Cancel</button>
      </div>
    </form>

    <div v-if="loading" class="state">Loading…</div>
    <LoadFailed v-else-if="loadFailed" title="Could not load your collections" @retry="load" />
    <section v-else-if="!collections.length" class="empty">
      <p class="state">No collections yet. Start one, or open a universe below and save it as a ready-made list.</p>
      <div v-if="universes.length" class="universe-grid">
        <UniverseCard v-for="u in universes" :key="u.slug" :universe="u" />
      </div>
    </section>
    <div v-else class="collection-grid">
      <CollectionCard v-for="c in collections" :key="c.id" :collection="c" show-visibility />
    </div>
  </div>
</template>

<script setup lang="ts">
import type { CollectionSummary } from '~/composables/useApi'

definePageMeta({ middleware: 'auth' })

useHead({ title: 'Collections · Cinelog' })

const { getMyCollections, createCollection } = useApi()
const universes = ref<any[]>([])

const collections = ref<CollectionSummary[]>([])
const loading = ref(true)
const creating = ref(false)
const saving = ref(false)
const formError = ref('')
const form = ref({ name: '', description: '', is_public: true })

const create = async () => {
  saving.value = true
  formError.value = ''
  try {
    const res = await createCollection(form.value)
    navigateTo(`/collections/${res.data.id}`)
  } catch (err: any) {
    formError.value = err?.data?.error || 'Could not create the collection.'
  } finally {
    saving.value = false
  }
}

const loadFailed = ref(false)
const load = async () => {
  loading.value = true
  loadFailed.value = false
  try {
    collections.value = (await getMyCollections()).data
  } catch {
    loadFailed.value = true
    return
  } finally {
    loading.value = false
  }
  if (!collections.value.length) {
    const res: any = await $fetch(useApiUrl('/api/universes')).catch(() => null)
    universes.value = res?.data || []
  }
}
onMounted(load)
</script>

<style scoped>
.collections-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding-bottom: 40px;
}

.page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.page-head h1 {
  font-size: clamp(1.8rem, 4vw, 2.4rem);
  font-weight: 800;
  letter-spacing: -0.02em;
}

.lede {
  margin-top: 4px;
  max-width: 60ch;
  color: var(--text-secondary);
}

.create-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 520px;
  padding: 16px;
  border-radius: 10px;
}

.create-form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.create-form input:not([type='checkbox']),
.create-form textarea {
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--border-medium);
  background: var(--bg-secondary);
  color: var(--text-primary);
  font: inherit;
  font-weight: 400;
}

.create-form label.check {
  flex-direction: row;
  align-items: center;
  gap: 8px;
}

.optional {
  font-weight: 400;
  color: var(--text-muted);
}

.form-error {
  color: var(--accent-warning);
  font-size: 0.85rem;
}

.form-actions {
  display: flex;
  gap: 8px;
}

.collection-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}

.state {
  padding: 48px 0;
  text-align: center;
  color: var(--text-secondary);
}

.empty .state {
  padding: 32px 0 24px;
}

.universe-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}

@media (max-width: 640px) {
  .universe-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
}
</style>
