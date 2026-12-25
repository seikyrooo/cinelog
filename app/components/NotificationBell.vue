<template>
  <div ref="wrapperRef" class="notif-wrapper" @focusout="onFocusOut">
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
</template>

<script setup lang="ts">
// The header bell: an unread count kept fresh while the tab is in front, and a
// panel with the latest notifications. Rendered only for a signed-in visitor.
const route = useRoute()
const router = useRouter()
const api = useApi()
const { showToast } = useToast()
const { getAvatarUrl, onAvatarError, formatRelativeTime } = useFormatters()

const wrapperRef = ref<HTMLElement | null>(null)
const notifButtonRef = ref<HTMLElement | null>(null)
const showNotifDropdown = ref(false)
const unreadNotifCount = ref(0)
const notifications = ref<any[]>([])
const isLoadingNotifs = ref(false)
const notifFailed = ref(false)

watch(() => route.path, () => {
  showNotifDropdown.value = false
})

const toggleNotifDropdown = async () => {
  showNotifDropdown.value = !showNotifDropdown.value
  if (showNotifDropdown.value) await loadNotifications()
}

const loadUnreadCount = async () => {
  try {
    const res = await api.getUnreadNotificationCount()
    if (typeof res?.unread_count === 'number') unreadNotifCount.value = res.unread_count
  } catch {}
}

const loadNotifications = async () => {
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
    notifications.value.forEach((n) => { n.is_read = true })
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

// Escape closes the panel and, if focus was in it, hands focus back to the
// bell. A click elsewhere or tabbing out closes it too.
const onKeydown = (e: KeyboardEvent) => {
  if (e.key !== 'Escape' || !showNotifDropdown.value) return
  if (wrapperRef.value?.contains(document.activeElement)) notifButtonRef.value?.focus()
  showNotifDropdown.value = false
}
const onClickOutside = (e: MouseEvent) => {
  if (wrapperRef.value && !wrapperRef.value.contains(e.target as Node)) showNotifDropdown.value = false
}
const onFocusOut = (e: FocusEvent) => {
  const next = e.relatedTarget as Node | null
  if (next && !wrapperRef.value?.contains(next)) showNotifDropdown.value = false
}

const onVisible = () => {
  if (document.visibilityState === 'visible') loadUnreadCount()
}
let pollTimer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  loadUnreadCount()
  document.addEventListener('click', onClickOutside)
  document.addEventListener('keydown', onKeydown)
  document.addEventListener('visibilitychange', onVisible)
  // Only while the tab is in front; a hidden tab catches up when it comes back.
  pollTimer = setInterval(() => {
    if (document.visibilityState === 'visible') loadUnreadCount()
  }, 30000)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onClickOutside)
  document.removeEventListener('keydown', onKeydown)
  document.removeEventListener('visibilitychange', onVisible)
  clearInterval(pollTimer)
})
</script>

<style scoped>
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
