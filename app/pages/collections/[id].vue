<template>
  <div class="collection-page">
    <NuxtLink :to="col?.is_owner ? '/collections' : (col ? `/users/${col.owner.username}` : '/')" class="back-link">
      ← {{ col?.is_owner ? 'Collections' : col ? `@${col.owner.username}` : 'Explore' }}
    </NuxtLink>

    <div v-if="loading" class="state">Loading…</div>
    <LoadFailed v-else-if="loadFailed" title="Could not load this collection" @retry="retry" />
    <div v-else-if="!col" class="state">This collection does not exist or is private.</div>

    <template v-else>
      <header v-if="!editing" class="collection-head">
        <div class="head-text">
          <h1>{{ col.name }}</h1>
          <p v-if="col.description" class="lede">{{ col.description }}</p>
          <p class="counts">
            {{ col.items.length }} {{ col.items.length === 1 ? 'title' : 'titles' }}
            <template v-if="!col.is_owner"> · by <NuxtLink :to="`/users/${col.owner.username}`">@{{ col.owner.username }}</NuxtLink></template>
            <template v-else> · {{ col.is_public ? 'Public' : 'Private' }}</template>
          </p>
        </div>
        <div v-if="col.is_owner" class="head-actions">
          <button class="btn-secondary" @click="startEdit">Edit</button>
          <button class="btn-secondary" @click="remove">Delete</button>
        </div>
      </header>

      <form v-else class="edit-form surface" @submit.prevent="saveEdit">
        <label>Name <input v-model="draft.name" maxlength="80" required /></label>
        <label>Description <textarea v-model="draft.description" maxlength="500" rows="2" /></label>
        <label class="check"><input v-model="draft.is_public" type="checkbox" /> Show it on my public profile</label>
        <div class="form-actions">
          <button type="submit" class="btn-primary" :disabled="!draft.name.trim()">Save</button>
          <button type="button" class="btn-secondary" @click="editing = false">Cancel</button>
        </div>
      </form>

      <h2 class="visually-hidden">Titles</h2>
      <div v-if="!col.items.length" class="state">
        Nothing here yet. Open any title and use "Add to a collection".
      </div>
      <div v-else class="poster-grid">
        <PosterCard
          v-for="(item, index) in col.items"
          :key="`${item.media_type}-${item.id}`"
          :item="item"
          :entry="library.statusOf(item)"
          :quick-add="authStore.isAuth"
          @open="detailItem = $event"
          @add="quickSave"
        >
          <button
            v-if="col.is_owner"
            class="remove-btn"
            :aria-label="`Remove ${item.title}`"
            title="Remove from this collection"
            @click.stop="removeItem(item)"
          >
            ×
          </button>
          <div v-if="col.is_owner && col.items.length > 1" class="order-bar">
            <button :disabled="index === 0" :aria-label="`Move ${item.title} earlier`" title="Move earlier" @click.stop="move(index, -1)">←</button>
            <button :disabled="index === col.items.length - 1" :aria-label="`Move ${item.title} later`" title="Move later" @click.stop="move(index, 1)">→</button>
          </div>
        </PosterCard>
      </div>
    </template>

    <TitleDetail
      v-if="detailItem"
      :key="`${detailItem.media_type}-${detailItem.id}`"
      :item="detailItem"
      @open="detailItem = $event"
      @close="closeDetail"
      @saved="library.remember"
      @removed="library.forget"
      @toast="showToast"
    />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import type { CollectionDetail } from '~/composables/useApi'

const { showToast } = useToast()

const route = useRoute()
const authStore = useAuthStore()
const library = useLibraryStatus()
const { getCollection, updateCollection, deleteCollection, removeFromCollection, reorderCollection } = useApi()

const col = ref<CollectionDetail | null>(null)
const loading = ref(true)
const editing = ref(false)
const draft = ref({ name: '', description: '', is_public: true })
const detailItem = useTitleDialog()

const quickSave = async (item: any) => {
  try {
    await library.quickSave(item)
    showToast(`Saved to Want to watch: ${item.title || item.name}`)
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save it.')
  }
}


// A 404 means the collection is gone or private. Any other failure can be
// retried, and a failed reload keeps the list that is already on screen.
const loadFailed = ref(false)
const load = async () => {
  try {
    col.value = (await getCollection(route.params.id as string)).data
    loadFailed.value = false
    useHead({ title: `${col.value.name} · Cinelog` })
  } catch (err: any) {
    if (err?.statusCode === 404) col.value = null
    else if (!col.value) loadFailed.value = true
  }
}

const retry = async () => {
  loading.value = true
  await load()
  loading.value = false
}

const startEdit = () => {
  if (!col.value) return
  draft.value = { name: col.value.name, description: col.value.description, is_public: col.value.is_public }
  editing.value = true
}

const saveEdit = async () => {
  if (!col.value) return
  try {
    const res = await updateCollection(col.value.id, draft.value)
    Object.assign(col.value, { name: res.data.name, description: res.data.description, is_public: res.data.is_public })
    editing.value = false
  } catch (err: any) {
    showToast(err?.data?.error || 'Could not save the changes.')
  }
}

const remove = async () => {
  if (!col.value || !confirm(`Delete "${col.value.name}"? The titles stay in your library.`)) return
  try {
    await deleteCollection(col.value.id)
    navigateTo('/collections')
  } catch {
    showToast('Could not delete the collection. Try again.')
  }
}

const removeItem = async (item: any) => {
  if (!col.value) return
  try {
    await removeFromCollection(col.value.id, item)
    col.value.items = col.value.items.filter((i) => i !== item)
  } catch {
    showToast(`Could not take ${item.title || item.name} out. Try again.`)
  }
}

const move = async (index: number, step: number) => {
  if (!col.value) return
  const items = [...col.value.items]
  const [item] = items.splice(index, 1)
  items.splice(index + step, 0, item)
  const before = col.value.items
  col.value.items = items
  try {
    await reorderCollection(col.value.id, items)
  } catch {
    col.value.items = before
    showToast('Could not save the order.')
  }
}

// The detail can add or remove this title from this collection, so reload after.
const closeDetail = () => {
  detailItem.value = null
  if (col.value?.is_owner) load()
}

onMounted(async () => {
  authStore.initAuth()
  await Promise.all([load(), library.load()])
  loading.value = false
})
</script>

<style scoped>
.collection-page {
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

.collection-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.head-text {
  min-width: 0;
}

.collection-head h1 {
  font-size: clamp(1.8rem, 4vw, 2.4rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  overflow-wrap: anywhere;
}

.lede {
  margin-top: 4px;
  max-width: 65ch;
  color: var(--text-secondary);
  white-space: pre-line;
}

.counts {
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.counts a {
  color: var(--text-secondary);
}

.head-actions,
.form-actions {
  display: flex;
  gap: 8px;
}

.edit-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 520px;
  padding: 16px;
  border-radius: 10px;
}

.edit-form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.edit-form input:not([type='checkbox']),
.edit-form textarea {
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--border-medium);
  background: var(--bg-secondary);
  color: var(--text-primary);
  font: inherit;
  font-weight: 400;
}

.edit-form label.check {
  flex-direction: row;
  align-items: center;
  gap: 8px;
}

.poster-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 16px;
}

.remove-btn {
  position: absolute;
  top: 36px;
  right: 8px;
  z-index: 5;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 1px solid var(--border-medium);
  background: rgba(14, 16, 21, 0.9);
  color: var(--text-primary);
  font-size: 1.1rem;
  line-height: 1;
  cursor: pointer;
}

.remove-btn:hover {
  background: var(--accent-warning);
  border-color: var(--accent-warning);
  color: var(--accent-ink);
}

.order-bar {
  display: flex;
  gap: 6px;
  padding: 0 10px 10px;
}

.order-bar button {
  flex: 1;
  padding: 4px 0;
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  cursor: pointer;
}

.order-bar button:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.order-bar button:disabled {
  opacity: 0.35;
  cursor: default;
}

.state {
  padding: 48px 0;
  text-align: center;
  color: var(--text-secondary);
}

@media (max-width: 600px) {
  .poster-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}
</style>
