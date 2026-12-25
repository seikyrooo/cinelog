<template>
  <div class="media-card surface">
    <div class="poster-wrapper">
      <img
        :src="getImageUrl(item)"
        alt=""
        class="poster-img"
        @error="onImageError"
      />
      <span :class="['badge', item.media_type === 'tv' ? 'badge-tv' : 'badge-movie', 'type-badge']">
        {{ item.media_type === 'tv' ? 'Series' : 'Movie' }}
      </span>
      <span v-if="item.vote_average" class="rating-badge">
        <svg class="icon-star-gold" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
          <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>
        </svg>
        {{ item.vote_average.toFixed(1) }}
      </span>

      <span v-if="entry" :class="['status-pill', entry.status]">
        {{ entryLabel(entry) }}
      </span>
    </div>

    <div class="card-info">
      <h3 class="media-title">
        <button type="button" class="media-open" @click="emit('open', item)">{{ item.title || item.name }}</button>
      </h3>
      <p class="release-date">{{ formatYear(item.release_date || item.first_air_date) }}</p>
      <p class="overview">{{ truncateText(item.overview, 75) }}</p>

      <div class="card-quick-actions">
        <button
          @click.stop="emit('add', item)"
          :class="['btn-card-quick', 'btn-quick-watchlist', { 'in-watchlist': saved }]"
          :title="saved ? 'Open to change the status' : 'Save to Want to watch'"
        >
          <svg v-if="!saved" class="btn-icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
            <line x1="12" y1="5" x2="12" y2="19"></line>
            <line x1="5" y1="12" x2="19" y2="12"></line>
          </svg>
          <span>{{ saved ? entryLabel(entry) : 'Watchlist' }}</span>
        </button>

        <button
          @click.stop="emit('favorite', item)"
          :class="['btn-card-quick', 'btn-quick-fav', { 'is-favorite': favorite }]"
          :title="favorite ? 'Remove from favorites' : 'Add to favorites'"
          :aria-label="favorite ? 'Remove from favorites' : 'Add to favorites'"
          :aria-pressed="favorite"
        >
          <svg class="btn-icon-svg" viewBox="0 0 24 24" :fill="favorite ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// One search result: poster, year, a line of the overview, and buttons to save
// it or mark it a favorite without opening the title.
const props = defineProps<{ item: any; entry?: any }>()
const emit = defineEmits<{ open: [item: any]; add: [item: any]; favorite: [item: any] }>()

const saved = computed(() => !!props.entry)
const favorite = computed(() => !!props.entry?.favorite)

const { getImageUrl, onImageError, formatYear, entryLabel } = useFormatters()
const truncateText = (text: string, len: number) => {
  if (!text) return ''
  return text.length > len ? text.substring(0, len).trimEnd() + '…' : text
}
</script>

<style scoped>
.icon-star-gold {
  width: 13px;
  height: 13px;
  color: var(--accent-star);
}

.media-card {
  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}

.media-card:has(.media-open:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.media-card:hover,
.media-card:has(.media-open:focus-visible) {
  border-color: var(--border-accent);
  transform: translateY(-4px);
  box-shadow: 0 12px 25px -5px rgba(0, 0, 0, 0.8);
}

.poster-wrapper {
  position: relative;
  width: 100%;
  padding-top: 148%;
  overflow: hidden;
  background: #161a20;
}

.poster-img {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.media-card:hover .poster-img {
  transform: scale(1.05);
}

.type-badge {
  position: absolute;
  top: 8px;
  left: 8px;
}

.rating-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  background: rgba(14, 16, 21, 0.88);
  backdrop-filter: blur(6px);
  color: #ffffff;
  font-weight: 700;
  font-size: 0.72rem;
  padding: 3px 6px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 1px solid var(--border-subtle);
}

.card-info {
  padding: 12px;
  display: flex;
  flex-direction: column;
  flex: 1;
  background: var(--bg-surface);
}

.media-title {
  font-size: 0.95rem;
  font-weight: 700;
  margin-bottom: 2px;
  color: var(--text-primary);
}

.media-open {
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

.media-open::after {
  content: '';
  position: absolute;
  inset: 0;
}

.media-open:focus-visible {
  outline: none;
}

.release-date {
  font-size: 0.78rem;
  color: var(--text-muted);
  margin-bottom: 6px;
}

.overview {
  font-size: 0.78rem;
  color: var(--text-secondary);
  line-height: 1.4;
  margin-bottom: 12px;
  flex: 1;
}

.card-quick-actions {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 6px;
  margin-top: 8px;
}

.btn-card-quick {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 7px 8px;
  border-radius: 5px;
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid var(--border-medium);
  background: rgba(244, 239, 230, 0.05);
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.btn-card-quick:hover {
  background: rgba(255, 255, 255, 0.15);
  transform: translateY(-1px);
}

.btn-quick-watchlist.in-watchlist {
  background: var(--accent) !important;
  color: var(--accent-ink) !important;
  border-color: var(--accent) !important;
  box-shadow: 0 4px 14px rgba(240, 169, 59, 0.45) !important;
}

.btn-quick-watchlist.in-watchlist:hover {
  background: var(--accent-hover) !important;
  box-shadow: 0 6px 18px rgba(240, 169, 59, 0.6) !important;
}

.btn-quick-fav.is-favorite {
  background: rgba(240, 169, 59, 0.25) !important;
  border-color: var(--accent) !important;
  color: #ff5252 !important;
  box-shadow: 0 2px 10px rgba(240, 169, 59, 0.3) !important;
}

.btn-icon-svg {
  width: 13px;
  height: 13px;
  flex-shrink: 0;
}

@media (max-width: 768px) {


  .card-info {
    padding: 10px;
  }

  .overview {
    display: none;
  }
}
</style>
