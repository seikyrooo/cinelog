<template>
  <div class="load-failed" role="alert">
    <h2>{{ title }}</h2>
    <p>Nothing was lost. Try again in a moment.</p>
    <button type="button" class="btn-secondary" @click="emit('retry')">Try again</button>
  </div>
</template>

<script setup lang="ts">
// Shown when a page could not get its data, so a failed load never passes for
// an empty library or a missing profile.
defineProps<{ title: string }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<style scoped>
.load-failed {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 48px 20px;
  text-align: center;
}

.load-failed h2 {
  font-size: 1.25rem;
  letter-spacing: -0.01em;
}

.load-failed p {
  max-width: 40ch;
  color: var(--text-secondary);
}

.load-failed .btn-secondary {
  margin-top: 8px;
}
</style>
