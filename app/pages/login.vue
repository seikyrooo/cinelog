<template>
  <div class="auth-page">
    <div class="auth-card glass-strong animate-fade-in">
      <h1 class="auth-title">Sign in</h1>
      <p class="auth-subtitle">Use the email you signed up with.</p>

      <form @submit.prevent="handleLogin" class="auth-form">
        <div class="form-group">
          <label for="auth-email">Email</label>
          <input
            id="auth-email"
            v-model="email"
            type="email"
            autocomplete="email"
            required
            placeholder="name@email.com"
            class="form-input"
          />
        </div>

        <div class="form-group">
          <label for="auth-password">Password</label>
          <div class="password-field">
            <input
              id="auth-password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              required
              placeholder="Your password"
              class="form-input"
            />
            <button type="button" class="reveal" :aria-label="showPassword ? 'Hide password' : 'Show password'" :aria-pressed="showPassword" @click="showPassword = !showPassword">
              <svg v-if="showPassword" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.2A9.8 9.8 0 0 1 12 5c5 0 9 5 9 7a11 11 0 0 1-2.6 3.4M6.1 6.1C4 7.6 3 10.2 3 12c0 2 4 7 9 7a9.6 9.6 0 0 0 4.2-1"/></svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M3 12c0-2 4-7 9-7s9 5 9 7-4 7-9 7-9-5-9-7z"/><circle cx="12" cy="12" r="3"/></svg>
            </button>
          </div>
        </div>

        <p v-if="successMessage" class="success-msg" role="status">{{ successMessage }}</p>
        <p v-if="errorMessage" class="error-msg" role="alert">{{ errorMessage }}</p>

        <button type="submit" class="btn-primary btn-full" :disabled="isLoading">
          {{ isLoading ? 'Signing in…' : 'Sign in' }}
        </button>
      </form>

      <p class="auth-footer">
        Don't have an account? <NuxtLink to="/register">Sign up</NuxtLink>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const route = useRoute()
const { goOn } = useAuthPage()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const isLoading = ref(false)
const errorMessage = ref('')
const successMessage = ref(route.query.registered ? 'Account created. Sign in below.' : '')

const handleLogin = async () => {
  isLoading.value = true
  errorMessage.value = ''

  try {
    const res: any = await $fetch(useApiUrl('/api/auth/login'), {
      method: 'POST',
      body: {
        email: email.value.trim().toLowerCase(),
        password: password.value
      }
    })

    if (res.token) {
      authStore.setAuth(res.token, res.user_id || res.user?.id, res.user)
      goOn()
    }
  } catch (err: any) {
    errorMessage.value = err?.data?.error || 'Wrong email or password.'
  } finally {
    isLoading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: calc(80vh - 100px);
}

.auth-card {
  width: 100%;
  max-width: 400px;
  padding: 32px;
  border-radius: 28px;
}

.auth-title {
  font-size: 1.6rem;
  font-weight: 800;
  margin-bottom: 6px;
  color: #ffffff;
}

.auth-subtitle {
  color: var(--text-secondary);
  font-size: 0.88rem;
  margin-bottom: 24px;
}

.form-group {
  margin-bottom: 18px;
}

.form-group label {
  display: block;
  font-size: 0.82rem;
  color: var(--text-secondary);
  margin-bottom: 6px;
  font-weight: 600;
}

.form-input {
  width: 100%;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--border-subtle);
  color: #fff;
  padding: 11px 14px;
  border-radius: 8px;
  font-family: inherit;
  font-size: 0.9rem;
  outline: none;
  transition: all 0.2s ease;
}

.form-input:focus {
  border-color: var(--accent) !important;
  background: rgba(255, 255, 255, 0.08);
  box-shadow: 0 0 0 3px var(--accent-subtle) !important;
}

.success-msg {
  color: var(--accent-success);
  font-size: 0.84rem;
  margin-bottom: 16px;
  padding: 8px 12px;
  background: rgba(127, 191, 142, 0.1);
  border: 1px solid rgba(127, 191, 142, 0.25);
  border-radius: 6px;
}

.error-msg {
  color: #ff6b6b;
  font-size: 0.84rem;
  margin-bottom: 16px;
  padding: 8px 12px;
  background: rgba(240, 169, 59, 0.1);
  border: 1px solid rgba(240, 169, 59, 0.25);
  border-radius: 6px;
}

.btn-full {
  width: 100%;
  justify-content: center;
  padding: 12px;
  margin-top: 6px;
}

.auth-footer {
  text-align: center;
  font-size: 0.85rem;
  color: var(--text-secondary);
  margin-top: 24px;
}

.auth-footer a {
  color: var(--accent);
  text-decoration: none;
  font-weight: 700;
}

.auth-footer a:hover {
  text-decoration: underline;
}

.password-field {
  position: relative;
}

.password-field .form-input {
  padding-right: 46px;
}

.reveal {
  position: absolute;
  top: 50%;
  right: 6px;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  transform: translateY(-50%);
}

.reveal:hover {
  color: var(--text-primary);
}

.reveal svg {
  width: 18px;
  height: 18px;
}

.hint {
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 0.76rem;
}

.form-input {
  border-radius: 14px !important;
}
</style>
