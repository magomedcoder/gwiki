<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { authApi } from '@/api/auth'
import { localizeError } from '@/i18n'
import { useAuth } from '@/composables/useAuth'
import PageHeader from '@/components/ui/PageHeader.vue'

const router = useRouter()
const { setUser } = useAuth()

const current = ref('')
const next = ref('')
const confirm = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  error.value = ''
  busy.value = true
  try {
    await authApi.changePassword(current.value, next.value, confirm.value)
    setUser(null)
    await router.replace({ name: 'login', query: { changed: '1' } })
  } catch (err) {
    error.value = localizeError(err, 'js.password_failed')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="mx-auto max-w-md">
    <PageHeader :title="$t('auth.change_password')" :hint="$t('auth.change_password_hint')" />
    <form class="space-y-3" @submit.prevent="submit">
      <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>
      <label class="wiki-label">
        {{ $t('auth.current_password') }}
        <input v-model="current" type="password" class="wiki-input" autocomplete="current-password" required />
      </label>
      <label class="wiki-label">
        {{ $t('auth.new_password') }}
        <input v-model="next" type="password" class="wiki-input" autocomplete="new-password" required />
      </label>
      <label class="wiki-label">
        {{ $t('auth.confirm_password') }}
        <input v-model="confirm" type="password" class="wiki-input" autocomplete="new-password" required />
      </label>
      <button type="submit" class="wiki-btn wiki-btn-solid" :disabled="busy">{{ $t('auth.save') }}</button>
    </form>
  </section>
</template>
