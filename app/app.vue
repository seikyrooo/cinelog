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
          <div v-if="authStore.isAuth" class="notif-wrapper" ref="notifWrapperRef" @focusout="closeOnFocusOut($event, 'notif')">
            <button
              ref="notifButtonRef"
              @click="toggleNotifDropdown"
              :class="['notif-bell-btn', { active: showNotifDropdown, has_unread: unreadNotifCount > 0 }]"
              title="Notifications"
              :aria-label="unreadNotifCount ? `Notifications, ${unreadNotifCount} new` : 'Notifications'"
              :aria-expanded="showNotifDropdown"
            >
              <svg class="bell-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
                <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
              </svg>
              <span v-if="unreadNotifCount > 0" class="notif-badge-pill">
                {{ unreadNotifCount > 99 ? '99+' : unreadNotifCount }}
              </span>
            </button>

            <div v-if="showNotifDropdown" class="notif-dropdown glass-strong animate-fade-in">
              <div class="notif-dropdown-header">
                <div class="notif-header-title">
                  <span class="notif-title-text">Notifications</span>
                  <span v-if="unreadNotifCount > 0" class="notif-unread-tag">{{ unreadNotifCount }} new</span>
                </div>
                <button 
                  v-if="unreadNotifCount > 0" 
                  @click="markAllAsRead" 
                  class="btn-mark-all-read"
                >
                  Mark all read
                </button>
              </div>

              <div v-if="isLoadingNotifs" class="notif-loading">
                <div class="spinner-mini"></div>
                <span>Loading…</span>
              </div>

              <div v-else-if="notifFailed" class="notif-empty">
                <p>Could not load notifications</p>
                <button type="button" class="btn-secondary" @click="loadNotifications">Try again</button>
              </div>

              <div v-else-if="notifications.length === 0" class="notif-empty">
                <svg class="empty-bell-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
                  <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
                </svg>
                <p>No notifications yet</p>
                <small>When someone follows you, or likes or comments on what you rated, it shows up here.</small>
              </div>

              <div v-else class="notif-list-scroll">
                <button
                  v-for="item in notifications"
                  :key="'notif-' + item.id"
                  type="button"
                  :class="['notif-item', { unread: !item.is_read }]"
                  @click="handleNotificationClick(item)"
                >
                  <div class="notif-actor-avatar">
                    <img 
                      v-if="item.actor?.avatar_url" 
                      :src="getAvatarUrl(item.actor.avatar_url)" 
                      alt=""
                      @error="onAvatarError"
                    />
                    <span v-else>{{ (item.actor?.username || 'C').slice(0, 1).toUpperCase() }}</span>
                    
                    <span :class="['notif-type-badge', item.type]">
                      <svg v-if="item.type === 'like'" viewBox="0 0 24 24" width="9" height="9" fill="currentColor" aria-hidden="true"><path d="M12 21s-7.5-4.6-9.5-9.2C1 8.2 3.4 4.5 7 4.5c2 0 3.6 1.1 5 2.9 1.4-1.8 3-2.9 5-2.9 3.6 0 6 3.7 4.5 7.3C19.5 16.4 12 21 12 21z"/></svg>
                      <svg v-else-if="item.type === 'comment'" viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" stroke-width="3" stroke-linejoin="round" aria-hidden="true"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
                      <svg v-else viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" aria-hidden="true"><circle cx="9" cy="8" r="4"/><path d="M2 21c0-3.9 3.1-7 7-7s7 3.1 7 7M16 4.5a4 4 0 0 1 0 7M22 21c0-3-1.8-5.5-4.4-6.5"/></svg>
                    </span>
                  </div>

                  <div class="notif-item-body">
                    <p class="notif-item-message">{{ item.message }}</p>
                    <span class="notif-item-time">{{ formatRelativeTime(item.created_at) }}</span>
                  </div>

                  <span v-if="!item.is_read" class="notif-unread-dot"></span>
                </button>
              </div>
            </div>
          </div>


          <div v-if="authStore.isAuth" ref="userMenuRef" class="user-menu" @focusout="closeOnFocusOut($event, 'user')">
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
const api = useApi()
const { getAvatarUrl, onAvatarError, formatRelativeTime } = useFormatters()
const ambient = useState<string>('ambient', () => '')
const { toast, runUndo, showToast } = useToast()

// The header tightens once the page scrolls under it.
const isScrolled = ref(false)
const onScroll = () => { isScrolled.value = window.scrollY > 12 }

watch(() => route.path, () => {
  showNotifDropdown.value = false
})

const userInitials = computed(() => {
  const name = authStore.user?.username || ''
  return name ? name.slice(0, 2).toUpperCase() : 'CL'
})

const notifWrapperRef = ref<HTMLElement | null>(null)
const showNotifDropdown = ref(false)
const unreadNotifCount = ref(0)
const notifications = ref<any[]>([])
const isLoadingNotifs = ref(false)
const notifFailed = ref(false)
let pollTimer: any = null

const toggleNotifDropdown = async () => {
  showNotifDropdown.value = !showNotifDropdown.value
  if (showNotifDropdown.value) {
    await loadNotifications()
  }
}

const loadUnreadCount = async () => {
  if (!authStore.isAuth) return
  try {
    const res = await api.getUnreadNotificationCount()
    if (res && typeof res.unread_count === 'number') {
      unreadNotifCount.value = res.unread_count
    }
  } catch {}
}

const loadNotifications = async () => {
  if (!authStore.isAuth) return
  isLoadingNotifs.value = true
  notifFailed.value = false
  try {
    const res = await api.getNotifications()
    if (res?.data) {
      notifications.value = res.data
      unreadNotifCount.value = res.unread_count || 0
    }
  } catch {
    notifFailed.value = true
  } finally {
    isLoadingNotifs.value = false
  }
}

const markAllAsRead = async () => {
  try {
    await api.markAllNotificationsAsRead()
    unreadNotifCount.value = 0
    notifications.value.forEach(n => { n.is_read = true })
  } catch {
    showToast('Could not mark them read. Try again.')
  }
}

const handleNotificationClick = async (item: any) => {
  if (!item.is_read) {
    try {
      await api.markNotificationAsRead(item.id)
      item.is_read = true
      unreadNotifCount.value = Math.max(0, unreadNotifCount.value - 1)
    } catch {}
  }
  showNotifDropdown.value = false
  if (item.type === 'follow' && item.actor?.username) router.push(`/users/${item.actor.username}`)
  else if (item.user_media_entry_id) router.push({ path: '/community', query: { post: item.user_media_entry_id } })
  else router.push('/community')
}

const skipToContent = () => document.getElementById('main')?.focus()

const userMenuRef = ref<HTMLElement | null>(null)
const showUserMenu = ref(false)
watch(() => route.fullPath, () => { showUserMenu.value = false })

const handleClickOutside = (e: MouseEvent) => {
  if (userMenuRef.value && !userMenuRef.value.contains(e.target as Node)) {
    showUserMenu.value = false
  }
  if (notifWrapperRef.value && !notifWrapperRef.value.contains(e.target as Node)) {
    showNotifDropdown.value = false
  }
}

onMounted(() => {
  loadUnreadCount()
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', onKeydown)
  document.addEventListener('visibilitychange', onVisible)
  // Only while the tab is in front; a hidden tab catches up when it comes back.
  pollTimer = setInterval(() => {
    if (document.visibilityState === 'visible') loadUnreadCount()
  }, 30000)
})

// Escape closes a header panel; if focus was inside it, it goes back to the
// button that opened it rather than to the top of the page.
const userButtonRef = ref<HTMLElement | null>(null)
const notifButtonRef = ref<HTMLElement | null>(null)
const onKeydown = (e: KeyboardEvent) => {
  if (e.key !== 'Escape') return
  const active = document.activeElement
  if (showUserMenu.value && userMenuRef.value?.contains(active)) userButtonRef.value?.focus()
  if (showNotifDropdown.value && notifWrapperRef.value?.contains(active)) notifButtonRef.value?.focus()
  showNotifDropdown.value = false
  showUserMenu.value = false
}

// Tabbing out of a header panel closes it.
const closeOnFocusOut = (e: FocusEvent, panel: 'user' | 'notif') => {
  const wrapper = panel === 'user' ? userMenuRef.value : notifWrapperRef.value
  const next = e.relatedTarget as Node | null
  if (!next || wrapper?.contains(next)) return
  if (panel === 'user') showUserMenu.value = false
  else showNotifDropdown.value = false
}

const onVisible = () => {
  if (document.visibilityState === 'visible') loadUnreadCount()
}

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', onKeydown)
  document.removeEventListener('visibilitychange', onVisible)
  if (pollTimer) clearInterval(pollTimer)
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
  transition: background 0.35s ease;
}

.site-header.scrolled .header-capsule {
  background: var(--glass-sheen), var(--glass-fill-strong);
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

/* Notifications */
.notif-wrapper {
  position: relative;
}

.notif-bell-btn {
  position: relative;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.22);
  border: none;
  color: var(--text-secondary);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}

.notif-bell-btn:hover,
.notif-bell-btn.active {
  background: rgba(255, 255, 255, 0.1);
  color: var(--text-primary);
}

.notif-bell-btn.has_unread {
  color: #ffffff;
}

.bell-svg-icon {
  width: 17px;
  height: 17px;
}

.notif-badge-pill {
  position: absolute;
  top: -4px;
  right: -4px;
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 0.65rem;
  font-weight: 900;
  padding: 1px 5px;
  border-radius: 10px;
  border: 2px solid #1c2028;
  line-height: 1.2;
}

.notif-dropdown {
  position: absolute;
  top: calc(100% + 12px);
  right: 0;
  width: 340px;
  border-radius: 20px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 10px;
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.7), 0 0 20px rgba(240, 169, 59, 0.08);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  overflow: hidden;
  z-index: 100;
}

.notif-dropdown-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  background: rgba(255, 255, 255, 0.02);
}

.notif-header-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.notif-title-text {
  font-weight: 800;
  font-size: 0.92rem;
  color: #ffffff;
}

.notif-unread-tag {
  font-size: 0.68rem;
  font-weight: 800;
  padding: 2px 6px;
  border-radius: 10px;
  background: rgba(240, 169, 59, 0.2);
  color: var(--accent);
  border: 1px solid rgba(240, 169, 59, 0.4);
}

.btn-mark-all-read {
  background: transparent;
  border: none;
  color: var(--text-muted);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.15s;
}

.btn-mark-all-read:hover {
  color: var(--accent);
}

.notif-loading {
  padding: 30px 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.spinner-mini {
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.1);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.notif-empty {
  padding: 36px 20px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.empty-bell-icon {
  width: 32px;
  height: 32px;
  color: var(--text-muted);
  opacity: 0.6;
}

.notif-empty p {
  margin: 0;
  font-weight: 700;
  font-size: 0.9rem;
  color: #ffffff;
}

.notif-empty small {
  font-size: 0.75rem;
  color: var(--text-muted);
  line-height: 1.4;
}

.notif-list-scroll {
  max-height: 380px;
  overflow-y: auto;
}

.notif-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  width: 100%;
  padding: 12px 16px;
  border: none;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: background 0.15s ease;
  position: relative;
}

.notif-item:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}

.notif-item:hover {
  background: rgba(255, 255, 255, 0.04);
}

.notif-item.unread {
  background: rgba(240, 169, 59, 0.05);
}

.notif-actor-avatar {
  position: relative;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: rgba(240, 169, 59, 0.15);
  color: var(--accent);
  display: grid;
  place-items: center;
  font-weight: 800;
  font-size: 0.85rem;
  flex-shrink: 0;
  overflow: visible;
}

.notif-actor-avatar img {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
}

.notif-type-badge {
  position: absolute;
  bottom: -2px;
  right: -2px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #161a20;
  display: grid;
  place-items: center;
  color: #ffffff;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.notif-type-badge.like {
  color: var(--accent);
}

.notif-item-body {
  flex: 1;
  min-width: 0;
}

.notif-item-message {
  margin: 0 0 3px 0;
  font-size: 0.82rem;
  color: #e5e5e5;
  line-height: 1.35;
  word-break: break-word;
}

.notif-item.unread .notif-item-message {
  color: #ffffff;
  font-weight: 600;
}

.notif-item-time {
  font-size: 0.7rem;
  color: var(--text-muted);
}

.notif-unread-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 6px var(--accent);
  margin-top: 6px;
  flex-shrink: 0;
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

@media (max-width: 640px) {
  .notif-dropdown {
    position: fixed;
    top: 64px;
    left: 10px;
    right: 10px;
    width: auto;
  }
}
</style>
