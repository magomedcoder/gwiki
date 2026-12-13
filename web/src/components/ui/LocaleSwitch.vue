<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getLocale, setLocale, type AppLocale } from '@/i18n'

const { locale } = useI18n()
const current = computed(() => (locale.value === 'ru' ? 'ru' : 'en'))
const options: { code: AppLocale; label: string }[] = [
  { code: 'en', label: 'EN' },
  { code: 'ru', label: 'RU' },
]

function pick(code: AppLocale) {
  if (code !== getLocale()) {
    setLocale(code)
  }
}
</script>

<template>
  <div class="inline-flex items-center gap-1" role="group" :aria-label="$t('nav.language')">
    <button
      v-for="o in options"
      :key="o.code"
      type="button"
      class="wiki-btn wiki-btn-sm"
      :data-active="current === o.code"
      :aria-pressed="current === o.code"
      @click="pick(o.code)"
    >
      {{ o.label }}
    </button>
  </div>
</template>
