<template>
  <section class="home-next" aria-label="Continue watching">
    <div class="next-block">
      <div class="next-head">
        <h2>Continue watching</h2>
        <NuxtLink v-if="comingUp" to="/watchlist?tab=upcoming" class="next-all">{{ comingUp }} coming up →</NuxtLink>
        <NuxtLink v-else to="/watchlist" class="next-all">Library →</NuxtLink>
      </div>
      <ul class="next-list">
        <li v-for="entry in entries" :key="entry.id" class="next-item">
          <button class="next-poster" :aria-label="`Open ${entry.movie?.title}`" @click="emit('open', { ...entry.movie, id: entry.movie?.tmdb_id })">
            <img :src="getImageUrl(entry.movie)" alt="" loading="lazy" @error="onImageError" />
          </button>
          <div class="next-body">
            <span class="next-title">{{ entry.movie?.title }}</span>
            <span class="next-meta">
              Episode {{ (entry.episodes_watched || 0) + 1 }}<template v-if="total(entry)"> of {{ total(entry) }}</template>
            </span>
            <span v-if="total(entry)" class="next-track">
              <span class="next-fill" :style="{ width: `${Math.min(100, ((entry.episodes_watched || 0) / total(entry)) * 100)}%` }"></span>
            </span>
          </div>
          <button
            class="next-mark"
            :disabled="markingId === entry.id"
            :aria-label="`Mark episode ${(entry.episodes_watched || 0) + 1} of ${entry.movie?.title} as watched`"
            @click="emit('mark', entry)"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12" /></svg>
          </button>
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup lang="ts">
// Series in progress with a one-tap "watched the next episode".
defineProps<{ entries: any[]; comingUp: number; markingId: number | null }>()
const emit = defineEmits<{ open: [title: any]; mark: [entry: any] }>()
const { getImageUrl, onImageError } = useFormatters()
const total = (entry: any) => entry.total_episodes || entry.movie?.total_episodes || 0
</script>

<style scoped>
.home-next {
  display: grid;
}

.next-block {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 20px;
  padding: 18px 18px 8px;
  min-width: 0;
}

.next-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}

.next-head h2 {
  font-size: 1.35rem;
}

.next-all {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--accent);
  text-decoration: none;
}

.next-list {
  list-style: none;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  column-gap: 18px;
}

.next-item {
  display: grid;
  grid-template-columns: 46px minmax(0, 1fr) 38px;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-top: 1px solid var(--border-subtle);
}

.next-poster {
  padding: 0;
  border: none;
  background: none;
  cursor: pointer;
}

.next-poster img {
  display: block;
  width: 46px;
  height: 69px;
  object-fit: cover;
  border-radius: 4px;
  background: var(--bg-surface);
}

.next-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.next-title {
  font-weight: 700;
  font-size: 0.92rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.next-meta {
  font-size: 0.78rem;
  color: var(--text-secondary);
  font-variant-numeric: tabular-nums;
}

.next-track {
  height: 4px;
  border-radius: 2px;
  background: var(--bg-surface-hover);
  overflow: hidden;
}

.next-fill {
  display: block;
  height: 100%;
  background: var(--accent);
}

.next-mark {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: 1px solid var(--border-medium);
  background: transparent;
  color: var(--text-primary);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.next-mark svg {
  width: 16px;
  height: 16px;
}

.next-mark:hover:not(:disabled),
.next-mark:focus-visible {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.next-mark:disabled {
  opacity: 0.5;
  cursor: wait;
}

@media (max-width: 900px) {
  .home-next {
    grid-template-columns: minmax(0, 1fr);
  }

  .next-list {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
