<template>
  <section class="shelf" :aria-labelledby="`${id}-title`">
    <div class="shelf-header">
      <div class="shelf-heading">
        <h2 :id="`${id}-title`" class="shelf-title">
          {{ title }}
        </h2>
        <p v-if="subtitle" class="shelf-sub">{{ subtitle }}</p>
      </div>
      <div class="shelf-nav">
        <button class="shelf-arrow" aria-label="Scroll left" @click="scroll(-1)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="15 18 9 12 15 6" /></svg>
        </button>
        <button class="shelf-arrow" aria-label="Scroll right" @click="scroll(1)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="9 18 15 12 9 6" /></svg>
        </button>
      </div>
    </div>

    <div ref="track" :class="['shelf-track', { wide }]" :aria-busy="loading || undefined">
      <template v-if="loading">
        <div v-for="n in 8" :key="n" class="shelf-placeholder" aria-hidden="true">
          <div class="sk shelf-placeholder-poster"></div>
          <div class="shelf-placeholder-info">
            <div class="sk shelf-placeholder-line"></div>
            <div class="sk shelf-placeholder-line short"></div>
          </div>
        </div>
      </template>
      <slot v-else>
        <PosterCard
          v-for="item in items"
          :key="`${item.media_type}-${item.id}`"
          :item="item"
          :entry="statusOf?.(item)"
          :quick-add="quickAdd"
          class="shelf-item"
          @open="emit('open', $event)"
          @add="emit('add', $event)"
        />
      </slot>
    </div>
  </section>
</template>

<script setup lang="ts">
// A titled row of posters that scrolls sideways.
defineProps<{
  id: string
  title: string
  subtitle?: string
  items?: any[]
  statusOf?: (item: any) => any
  wide?: boolean
  quickAdd?: boolean
  loading?: boolean
}>()
const emit = defineEmits<{ open: [item: any]; add: [item: any] }>()

const track = ref<HTMLElement | null>(null)
const scroll = (direction: number) => {
  const el = track.value
  if (el) el.scrollBy({ left: el.clientWidth * 0.75 * direction, behavior: 'smooth' })
}
</script>

<style scoped>
.shelf {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.shelf-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 4px;
}

.shelf-heading {
  min-width: 0;
  padding-left: 12px;
  border-left: 4px solid var(--accent);
}

.shelf-title {
  font-size: 1.35rem;
  font-weight: 800;
  color: var(--text-primary);
  letter-spacing: -0.01em;
}

.shelf-sub {
  margin-top: 1px;
  color: var(--text-muted);
  font-size: 0.84rem;
}

.shelf-nav {
  display: flex;
  flex-shrink: 0;
  gap: 8px;
}

.shelf-arrow {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: rgba(244, 239, 230, 0.05);
  border: 1px solid var(--border-subtle);
  color: var(--text-primary);
  cursor: pointer;
  transition: background 0.2s, border-color 0.2s, color 0.2s;
}

.shelf-arrow svg {
  width: 18px;
  height: 18px;
}

.shelf-arrow:hover {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

.shelf-track {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  scroll-snap-type: x mandatory;
  padding: 4px 2px 16px;
  scrollbar-width: thin;
  scrollbar-color: rgba(244, 239, 230, 0.15) transparent;
}

.shelf-track > :deep(*) {
  flex: 0 0 175px;
  scroll-snap-align: start;
}

.shelf-track.wide > :deep(*) {
  flex-basis: 300px;
}

/* Shaped like a poster card while the titles load. */
.shelf-placeholder {
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.shelf-placeholder-poster {
  aspect-ratio: 2 / 3;
  border-radius: 0;
}

.shelf-placeholder-info {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 12px;
}

.shelf-placeholder-line {
  height: 12px;
}

.shelf-placeholder-line.short {
  width: 45%;
}

@media (max-width: 768px) {
  .shelf-track > :deep(*) {
    flex-basis: 142px;
  }

  .shelf-track.wide > :deep(*) {
    flex-basis: 250px;
  }

  .shelf-nav {
    display: none;
  }
}
</style>
