<template>
  <div class="show-card-wrap">
    <div v-if="swipeable" class="swipe-reveal" :style="{ opacity: Math.min(1, offset / 60) }" aria-hidden="true">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12" /></svg>
      Watched
    </div>

    <article
      class="show-card surface"
      :style="swipeable ? { transform: `translateX(${offset}px)`, transition: dragging ? 'none' : 'transform 0.25s ease' } : undefined"
      @pointerdown="startSwipe"
      @pointermove="moveSwipe"
      @pointerup="endSwipe"
      @pointercancel="cancelSwipe"
    >
      <button class="still" :aria-label="`Open ${title}`" @click="emit('open')">
        <img v-if="next.image" :src="next.image" alt="" loading="lazy" @error="onImageError" />
        <span class="code">{{ next.code }}</span>
        <span v-if="next.remaining" class="left">{{ next.remaining }} left</span>
        <span v-if="progress !== null" class="progress" :aria-label="`${entry.episodes_watched || 0} of ${total} episodes watched`">
          <span :style="{ width: `${progress}%` }" />
        </span>
      </button>

      <div class="body">
        <button class="title" @click="emit('open')">{{ title }}</button>
        <p class="episode">{{ next.title }}</p>
        <p v-if="next.overview" class="overview">{{ next.overview }}</p>
        <p class="tags">
          <span v-if="next.premiere" class="tag">First episode</span>
          <span v-if="timeLeft" class="tag">{{ timeLeft }} to go</span>
          <span v-if="entry.favorite" class="tag">Favorite</span>
          <span v-if="entry.rating > 0" class="tag rating">★ {{ entry.rating }}</span>
        </p>
      </div>

      <button
        v-if="checkable && next.remaining"
        class="check"
        :aria-label="`Mark ${next.code} of ${title} watched`"
        title="Mark this episode watched"
        @click="emit('watched')"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12" /></svg>
      </button>
    </article>
  </div>
</template>

<script setup lang="ts">
// A show in the library with its next episode. In the "Watch next" list the card
// can also be swiped right to mark that episode watched.
const props = defineProps<{
  entry: any
  next: { code: string; title: string; overview: string; image: string; remaining: number; premiere: boolean }
  checkable?: boolean
  swipeable?: boolean
}>()
const emit = defineEmits<{ open: []; watched: [] }>()

const { onImageError } = useFormatters()
const title = computed(() => props.entry.movie?.title || '')
const total = computed(() => props.entry.movie?.total_episodes || props.entry.total_episodes || 0)
const progress = computed(() => total.value ? Math.min(100, ((props.entry.episodes_watched || 0) / total.value) * 100) : null)

// Time to finish, from the average episode length.
const timeLeft = computed(() => {
  const minutes = props.next.remaining * (props.entry.movie?.runtime || 0)
  if (!minutes) return ''
  if (minutes < 90) return `${minutes}m`
  return `about ${Math.round(minutes / 60)}h`
})

const THRESHOLD = 85
const offset = ref(0)
const dragging = ref(false)
let startX = 0
let startY = 0
let horizontal = false

const startSwipe = (e: PointerEvent) => {
  if (!props.swipeable || !props.next.remaining || (e.pointerType === 'mouse' && e.button !== 0)) return
  if ((e.target as HTMLElement).closest('button')) return
  startX = e.clientX
  startY = e.clientY
  horizontal = false
  dragging.value = true
}

const moveSwipe = (e: PointerEvent) => {
  if (!dragging.value) return
  const dx = e.clientX - startX
  const dy = e.clientY - startY
  if (!horizontal) {
    if (Math.abs(dx) < 8 && Math.abs(dy) < 8) return
    // Vertical movement is a scroll; only a rightward drag is a swipe.
    if (Math.abs(dy) >= Math.abs(dx) || dx < 0) return cancelSwipe()
    horizontal = true
    ;(e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId)
  }
  offset.value = dx > THRESHOLD ? THRESHOLD + (dx - THRESHOLD) * 0.35 : Math.max(0, dx)
}

const endSwipe = () => {
  if (!dragging.value) return
  dragging.value = false
  if (offset.value >= THRESHOLD) {
    navigator.vibrate?.(30)
    emit('watched')
  }
  offset.value = 0
}

const cancelSwipe = () => {
  dragging.value = false
  offset.value = 0
}
</script>

<style scoped>
.show-card-wrap {
  position: relative;
}

.swipe-reveal {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 22px;
  border-radius: 12px;
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 800;
}

.swipe-reveal svg {
  width: 22px;
  height: 22px;
}

.show-card {
  position: relative;
  display: grid;
  grid-template-columns: 168px minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  padding: 10px;
  border-radius: 12px;
  touch-action: pan-y;
}

.still {
  position: relative;
  aspect-ratio: 16 / 9;
  padding: 0;
  border: none;
  border-radius: 8px;
  overflow: hidden;
  background: var(--bg-secondary);
  cursor: pointer;
}

.still img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.code,
.left {
  position: absolute;
  padding: 2px 6px;
  border-radius: 4px;
  background: rgba(14, 16, 21, 0.88);
  color: var(--text-primary);
  font-size: 0.7rem;
  font-weight: 800;
}

.code {
  left: 6px;
  bottom: 10px;
}

.progress {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 4px;
  background: rgba(14, 16, 21, 0.75);
}

.progress span {
  display: block;
  height: 100%;
  background: var(--accent);
}

.left {
  right: 6px;
  top: 6px;
  color: var(--accent);
}

.body {
  min-width: 0;
}

.title {
  max-width: 100%;
  padding: 0;
  border: none;
  background: none;
  color: var(--text-primary);
  font-family: var(--font-heading);
  font-size: 1rem;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title:hover {
  color: var(--accent);
}

.episode {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 0.85rem;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.overview {
  margin-top: 4px;
  color: var(--text-muted);
  font-size: 0.8rem;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}

.tags:empty {
  display: none;
}

.tag {
  padding: 1px 7px;
  border-radius: 4px;
  border: 1px solid var(--border-medium);
  color: var(--text-secondary);
  font-size: 0.7rem;
  font-weight: 700;
}

.tag.rating {
  color: var(--accent-star);
  border-color: var(--border-accent);
}

.check {
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  border: 1px solid var(--border-medium);
  background: rgba(244, 239, 230, 0.05);
  color: var(--text-primary);
  cursor: pointer;
  transition: background 0.15s, color 0.15s, border-color 0.15s;
}

.check svg {
  width: 20px;
  height: 20px;
}

.check:hover {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}

@media (max-width: 600px) {
  .show-card {
    grid-template-columns: 112px minmax(0, 1fr) auto;
    gap: 10px;
  }

  .overview {
    -webkit-line-clamp: 1;
  }

  .check {
    width: 40px;
    height: 40px;
  }
}
</style>
