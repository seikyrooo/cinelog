<template>
  <NuxtLink :to="`/universes/${universe.slug}`" class="universe-card">
    <img
      v-if="universe.backdrop_path"
      :src="`https://image.tmdb.org/t/p/w780${universe.backdrop_path}`"
      alt=""
      class="universe-img"
      loading="lazy"
      decoding="async"
    />
    <span class="universe-text">
      <strong>{{ universe.name }}</strong>
      <small>{{ universe.count }} titles</small>
    </span>
  </NuxtLink>
</template>

<script setup lang="ts">
defineProps<{ universe: { slug: string; name: string; backdrop_path?: string; count: number } }>()
</script>

<style scoped>
.universe-card {
  position: relative;
  display: flex;
  align-items: flex-end;
  aspect-ratio: 16 / 9;
  border-radius: var(--radius-card);
  overflow: hidden;
  background: var(--bg-surface);
  color: var(--text-primary);
  text-decoration: none;
  box-shadow: inset 0 0 0 1px var(--border-subtle);
}

.universe-card:hover,
.universe-card:focus-visible {
  box-shadow: inset 0 0 0 2px var(--accent);
}

.universe-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.5s var(--ease-out);
}

.universe-card:hover .universe-img {
  transform: scale(1.04);
}

.universe-text {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 28px 14px 12px;
  background: linear-gradient(to top, rgba(14, 16, 21, 0.95), rgba(14, 16, 21, 0));
}

.universe-text strong {
  font-family: var(--font-heading);
  font-size: 1.05rem;
}

.universe-text small {
  color: var(--text-secondary);
  font-size: 0.78rem;
}

@media (max-width: 640px) {
  .universe-text {
    padding: 22px 10px 8px;
  }

  .universe-text strong {
    font-size: 0.9rem;
  }
}
</style>
