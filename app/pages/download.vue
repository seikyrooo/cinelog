<template>
  <div class="download-page">
    <section class="dl-hero">
      <div class="dl-copy">
        <h1>Cinelog for Android</h1>
        <p class="lede">
          Mark the next episode the moment the credits roll. The app signs in to the same account as this site,
          so your library, ratings and progress match on both.
        </p>

        <div class="dl-actions">
          <a class="btn-primary dl-btn" :href="APK.path" :download="APK.file">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M12 3v12"></path>
              <polyline points="7 10 12 15 17 10"></polyline>
              <path d="M5 21h14"></path>
            </svg>
            Download APK
          </a>
          <p class="dl-facts">
            Version {{ APK.version }}<template v-if="size"> · {{ size }}</template> · Android only
          </p>
        </div>
      </div>

      <figure class="dl-qr glass" aria-label="QR code for the APK">
        <div class="qr-plate">
          <div class="qr-code" v-html="qrSvg"></div>
          <span class="qr-mark" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2.5a2.5 2.5 0 0 0 0 5V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2.5a2.5 2.5 0 0 0 0-5z"></path>
            </svg>
          </span>
        </div>
        <figcaption>
          On a computer? Point your phone's camera here to download it on the phone.
          <span v-if="isLocalAddress" class="qr-warn">
            This page is open at {{ host }}, which your phone cannot reach. Open Cinelog from its public address to use the code.
          </span>
        </figcaption>
      </figure>
    </section>

    <section class="dl-compare" aria-label="What the app has">
      <div>
        <h2>In the app</h2>
        <ul class="feature-list">
          <li v-for="f in inApp" :key="f">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"></polyline></svg>
            {{ f }}
          </li>
        </ul>
      </div>
      <div>
        <h2>Only on the web for now</h2>
        <ul class="feature-list web">
          <li v-for="f in webOnly" :key="f">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4" width="18" height="13" rx="2"></rect><path d="M8 21h8M12 17v4"></path></svg>
            {{ f }}
          </li>
        </ul>
      </div>
    </section>

    <section class="dl-install" aria-labelledby="install-title">
      <h2 id="install-title">Installing</h2>
      <ol class="steps">
        <li>
          <strong>Download the APK on your phone</strong>
          <span>With the button above, or by scanning the code from a computer.</span>
        </li>
        <li>
          <strong>Open the file</strong>
          <span>From your notifications or the Downloads app. Android asks once to allow installs from your browser; allow it, then tap Install.</span>
        </li>
        <li>
          <strong>Sign in</strong>
          <span>With the same email and password you use here.</span>
        </li>
      </ol>
      <p class="note">
        Cinelog is not on the Play Store, so Android warns about an app from an unknown source. That warning is expected for apps installed from a file.
      </p>
    </section>
  </div>
</template>

<script setup lang="ts">
import { encode } from 'uqr'

useHead({
  title: 'Cinelog for Android',
  meta: [
    { name: 'description', content: 'Download the Cinelog Android app: your library, episode progress and upcoming episodes.' }
  ]
})

const APK = {
  version: '1.0.0',
  file: 'cinelog-v1.0.0.apk',
  path: '/downloads/cinelog-v1.0.0.apk',
}

const inApp = [
  'Library with episode progress; the next episode is one tap',
  'Upcoming episodes of the shows you watch, by air date',
  'Search and add movies and series',
  'Ratings, reviews and stats',
  'Community feed and notifications',
]

const webOnly = [
  'Collections and film universes',
  'Diary and rewatches',
  'Year in review',
  'Changing your password and deleting your account',
]

const size = ref('')
const host = ref('')
const qrSvg = ref('')

// Loopback addresses only work on the machine serving them.
const isLocalAddress = computed(() => /^(localhost|127\.|0\.0\.0\.0|\[::1\])/.test(host.value))

// Square modules on a paper plate; high error correction leaves room for the mark in the middle.
const toSvg = (text: string) => {
  const { data, size: n } = encode(text, { ecc: 'H', border: 0 })
  let path = ''
  data.forEach((row, y) => row.forEach((on, x) => { if (on) path += `M${x} ${y}h1v1h-1z` }))
  return `<svg viewBox="0 0 ${n} ${n}" shape-rendering="crispEdges" role="img" aria-label="QR code"><path d="${path}" fill="currentColor"/></svg>`
}

onMounted(async () => {
  host.value = window.location.host
  qrSvg.value = toSvg(new URL(APK.path, window.location.origin).href)
  try {
    const res = await fetch(APK.path, { method: 'HEAD' })
    const bytes = Number(res.headers.get('content-length'))
    if (res.ok && bytes > 0) size.value = `${(bytes / 1e6).toFixed(1)} MB`
  } catch {
    // Without the size the line still names the version.
  }
})
</script>

<style scoped>
.download-page {
  display: flex;
  flex-direction: column;
  gap: 64px;
  max-width: 1040px;
  margin: 0 auto;
  width: 100%;
  padding: 24px 0 32px;
}

.dl-hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 56px;
}

.dl-copy h1 {
  font-size: clamp(2.4rem, 6vw, 4.2rem);
  line-height: 0.98;
  letter-spacing: -0.035em;
  text-wrap: balance;
}

.lede {
  margin-top: 20px;
  max-width: 44ch;
  color: var(--text-secondary);
  font-size: 1.08rem;
  line-height: 1.6;
}

.dl-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px 18px;
  margin-top: 32px;
}

.dl-btn {
  padding: 14px 26px;
  font-size: 1rem;
}

.dl-btn svg {
  width: 19px;
  height: 19px;
}

.dl-facts {
  color: var(--text-muted);
  font-size: 0.88rem;
  font-variant-numeric: tabular-nums;
}

/* QR */
.dl-qr {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 300px;
  padding: 18px 18px 20px;
  border-radius: 32px;
}

.qr-plate {
  position: relative;
  padding: 20px;
  border-radius: 20px;
  background: var(--text-primary);
  color: var(--bg-primary);
}

.qr-code :deep(svg) {
  display: block;
  width: 100%;
  height: auto;
}

.qr-mark {
  position: absolute;
  top: 50%;
  left: 50%;
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  border-radius: 14px;
  background: var(--accent);
  color: var(--accent-ink);
  box-shadow: 0 0 0 6px var(--text-primary);
  transform: translate(-50%, -50%);
}

.qr-mark svg {
  width: 30px;
  height: 30px;
}

.dl-qr figcaption {
  padding: 0 4px;
  color: var(--text-secondary);
  font-size: 0.85rem;
  line-height: 1.5;
}

.qr-warn {
  display: block;
  margin-top: 8px;
  color: var(--accent);
}

/* What is in the app */
.dl-compare {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 40px;
  padding-top: 40px;
  border-top: 1px solid var(--border-subtle);
}

.dl-compare h2,
.dl-install h2 {
  margin-bottom: 18px;
  font-size: 1.3rem;
  letter-spacing: -0.02em;
}

.feature-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.feature-list li {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  color: var(--text-primary);
  font-size: 0.98rem;
  line-height: 1.45;
}

.feature-list svg {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  margin-top: 2px;
  color: var(--accent);
}

.feature-list.web li {
  color: var(--text-secondary);
}

.feature-list.web svg {
  color: var(--text-muted);
}

/* Installing */
.dl-install {
  padding-top: 40px;
  border-top: 1px solid var(--border-subtle);
}

.steps {
  list-style: none;
  counter-reset: step;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 28px;
}

.steps li {
  counter-increment: step;
  display: flex;
  flex-direction: column;
  gap: 6px;
  color: var(--text-secondary);
  font-size: 0.92rem;
  line-height: 1.55;
}

.steps li::before {
  content: counter(step);
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  margin-bottom: 8px;
  border-radius: 50%;
  background: rgba(240, 169, 59, 0.14);
  color: var(--accent);
  font-family: var(--font-heading);
  font-weight: 800;
}

.steps strong {
  color: var(--text-primary);
  font-size: 1rem;
}

.note {
  max-width: 70ch;
  margin-top: 28px;
  color: var(--text-muted);
  font-size: 0.86rem;
  line-height: 1.55;
}

@media (max-width: 860px) {
  .dl-hero {
    grid-template-columns: 1fr;
    gap: 32px;
  }

  /* On a phone the code would point at the phone itself. */
  .dl-qr {
    display: none;
  }

  .dl-compare,
  .steps {
    grid-template-columns: 1fr;
  }

  .download-page {
    gap: 44px;
    padding-top: 8px;
  }

  .dl-btn {
    width: 100%;
  }
}
</style>
