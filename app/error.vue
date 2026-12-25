<template>
  <main class="error-page">
    <a href="/" class="brand" aria-label="Cinelog home" @click.prevent="goHome">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M3 7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2.5a2.5 2.5 0 0 0 0 5V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2.5a2.5 2.5 0 0 0 0-5z"></path>
        <line x1="14" y1="5" x2="14" y2="19" stroke-dasharray="2 2.5"></line>
      </svg>
      <span>Cine<em>log</em></span>
    </a>

    <section class="error-body">
      <p class="code">{{ code }}</p>
      <h1>{{ notFound ? 'This page does not exist' : 'Something went wrong' }}</h1>
      <p class="desc">
        {{ notFound ? 'The link may be old, or the address has a typo.' : 'This page hit an error while loading. Reloading usually fixes it.' }}
      </p>
      <div class="actions">
        <button class="btn-primary" @click="goHome">Back to Explore</button>
        <button v-if="!notFound" class="btn-secondary" @click="reload">Reload</button>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
// Nuxt shows this in place of the whole app, so it carries its own brand mark
// and a way home.
const props = defineProps<{ error: { statusCode?: number } }>()

const code = computed(() => props.error?.statusCode || 500)
const notFound = computed(() => code.value === 404)

useHead(() => ({ title: `${notFound.value ? 'Not found' : 'Error'} · Cinelog` }))

const goHome = () => clearError({ redirect: '/' })
const reload = () => window.location.reload()
</script>

<style scoped>
.error-page {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 24px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  align-self: flex-start;
  color: var(--text-primary);
  font-family: var(--font-heading);
  font-size: 1.3rem;
  font-weight: 800;
  letter-spacing: -0.03em;
  text-decoration: none;
}

.brand svg {
  width: 22px;
  height: 22px;
  color: var(--accent);
}

.brand em {
  font-style: normal;
  font-weight: 500;
  color: var(--accent);
}

.error-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding-bottom: 10vh;
  text-align: center;
}

.code {
  color: var(--accent);
  font-family: var(--font-heading);
  font-size: clamp(4rem, 14vw, 7rem);
  font-weight: 800;
  letter-spacing: -0.05em;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.error-body h1 {
  font-size: clamp(1.4rem, 4vw, 1.9rem);
  letter-spacing: -0.02em;
}

.desc {
  max-width: 40ch;
  color: var(--text-secondary);
  text-wrap: pretty;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 14px;
}
</style>
