<template>
  <div class="poster-card">
    <div class="poster-frame">
      <img :src="getPosterUrl(item)" alt="" class="poster-img" loading="lazy" @error="onImageError" />
      <span :class="['badge', isTv ? 'badge-tv' : 'badge-movie', 'poster-type']">{{ isTv ? 'Series' : 'Movie' }}</span>
      <span v-if="item.vote_average" class="poster-score">★ {{ Number(item.vote_average).toFixed(1) }}</span>
      <span v-if="entry" :class="['status-pill', entry.status]">{{ entryLabel(entry) }}</span>
      <button
        v-if="quickAdd && !entry"
        class="quick-add"
        :aria-label="`Save ${name} to Want to watch`"
        title="Save to Want to watch"
        @click.stop="emit('add', item)"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
      </button>
    </div>
    <div class="poster-info">
      <h3 class="poster-title">
        <button type="button" class="poster-open" @click="emit('open', item)">{{ name }}</button>
      </h3>
      <p class="poster-meta">
        <slot name="meta">{{ formatYear(item.release_date || item.first_air_date) }}</slot>
      </p>
    </div>
    <slot />
  </div>
</template>

<script setup lang="ts">
// A TMDB title as a poster: type, TMDB score, and the viewer's library status when known.
// The title is the card's button; its hit area covers the whole card, and the
// quick-add and slotted buttons sit above it instead of inside it.
const props = defineProps<{ item: any; entry?: any; quickAdd?: boolean }>()
const emit = defineEmits<{ open: [item: any]; add: [item: any] }>()

const { getPosterUrl, onImageError, formatYear, entryLabel } = useFormatters()

const name = computed(() => props.item.title || props.item.name || '')
const isTv = computed(() => props.item.media_type === 'tv')
</script>

<style scoped>
.poster-card {
  position: relative;
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  cursor: pointer;
  transition: border-color 0.2s, transform 0.2s;
}

.poster-card:hover,
.poster-card:has(.poster-open:focus-visible) {
  border-color: var(--accent);
  transform: translateY(-3px);
}

.poster-card:has(.poster-open:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.poster-frame {
  position: relative;
  aspect-ratio: 2 / 3;
  background: var(--bg-secondary);
  overflow: hidden;
}

.poster-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.poster-type {
  position: absolute;
  top: 8px;
  left: 8px;
}

.poster-score {
  position: absolute;
  top: 8px;
  right: 8px;
  padding: 3px 6px;
  border-radius: 4px;
  background: rgba(14, 16, 21, 0.88);
  border: 1px solid var(--border-subtle);
  color: var(--accent-star);
  font-size: 0.72rem;
  font-weight: 800;
}

.poster-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 12px;
  min-width: 0;
}

.poster-title {
  font-size: 0.88rem;
  font-weight: 700;
  color: var(--text-primary);
}

.poster-open {
  display: block;
  width: 100%;
  padding: 0;
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  cursor: pointer;
}

.poster-open::after {
  content: '';
  position: absolute;
  inset: 0;
}

.poster-open:focus-visible {
  outline: none;
}

:slotted(button) {
  position: relative;
  z-index: 2;
}

.poster-meta {
  font-size: 0.76rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.quick-add {
  position: absolute;
  right: 8px;
  bottom: 8px;
  z-index: 2;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  border: 1px solid rgba(244, 239, 230, 0.25);
  background: rgba(14, 16, 21, 0.82);
  color: var(--text-primary);
  cursor: pointer;
  transition: background 0.15s, color 0.15s, transform 0.15s;
}

.quick-add svg {
  width: 18px;
  height: 18px;
}

.quick-add:hover,
.quick-add:focus-visible {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
  transform: scale(1.06);
}
</style>
