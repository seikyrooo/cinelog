<template>
  <section class="spotlight" aria-label="Spotlight">
    <img :src="getBackdropUrl(item)" alt="" class="spotlight-img" fetchpriority="high" decoding="async" />
    <div class="spotlight-shade">
      <div class="spotlight-content">
        <div class="spotlight-badges">
          <span class="badge-spotlight">
            <svg class="icon-inline" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2" />
            </svg>
            Spotlight
          </span>
          <span :class="['badge', isTv ? 'badge-tv' : 'badge-movie']">{{ isTv ? 'Series' : 'Movie' }}</span>
          <span v-if="item.vote_average" class="spotlight-score">★ {{ item.vote_average.toFixed(1) }} TMDB</span>
          <span class="spotlight-year">{{ formatYear(item.release_date || item.first_air_date) }}</span>
        </div>

        <h1 class="spotlight-title">{{ item.title || item.name }}</h1>
        <p class="spotlight-overview">{{ item.overview }}</p>

        <div class="spotlight-actions">
          <button class="btn-primary btn-hero" @click="emit('open', item)">
            <svg class="icon-inline" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><polygon points="5 3 19 12 5 21 5 3" /></svg>
            Details
          </button>
          <button v-if="entry" class="btn-secondary btn-hero" @click="emit('open', item)">{{ entryLabel(entry) }}</button>
          <button v-else class="btn-secondary btn-hero" @click="emit('add', item)">
            <svg class="icon-inline" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
            Want to watch
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
const props = defineProps<{ item: any; entry?: any }>()
const emit = defineEmits<{ open: [item: any]; add: [item: any] }>()
const { getBackdropUrl, formatYear, entryLabel } = useFormatters()
const isTv = computed(() => props.item.media_type === 'tv')
</script>

<style scoped>
.spotlight {
  position: relative;
  min-height: 460px;
  border-radius: 22px;
  overflow: hidden;
  background: var(--bg-surface);
  box-shadow: 0 30px 60px -15px rgba(0, 0, 0, 0.95), 0 0 40px -10px rgba(240, 169, 59, 0.15);
}

.spotlight-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center top;
}

.spotlight-shade {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: flex-end;
  padding: 44px 48px;
  background:
    linear-gradient(90deg, #0b0d11 0%, rgba(14, 16, 21, 0.94) 38%, rgba(14, 16, 21, 0.5) 70%, rgba(14, 16, 21, 0.8) 100%),
    linear-gradient(180deg, rgba(14, 16, 21, 0.02) 0%, rgba(14, 16, 21, 0.4) 50%, #0b0d11 100%);
}

.spotlight-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 660px;
}

.spotlight-badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.badge-spotlight {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: var(--radius-control);
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 0.74rem;
  font-weight: 800;
}

.icon-inline {
  width: 15px;
  height: 15px;
}

.badge-spotlight .icon-inline {
  width: 12px;
  height: 12px;
}

.spotlight-score {
  color: var(--accent-star);
  font-size: 0.84rem;
  font-weight: 700;
}

.spotlight-year {
  color: var(--text-muted);
  font-size: 0.82rem;
  font-weight: 600;
}

.spotlight-title {
  color: #ffffff;
  font-size: clamp(2rem, 4.2vw, 3.4rem);
  font-weight: 900;
  line-height: 1.05;
  letter-spacing: -0.02em;
  text-shadow: 0 4px 20px rgba(0, 0, 0, 0.9);
  text-wrap: balance;
}

.spotlight-overview {
  color: #e2e8f0;
  font-size: 0.95rem;
  line-height: 1.65;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.95);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.spotlight-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.btn-hero {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 20px;
  font-size: 0.95rem;
}

@media (max-width: 768px) {
  .spotlight {
    min-height: 380px;
    border-radius: 18px;
  }

  .spotlight-shade {
    padding: 24px 18px;
  }

  .spotlight-title {
    font-size: 1.75rem;
  }

  .spotlight-overview {
    font-size: 0.86rem;
  }

  .spotlight-actions {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .btn-hero {
    justify-content: center;
  }
}
</style>
