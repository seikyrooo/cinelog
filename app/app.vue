<template>
  <div class="app-layout">
    <NuxtLoadingIndicator color="var(--accent)" :height="3" :duration="2000" :throttle="50" />
    <NuxtRouteAnnouncer />
    <a href="#main" class="skip-link" @click.prevent="skipToContent">Skip to content</a>

    <!-- The live region stays in the page so screen readers hear each new toast. -->
    <div role="status" aria-live="polite">
      <div v-if="toast" :key="toast.id" class="toast-notification">
        <svg class="toast-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
          <polyline points="22 4 12 14.01 9 11.01"></polyline>
        </svg>
        <span>{{ toast.message }}</span>
        <button v-if="toast.undo" class="toast-undo" @click="runUndo">Undo</button>
      </div>
    </div>

    <div class="ambient" aria-hidden="true">
      <img v-if="ambient" :key="ambient" :src="ambient" alt="" />
    </div>

    <header :class="['site-header', { scrolled: isScrolled }]">
      <div class="header-capsule glass">
        <NuxtLink to="/" class="brand" aria-label="Cinelog home">
          <svg class="brand-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M3 7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2.5a2.5 2.5 0 0 0 0 5V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2.5a2.5 2.5 0 0 0 0-5z"></path>
            <line x1="14" y1="5" x2="14" y2="19" stroke-dasharray="2 2.5"></line>
          </svg>
          <span class="brand-name">Cine<em>log</em></span>
        </NuxtLink>

        <nav v-lens class="nav-links" aria-label="Main">
          <NuxtLink to="/" class="nav-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
            <span>Explore</span>
          </NuxtLink>
          <NuxtLink to="/watchlist" class="nav-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"></path></svg>
            <span>Library</span>
          </NuxtLink>
          <NuxtLink v-if="authStore.isAuth" to="/collections" class="nav-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="7" width="18" height="14" rx="2"></rect><path d="M6 4h12"></path></svg>
            <span>Collections</span>
          </NuxtLink>
          <NuxtLink to="/community" class="nav-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            <span>Community</span>
          </NuxtLink>
        </nav>

        <div class="header-right-actions">
          <NotificationBell v-if="authStore.isAuth" />

          <div v-if="authStore.isAuth" ref="userMenuRef" class="user-menu" @focusout="onMenuFocusOut">
            <button ref="userButtonRef" class="user-badge" :aria-expanded="showUserMenu" @click="showUserMenu = !showUserMenu">
              <span class="user-avatar-mini">
                <img
                  v-if="authStore.user?.avatar_url"
                  :src="getAvatarUrl(authStore.user.avatar_url)"
                  alt=""
                  @error="onAvatarError"
                />
                <span v-else aria-hidden="true">{{ userInitials }}</span>
              </span>
              <span class="user-name-text">{{ authStore.user?.username || 'Account' }}</span>
              <svg class="caret" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><polyline points="6 9 12 15 18 9"></polyline></svg>
            </button>
            <div v-if="showUserMenu" class="user-dropdown glass-strong animate-fade-in" @click="showUserMenu = false">
              <NuxtLink v-if="authStore.user?.username" :to="`/users/${authStore.user.username}`">Public profile</NuxtLink>
              <NuxtLink to="/stats">Stats</NuxtLink>
              <NuxtLink to="/profile">Settings</NuxtLink>
              <NuxtLink to="/download">Android app</NuxtLink>
              <button class="menu-logout" @click="handleLogout">Log out</button>
            </div>
          </div>
          <template v-else>
            <NuxtLink :to="{ path: '/login', query: comeBack }" class="btn-secondary btn-compact">Sign in</NuxtLink>
            <NuxtLink :to="{ path: '/register', query: comeBack }" class="btn-primary btn-compact wide-only">Sign up</NuxtLink>
          </template>
        </div>
      </div>
    </header>

    <!-- Phones and tablets: the main sections live in a tab bar at the bottom. -->
    <nav v-lens class="dock glass" aria-label="Main">
          <NuxtLink to="/" class="dock-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
            <span>Explore</span>
          </NuxtLink>
          <NuxtLink to="/watchlist" class="dock-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"></path></svg>
            <span>Library</span>
          </NuxtLink>
          <NuxtLink v-if="authStore.isAuth" to="/collections" class="dock-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="7" width="18" height="14" rx="2"></rect><path d="M6 4h12"></path></svg>
            <span>Collections</span>
          </NuxtLink>
          <NuxtLink to="/community" class="dock-item" active-class="active">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            <span>Community</span>
          </NuxtLink>
    </nav>

    <main id="main" class="main-content" tabindex="-1">
      <NuxtPage />
    </main>

    <footer class="footer">
      <div class="footer-inner">
        <p>Cinelog. Movie and TV data from TMDB; this product uses the TMDB API but is not endorsed or certified by TMDB.</p>
        <NuxtLink to="/download" class="footer-app-link">
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
            <rect x="5" y="2" width="14" height="20" rx="2" ry="2"></rect>
            <line x1="12" y1="18" x2="12.01" y2="18"></line>
          </svg>
          <span>Android app</span>
        </NuxtLink>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '~/stores/auth'

const route = useRoute()
// The header's sign-in links return here afterwards; on the auth pages
// themselves they keep whatever return page is already set.
const comeBack = computed(() => {
  if (/^\/(login|register)\b/.test(route.path)) return route.query.redirect ? { redirect: route.query.redirect } : {}
  return route.path === '/' ? {} : { redirect: route.fullPath }
})
const router = useRouter()
const authStore = useAuthStore()
const { getAvatarUrl, onAvatarError } = useFormatters()
const ambient = useState<string>('ambient', () => '')
const { toast, runUndo } = useToast()

// The header tightens once the page scrolls under it.
const isScrolled = ref(false)
const onScroll = () => { isScrolled.value = window.scrollY > 12 }

const userInitials = computed(() => {
  const name = authStore.user?.username || ''
  return name ? name.slice(0, 2).toUpperCase() : 'CL'
})

const skipToContent = () => document.getElementById('main')?.focus()

const userMenuRef = ref<HTMLElement | null>(null)
const showUserMenu = ref(false)
watch(() => route.fullPath, () => { showUserMenu.value = false })

const handleClickOutside = (e: MouseEvent) => {
  if (userMenuRef.value && !userMenuRef.value.contains(e.target as Node)) {
    showUserMenu.value = false
  }
}

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', onKeydown)
})

// Escape closes the account menu; if focus was inside it, it goes back to the
// account button rather than to the top of the page. Tabbing out closes it too.
const userButtonRef = ref<HTMLElement | null>(null)
const onKeydown = (e: KeyboardEvent) => {
  if (e.key !== 'Escape' || !showUserMenu.value) return
  if (userMenuRef.value?.contains(document.activeElement)) userButtonRef.value?.focus()
  showUserMenu.value = false
}
const onMenuFocusOut = (e: FocusEvent) => {
  const next = e.relatedTarget as Node | null
  if (next && !userMenuRef.value?.contains(next)) showUserMenu.value = false
}

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', onKeydown)
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.app-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

/* Sits below everything (z-index -1) so modals and the header keep their own layers. */
.ambient {
  position: fixed;
  inset: 0 0 auto;
  height: 85vh;
  z-index: -1;
  overflow: hidden;
  pointer-events: none;
  -webkit-mask-image: linear-gradient(180deg, #000, rgba(0, 0, 0, 0.55) 45%, transparent);
  mask-image: linear-gradient(180deg, #000, rgba(0, 0, 0, 0.55) 45%, transparent);
}

.ambient img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: blur(72px) saturate(1.6);
  opacity: 0.5;
  transform: scale(1.25);
  animation: ambientIn 0.9s ease both;
}

@keyframes ambientIn {
  from { opacity: 0; }
}

.site-header {
  position: sticky;
  top: 0;
  z-index: 50;
  padding: 12px 24px 0;
  pointer-events: none;
}

/* Content scrolling under the header fades out instead of being cut. */
.site-header::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 0 0 -18px;
  background: linear-gradient(180deg, rgba(14, 16, 21, 0.92) 30%, rgba(14, 16, 21, 0));
  opacity: 0;
  transition: opacity 0.3s ease;
}

.site-header.scrolled::before {
  opacity: 1;
}

.header-capsule {
  pointer-events: auto;
  max-width: 1240px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: 1fr auto 1fr;
  align-items: center;
  gap: 16px;
  padding: 8px 8px 8px 20px;
  border-radius: var(--radius-control);
}

/* The capsule's glass is painted by ::before. An element with backdrop-filter
   is the backdrop root of everything inside it, so with the blur on the capsule
   itself, its menus could only blur the capsule and not the page under them. */
.header-capsule.glass {
  isolation: isolate;
  background: none;
  backdrop-filter: none;
  -webkit-backdrop-filter: none;
}

.header-capsule.glass::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  border-radius: inherit;
  background: var(--glass-sheen), var(--glass-fill);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  transition: background 0.35s ease;
}

.site-header.scrolled .header-capsule::before {
  background: var(--glass-sheen), var(--glass-fill-strong);
}

@supports not ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px))) {
  .site-header .header-capsule.glass::before {
    background: var(--bg-surface);
  }
}

@media (prefers-reduced-transparency: reduce) {
  .site-header .header-capsule.glass::before {
    background: var(--bg-surface);
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }
}

.brand {
  justify-self: start;
  display: flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  font-size: 1.3rem;
  color: var(--text-primary);
}

.brand-name {
  font-family: var(--font-heading);
  letter-spacing: -0.03em;
  font-weight: 800;
}

.brand-name em {
  font-style: normal;
  font-weight: 500;
  color: var(--accent);
}

.brand-svg-icon {
  width: 22px;
  height: 22px;
  color: var(--accent);
}

.nav-links {
  display: flex;
  gap: 2px;
  padding: 3px;
  border-radius: var(--radius-control);
  background: rgba(0, 0, 0, 0.22);
  --lens-inset: 3px;
}

.nav-item {
  color: var(--text-secondary);
  text-decoration: none;
  font-weight: 600;
  font-size: 0.86rem;
  padding: 7px 15px;
  border-radius: var(--radius-control);
  display: inline-flex;
  align-items: center;
  gap: 7px;
  transition: color 0.2s ease;
}

.nav-item svg {
  width: 15px;
  height: 15px;
}

.nav-item:hover,
.nav-item.active {
  color: var(--text-primary);
}

.nav-item.active svg {
  color: var(--accent);
}

/* Tab bar (phones and tablets) */
.dock {
  display: none;
}

.user-menu {
  position: relative;
}

.caret {
  width: 14px;
  height: 14px;
  color: var(--text-muted);
}

.user-dropdown {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  z-index: 100;
  display: flex;
  flex-direction: column;
  min-width: 200px;
  padding: 6px;
  border-radius: 20px;
}

.user-dropdown a,
.user-dropdown button {
  padding: 10px 14px;
  border: none;
  border-radius: 14px;
  background: none;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 600;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.user-dropdown a:hover,
.user-dropdown button:hover {
  background: rgba(255, 255, 255, 0.08);
  color: var(--text-primary);
}

.user-dropdown .menu-logout {
  margin-top: 4px;
  color: #f0a08a;
}

.user-badge {
  cursor: pointer;
  font-family: inherit;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--text-primary);
  text-decoration: none;
  background: rgba(0, 0, 0, 0.22);
  padding: 4px 12px 4px 4px;
  border-radius: var(--radius-control);
  border: none;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}

.user-avatar-mini {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  overflow: hidden;
  background: rgba(240, 169, 59, 0.15);
  color: var(--accent);
  display: grid;
  place-items: center;
  font-size: 0.65rem;
  font-weight: 800;
  flex-shrink: 0;
  border: 1px solid rgba(255, 255, 255, 0.15);
}

.user-avatar-mini img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-name-text {
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-badge:hover {
  background: rgba(255, 255, 255, 0.1);
}

.skip-link {
  position: fixed;
  top: 12px;
  left: 12px;
  z-index: 1000;
  padding: 10px 18px;
  border-radius: var(--radius-control);
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 800;
  text-decoration: none;
  transform: translateY(-200%);
}

.skip-link:focus {
  transform: none;
}

/* Focused only by the skip link; the page itself needs no ring. */
.main-content:focus {
  outline: none;
}

.main-content {
  flex: 1;
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 28px 24px 48px;
}

.footer {
  padding: 24px 24px calc(24px + var(--dock-space));
  margin-top: auto;
  font-size: 0.82rem;
  color: var(--text-muted);
  border-top: 1px solid var(--border-subtle);
}

.footer-inner {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.footer-inner p {
  margin: 0;
}

.footer-app-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: var(--radius-control);
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--border-subtle);
  color: #d4d4d8;
  text-decoration: none;
  font-weight: 600;
  font-size: 0.78rem;
  transition: all 0.2s ease;
}

.footer-app-link:hover {
  background: rgba(240, 169, 59, 0.1);
  border-color: rgba(240, 169, 59, 0.4);
  color: #ffffff;
}

.btn-compact {
  font-size: 0.85rem;
  padding: 8px 16px;
}

.header-right-actions {
  justify-self: end;
  display: flex;
  align-items: center;
  gap: 8px;
}

@media (max-width: 1023px) {
  .header-capsule {
    grid-template-columns: 1fr auto;
    padding-left: 16px;
  }

  .nav-links,
  .caret,
  .wide-only {
    display: none;
  }

  /* Off screen but still the account button's name. */
  .user-name-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .user-badge {
    padding: 4px;
  }

  .dock {
    position: fixed;
    left: 50%;
    bottom: calc(12px + env(safe-area-inset-bottom));
    z-index: 60;
    display: flex;
    gap: 2px;
    width: min(440px, calc(100vw - 24px));
    padding: 5px;
    border-radius: var(--radius-control);
    transform: translateX(-50%);
    --lens-inset: 5px;
  }

  .dock-item {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    padding: 8px 4px 7px;
    border-radius: var(--radius-control);
    color: var(--text-secondary);
    font-size: 0.68rem;
    font-weight: 700;
    text-decoration: none;
    -webkit-tap-highlight-color: transparent;
  }

  .dock-item svg {
    width: 21px;
    height: 21px;
  }

  .dock-item.active {
    color: var(--text-primary);
  }

  .dock-item.active svg {
    color: var(--accent);
  }
}

@media (max-width: 768px) {
  .site-header {
    padding: 8px 10px 0;
  }

  .main-content {
    padding: 16px 14px 40px;
  }

  .footer {
    padding: 20px 16px calc(20px + var(--dock-space));
  }

  .footer-inner {
    flex-direction: column;
    text-align: center;
    gap: 12px;
  }
}
</style>
