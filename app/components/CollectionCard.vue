<template>
  <NuxtLink :to="`/collections/${collection.id}`" class="collection-card">
    <div class="mosaic" aria-hidden="true">
      <template v-for="(p, i) in tiles" :key="i">
        <img v-if="p" :src="getPosterUrl(p)" alt="" loading="lazy" @error="onImageError" />
        <span v-else class="tile-empty" />
      </template>
    </div>
    <div class="collection-info">
      <h2>{{ collection.name }}</h2>
      <p>
        {{ collection.count }} {{ collection.count === 1 ? 'title' : 'titles' }}
        <span v-if="showVisibility && !collection.is_public"> · Private</span>
      </p>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
import type { CollectionSummary } from '~/composables/useApi'

const props = defineProps<{ collection: CollectionSummary; showVisibility?: boolean }>()
const { getPosterUrl, onImageError } = useFormatters()

// Always four tiles; the ones without a poster stay empty.
const tiles = computed(() => {
  const posters = props.collection.posters || []
  return Array.from({ length: 4 }, (_, i) => posters[i] || '')
})
</script>

<style scoped>
.collection-card {
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  color: var(--text-primary);
  text-decoration: none;
  transition: border-color 0.2s;
}

.collection-card:hover,
.collection-card:focus-visible {
  border-color: var(--accent);
}

.mosaic {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 2px;
  background: var(--bg-secondary);
}

.mosaic img,
.tile-empty {
  width: 100%;
  aspect-ratio: 2 / 3;
  object-fit: cover;
}

.tile-empty {
  background: var(--bg-card);
}

.collection-info {
  padding: 10px 12px 12px;
  min-width: 0;
}

.collection-info h2 {
  font-size: 0.95rem;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.collection-info p {
  margin-top: 2px;
  color: var(--text-muted);
  font-size: 0.78rem;
}
</style>
