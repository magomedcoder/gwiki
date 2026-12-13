<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { usePageMeta } from '@/composables/usePageMeta'
import { useCurrentBranch } from '@/composables/useCurrentBranch'
import FileBrowser from '@/components/wiki/FileBrowser.vue'
import WikiShell from '@/components/wiki/WikiShell.vue'

const route = useRoute()
const { t } = useI18n()
const branch = useCurrentBranch()
const rel = computed(() => String(route.params.rest ?? ''))

usePageMeta(() => ({ title: t('files.title'), noindex: true, canonicalPath: route.path }))
</script>

<template>
  <WikiShell :branch="branch">
    <h1 class="wiki-title">{{ $t('files.title') }}</h1>
    <FileBrowser :branch="branch" :path="rel" />
  </WikiShell>
</template>
