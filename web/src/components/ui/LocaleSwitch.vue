<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getLocale, setLocale, type AppLocale } from '@/i18n'
import { useSite } from '@/composables/useSite'

const { locale } = useI18n()
const site = useSite()
const current = computed(() => (locale.value === 'ru' ? 'ru' : 'en'))
const fallback: { code: AppLocale; label: string }[] = [
  { code: 'en', label: 'English' },
  { code: 'ru', label: 'Русский' },
]
const options = computed(() => {
  const langs = site.languages.value
  if (!langs.length) {
    return fallback
  }

  return langs.map((l) => ({
    code: (l.code === 'ru' ? 'ru' : 'en') as AppLocale,
    label: l.label || fallback.find((o) => o.code === (l.code === 'ru' ? 'ru' : 'en'))?.label || l.code,
  }))
})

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
      class="wiki-btn min-h-6 px-2 py-0 text-[11px] leading-none"
      :data-active="current === o.code"
      :aria-pressed="current === o.code"
      @click="pick(o.code)"
    >
      {{ o.label }}
    </button>
  </div>
</template>
