<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { pagesApi } from '@/api/pages'
import type { HistoryResponse } from '@/api/types'
import { pageError, type PageError } from '@/i18n'
import { useI18n } from 'vue-i18n'
import { usePageMeta } from '@/composables/usePageMeta'
import { DEFAULT_BRANCH } from '@/lib/wikiPath'
import WikiShell from '@/components/wiki/WikiShell.vue'
import RevisionList from '@/components/wiki/RevisionList.vue'
import PageState from '@/components/ui/PageState.vue'

const route = useRoute()
const { t } = useI18n()

const branch = computed(() => (typeof route.query.branch === 'string' && route.query.branch) || DEFAULT_BRANCH)
const slug = computed(() => (typeof route.query.slug === 'string' ? route.query.slug : ''))

const data = ref<HistoryResponse | null>(null)
const loading = ref(true)
const error = ref<PageError | null>(null)

async function load() {
  loading.value = true
  error.value = null
  try {
    data.value = await pagesApi.history(branch.value, slug.value)
  } catch (err) {
    data.value = null
    error.value = pageError(err, 'errors.load_failed')
  } finally {
    loading.value = false
  }
}

watch(() => [branch.value, slug.value], load, { immediate: true })
usePageMeta(() => ({
  title: t('page.history_title', { name: data.value?.title ?? slug.value }),
  noindex: true,
  canonicalPath: route.path,
}))
</script>

<template>
  <WikiShell :branch="branch" :slug="data?.slug ?? slug" tab="history">
    <PageState :loading="loading && !data" :error="error">
      <template v-if="data">
        <h1 class="wiki-title">{{ $t('page.history_title', { name: data.title }) }}</h1>
        <RevisionList :revisions="data.revisions" />
      </template>
    </PageState>
  </WikiShell>
</template>
