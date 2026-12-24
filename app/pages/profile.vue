<template>
  <section class="profile-page">
    <div class="profile-hero">
      <div class="avatar-upload-zone" role="button" tabindex="0" aria-label="Change photo" @click="triggerFileInput" @keydown.enter.prevent="triggerFileInput" @keydown.space.prevent="triggerFileInput" @dragover.prevent="isDragging = true" @dragleave.prevent="isDragging = false" @drop.prevent="handleFileDrop" :class="{ dragging: isDragging }">
        <div class="profile-avatar" aria-hidden="true">
          <img v-if="avatarPreview || form.avatar_url" :src="getAvatarUrl(avatarPreview || form.avatar_url)" alt="Your avatar" @error="onAvatarError" />
          <span v-else>{{ initials }}</span>
        </div>
        <div class="avatar-overlay">
          <svg class="camera-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z"></path>
            <circle cx="12" cy="13" r="4"></circle>
          </svg>
          <span class="upload-label">{{ isUploadingAvatar ? 'Uploading…' : 'Change photo' }}</span>
        </div>
        <span class="camera-badge" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z" /><circle cx="12" cy="13" r="4" /></svg>
        </span>
        <input ref="fileInputRef" type="file" accept="image/png,image/jpeg,image/webp,image/gif" class="hidden-file-input" @change="handleFileSelect" />
      </div>

      <div class="profile-heading">
        <div class="profile-title-row">
          <h1>@{{ authStore.user?.username }}</h1>
          <span :class="['privacy-badge', form.is_public ? 'public' : 'private']">
            {{ form.is_public ? 'Public' : 'Private' }}
          </span>
        </div>
        <p class="muted">Your photo, bio and who can see your profile. Tap the photo to change it.</p>
      </div>
    </div>

    <div v-if="message" class="notice success animate-fade-in" role="status">{{ message }}</div>
    <div v-if="error" class="notice error animate-fade-in" role="alert">{{ error }}</div>

    <form class="profile-form surface" @submit.prevent="saveProfile">
      <div class="field-group">
        <label for="bio-input">Bio</label>
        <textarea id="bio-input" v-model="form.bio" rows="4" maxlength="280" placeholder="A line about what you like to watch"></textarea>
        <div class="char-count-row">
          <small>{{ form.bio.length }}/280 characters</small>
        </div>
      </div>

      <label class="privacy-row">
        <input v-model="form.is_public" type="checkbox" />
        <span>
          <strong>Public profile</strong>
          <small>Other people can open your profile and see your public favorites, ratings and stats.</small>
        </span>
      </label>

      <div class="actions-row">
        <button class="btn-primary" type="submit" :disabled="isSaving || isUploadingAvatar">
          <span v-if="isSaving">Saving…</span>
          <span v-else>Save changes</span>
        </button>
        <NuxtLink
          v-if="authStore.user?.username && form.is_public"
          class="btn-secondary"
          :to="`/users/${authStore.user.username}`"
        >
          View public profile
        </NuxtLink>
      </div>
    </form>

    <form class="profile-form surface account-form" @submit.prevent="submitPasswordChange">
      <h2>Password</h2>
      <p class="muted">Changing it signs you out on every other device.</p>
      <div v-if="passwordMessage" class="notice success" role="status">{{ passwordMessage }}</div>
      <div v-if="passwordError" class="notice error" role="alert">{{ passwordError }}</div>
      <div class="field-group">
        <label for="current-password">Current password</label>
        <input id="current-password" v-model="passwordForm.current" type="password" autocomplete="current-password" required />
      </div>
      <div class="field-group">
        <label for="new-password">New password</label>
        <input id="new-password" v-model="passwordForm.next" type="password" autocomplete="new-password" minlength="8" required placeholder="At least 8 characters" />
      </div>
      <div class="field-group">
        <label for="repeat-password">New password again</label>
        <input id="repeat-password" v-model="passwordForm.repeat" type="password" autocomplete="new-password" minlength="8" required />
      </div>
      <div class="actions-row">
        <button class="btn-primary" type="submit" :disabled="isChangingPassword">
          {{ isChangingPassword ? 'Saving…' : 'Change password' }}
        </button>
      </div>
    </form>

    <section class="profile-form surface account-form" aria-labelledby="data-title">
      <h2 id="data-title">Your library file</h2>
      <p class="muted">
        Download every title with its status, rating, review and progress. Import takes
        a file downloaded here, or a CSV exported from Letterboxd (watched, ratings,
        diary or watchlist) or IMDb (ratings or watchlist). Titles already in the
        library are left as they are.
      </p>
      <div v-if="dataMessage" class="notice success" role="status">{{ dataMessage }}</div>
      <div v-if="dataError" class="notice error" role="alert">{{ dataError }}</div>
      <div class="actions-row">
        <button class="btn-secondary" type="button" :disabled="isExporting" @click="downloadLibrary('csv')">Download CSV</button>
        <button class="btn-secondary" type="button" :disabled="isExporting" @click="downloadLibrary('json')">Download JSON</button>
        <button class="btn-secondary" type="button" :disabled="isImporting" @click="importInputRef?.click()">
          {{ isImporting ? 'Importing…' : 'Import a file' }}
        </button>
        <input ref="importInputRef" type="file" accept=".csv,.json,text/csv,application/json" class="hidden-file-input" @change="handleImport" />
      </div>
    </section>

    <section class="profile-form surface account-form danger-zone" aria-labelledby="delete-title">
      <h2 id="delete-title">Delete account</h2>
      <p class="muted">
        Removes your library, ratings, reviews, follows, likes and comments for good.
        Comments and likes other people left on your activity go with it.
      </p>
      <button v-if="!showDelete" class="btn-danger" type="button" @click="showDelete = true">Delete my account</button>
      <form v-else class="delete-confirm" @submit.prevent="submitDeleteAccount">
        <div v-if="deleteError" class="notice error" role="alert">{{ deleteError }}</div>
        <div class="field-group">
          <label for="delete-password">Type your password to confirm</label>
          <input id="delete-password" v-model="deletePassword" type="password" autocomplete="current-password" required />
        </div>
        <div class="actions-row">
          <button class="btn-danger" type="submit" :disabled="isDeleting || !deletePassword">
            {{ isDeleting ? 'Deleting…' : 'Delete everything' }}
          </button>
          <button class="btn-secondary" type="button" @click="showDelete = false; deletePassword = ''; deleteError = ''">Cancel</button>
        </div>
      </form>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const api = useApi()
const router = useRouter()

const isSaving = ref(false)
const isUploadingAvatar = ref(false)
const isDragging = ref(false)
const message = ref('')
const error = ref('')
const fileInputRef = ref<HTMLInputElement | null>(null)
const avatarPreview = ref('')

const form = reactive({
  bio: '',
  avatar_url: '',
  is_public: true
})

const passwordForm = reactive({ current: '', next: '', repeat: '' })
const isChangingPassword = ref(false)
const passwordMessage = ref('')
const passwordError = ref('')

const submitPasswordChange = async () => {
  passwordMessage.value = ''
  passwordError.value = ''
  if (passwordForm.next !== passwordForm.repeat) {
    passwordError.value = 'The two new passwords are not the same.'
    return
  }
  isChangingPassword.value = true
  try {
    const res = await api.changePassword(passwordForm.current, passwordForm.next)
    authStore.setToken(res.token)
    passwordForm.current = passwordForm.next = passwordForm.repeat = ''
    passwordMessage.value = 'Password changed. Other devices are signed out.'
  } catch (err: any) {
    passwordError.value = err?.data?.error || 'Could not change the password.'
  } finally {
    isChangingPassword.value = false
  }
}

const isExporting = ref(false)
const isImporting = ref(false)
const dataMessage = ref('')
const dataError = ref('')
const importInputRef = ref<HTMLInputElement | null>(null)

const downloadLibrary = async (format: 'csv' | 'json') => {
  dataMessage.value = ''
  dataError.value = ''
  isExporting.value = true
  try {
    const blob = await api.exportLibrary(format)
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `cinelog-library-${new Date().toISOString().slice(0, 10)}.${format}`
    link.click()
    URL.revokeObjectURL(url)
  } catch (err: any) {
    dataError.value = 'Could not download the library.'
  } finally {
    isExporting.value = false
  }
}

const handleImport = async (e: Event) => {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  dataMessage.value = ''
  dataError.value = ''
  isImporting.value = true
  try {
    const res = await api.importLibrary(file)
    const parts = [`${res.imported} added`]
    if (res.skipped) parts.push(`${res.skipped} already in the library`)
    if (res.unmatched) parts.push(`${res.unmatched} not found on TMDB`)
    if (res.invalid) parts.push(`${res.invalid} rows skipped as unreadable`)
    dataMessage.value = parts.join(', ') + '.'
  } catch (err: any) {
    dataError.value = err?.data?.error || 'Could not import the file.'
  } finally {
    isImporting.value = false
  }
}

const showDelete = ref(false)
const deletePassword = ref('')
const isDeleting = ref(false)
const deleteError = ref('')

const submitDeleteAccount = async () => {
  deleteError.value = ''
  isDeleting.value = true
  try {
    await api.deleteAccount(deletePassword.value)
    authStore.logout()
    router.push('/')
  } catch (err: any) {
    deleteError.value = err?.data?.error || 'Could not delete the account.'
  } finally {
    isDeleting.value = false
  }
}

const { getAvatarUrl, onAvatarError } = useFormatters()
const initials = computed(() => (authStore.user?.username || 'CL').slice(0, 2).toUpperCase())

const triggerFileInput = () => {
  if (fileInputRef.value) {
    fileInputRef.value.click()
  }
}

const handleFileSelect = async (e: Event) => {
  const target = e.target as HTMLInputElement
  if (target.files && target.files[0]) {
    await uploadAvatarFile(target.files[0])
    target.value = ''
  }
}

const handleFileDrop = async (e: DragEvent) => {
  isDragging.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files[0]) {
    await uploadAvatarFile(e.dataTransfer.files[0])
  }
}

const uploadAvatarFile = async (file: File) => {
  if (!file.type.startsWith('image/')) {
    error.value = 'Pick a JPG, PNG, WEBP or GIF image.'
    return
  }
  if (file.size > 10 * 1024 * 1024) {
    error.value = 'The image must be under 10 MB.'
    return
  }

  avatarPreview.value = URL.createObjectURL(file)
  isUploadingAvatar.value = true
  message.value = ''
  error.value = ''

  try {
    const formData = new FormData()
    formData.append('avatar', file)

    const res = await api.uploadAvatar(formData)
    if (res.data) {
      authStore.setUser(res.data)
      form.avatar_url = res.data.avatar_url || ''
      avatarPreview.value = ''
      message.value = 'Avatar updated.'
    }
  } catch (err: any) {
    console.error('Avatar upload error:', err)
    error.value = err?.data?.error || err?.response?._data?.error || err?.message || 'Failed to upload avatar image.'
  } finally {
    isUploadingAvatar.value = false
  }
}

const hydrateForm = () => {
  form.bio = authStore.user?.bio || ''
  form.avatar_url = authStore.user?.avatar_url || ''
  form.is_public = authStore.user?.is_public ?? true
}

onMounted(async () => {
  authStore.initAuth()
  if (!authStore.isAuth) {
    router.push('/login')
    return
  }

  hydrateForm()
  try {
    const res = await api.getMe()
    authStore.setUser(res.data)
    hydrateForm()
  } catch (err) {
    console.error(err)
  }
})

const saveProfile = async () => {
  isSaving.value = true
  message.value = ''
  error.value = ''

  try {
    const res = await api.updateMe({
      bio: form.bio,
      avatar_url: form.avatar_url,
      is_public: form.is_public
    })
    authStore.setUser(res.data)
    message.value = 'Profile saved.'
  } catch (err: any) {
    error.value = err?.data?.error || 'Failed to save profile.'
  } finally {
    isSaving.value = false
  }
}
</script>

<style scoped>
.profile-page {
  display: grid;
  gap: 24px;
  max-width: 760px;
  margin: 0 auto;
  padding: 0 4px;
}

.profile-form {
  padding: 28px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  border-radius: 22px;
}

.profile-hero {
  display: flex;
  align-items: center;
  gap: 24px;
  padding: 8px 0;
}

.avatar-upload-zone {
  position: relative;
  width: 104px;
  height: 104px;
  border-radius: 50%;
  cursor: pointer;
  flex-shrink: 0;
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.45);
}

.avatar-upload-zone:focus-visible,
.avatar-upload-zone.dragging {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}

.camera-badge {
  position: absolute;
  right: 0;
  bottom: 0;
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 3px solid var(--bg-primary);
  border-radius: 50%;
  background: var(--accent);
  color: var(--accent-ink);
}

.camera-badge svg {
  width: 14px;
  height: 14px;
}

.profile-avatar {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  overflow: hidden;
  background: rgba(240, 169, 59, 0.12);
  color: var(--accent);
  display: grid;
  place-items: center;
  font-weight: 800;
  font-size: 1.6rem;
}

.profile-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-overlay {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.2s ease;
  color: #ffffff;
}

.avatar-upload-zone:hover .avatar-overlay {
  opacity: 1;
}

.camera-icon {
  width: 22px;
  height: 22px;
}

.upload-label {
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  text-align: center;
}

.hidden-file-input {
  display: none;
}

.profile-heading {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.profile-title-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.profile-title-row h1 {
  font-size: clamp(1.8rem, 4vw, 2.4rem);
  letter-spacing: -0.03em;
  font-weight: 800;
  margin: 0;
  color: #ffffff;
}

.privacy-badge {
  font-size: 0.72rem;
  font-weight: 800;
  padding: 4px 12px;
  border-radius: var(--radius-control);
}

.privacy-badge.public {
  background: rgba(240, 169, 59, 0.14);
  color: var(--accent);
  border: 1px solid transparent;
}

.privacy-badge.private {
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-muted);
  border: 1px solid var(--border-subtle);
}

.muted {
  color: var(--text-secondary);
  font-size: 0.86rem;
  margin: 0;
}

.profile-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field-group label {
  font-weight: 700;
  font-size: 0.88rem;
  color: #ffffff;
}

.field-group input,
.field-group textarea {
  width: 100%;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--border-subtle);
  border-radius: 12px;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.9rem;
  padding: 12px 14px;
  transition: all 0.2s ease;
}

.field-group input:focus,
.field-group textarea:focus {
  border-color: var(--accent) !important;
  background: rgba(255, 255, 255, 0.07);
  box-shadow: 0 0 0 3px var(--accent-subtle) !important;
  outline: none;
}

.char-count-row {
  display: flex;
  justify-content: flex-end;
}

.char-count-row small,
.hint-text {
  color: var(--text-muted);
  font-size: 0.8rem;
}

.privacy-row {
  align-items: flex-start;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid var(--border-subtle);
  border-radius: 14px;
  display: flex;
  flex-direction: row;
  gap: 14px;
  padding: 16px;
  cursor: pointer;
}

.privacy-row input {
  margin-top: 3px;
  accent-color: var(--accent);
  width: 18px;
  height: 18px;
}

.privacy-row span {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.privacy-row strong {
  font-weight: 700;
  font-size: 0.9rem;
  color: #ffffff;
}

.privacy-row small {
  color: var(--text-secondary);
  font-size: 0.82rem;
}

.actions-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 6px;
}

.notice {
  border-radius: 14px;
  font-weight: 600;
  font-size: 0.88rem;
  padding: 12px 16px;
}

.notice.success {
  background: rgba(127, 191, 142, 0.12);
  border: 1px solid rgba(127, 191, 142, 0.3);
  color: var(--accent-success);
}

.notice.error {
  background: rgba(229, 72, 77, 0.1);
  border: 1px solid rgba(229, 72, 77, 0.35);
  color: #ff8a8a;
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

@media (max-width: 640px) {
  .profile-hero {
    align-items: flex-start;
    flex-direction: column;
  }
}
.account-form h2 {
  font-size: 1.2rem;
}

.account-form > .muted {
  margin-top: -12px;
  font-size: 0.86rem;
}

.danger-zone {
  border-color: rgba(229, 72, 77, 0.35);
}

.delete-confirm {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.btn-danger {
  align-self: flex-start;
  background: transparent;
  color: #ff8a8a;
  border: 1px solid rgba(229, 72, 77, 0.55);
  font-weight: 700;
  font-size: 0.88rem;
  padding: 9px 18px;
  border-radius: var(--radius-control);
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}

.btn-danger:hover:not(:disabled) {
  background: #e5484d;
  color: #ffffff;
}

.btn-danger:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>