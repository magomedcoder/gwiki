<script setup lang="ts">
import { watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { PageError } from '@/i18n'
import { useAuth } from '@/composables/useAuth'
import NotFoundView from '@/views/not-found.vue'

const props = defineProps<{
  loading?: boolean
  error?: PageError | string | null
}>()

const route = useRoute()
const router = useRouter()
const { setUser } = useAuth()

function kind(error: PageError | string | null | undefined) {
  return typeof error === 'object' && error ? error.kind : ''
}

function message(error: PageError | string | null | undefined) {
  if (!error) {
    return ''
  }

  if (typeof error === 'string') {
    return error
  }

  return error.kind === 'message' ? error.text : ''
}

watch(
  () => kind(props.error),
  (k) => {
    if (k === 'unauthorized' && route.meta.requiresAuth) {
      setUser(null)
      void router.replace({ name: 'login', query: { redirect: route.fullPath } })
    }
  },
  { immediate: true },
)
</script>

<template>
  <p v-if="loading" class="py-8 text-sm text-wiki-muted">{{ $t('common.loading') }}</p>
  <p v-else-if="kind(error) === 'unauthorized'" class="py-8 text-sm text-wiki-muted">{{ $t('common.loading') }}</p>
  <NotFoundView v-else-if="kind(error) === 'not_found'" />
  <p v-else-if="message(error)" class="wiki-alert" role="alert">{{ message(error) }}</p>
  <slot v-else />
</template>
