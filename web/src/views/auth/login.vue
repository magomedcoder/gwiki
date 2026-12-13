<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { localizeError } from '@/i18n'
import { useAuth } from '@/composables/useAuth'
import { useBranches } from '@/composables/useBranches'
import { invalidatePages } from '@/composables/usePages'
import { safeRedirect } from '@/lib/safeRedirect'

const route = useRoute()
const router = useRouter()
const { login } = useAuth()
const { reset } = useBranches()

const email = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  error.value = ''
  busy.value = true
  try {
    await login(email.value.trim(), password.value)
    reset()
    invalidatePages()
    const target = route.query.redirect ?? route.query.next
    await router.replace(safeRedirect(target, '/'))
  } catch (err) {
    error.value = localizeError(err, 'errors.login_failed')
    password.value = ''
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form class="surface space-y-3 bg-white p-5" @submit.prevent="submit">
    <h1 class="font-serif text-2xl text-wiki-ink">{{ $t('auth.login') }}</h1>
    <p v-if="route.query.changed" class="wiki-notice" role="status">{{ $t('auth.password_changed') }}</p>
    <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>
    <label class="wiki-label">
      {{ $t('auth.email') }}
      <input v-model="email" type="email" class="wiki-input" autocomplete="username" spellcheck="false" required autofocus />
    </label>
    <label class="wiki-label">
      {{ $t('auth.password') }}
      <input v-model="password" type="password" class="wiki-input" autocomplete="current-password" required />
    </label>
    <button type="submit" class="wiki-btn wiki-btn-solid w-full" :disabled="busy">{{ $t('auth.sign_in') }}</button>
  </form>
</template>
