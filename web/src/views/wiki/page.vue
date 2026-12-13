<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { pagesApi } from '@/api/pages'
import type { Page } from '@/api/types'
import { pageError, type PageError } from '@/i18n'
import { useAuth } from '@/composables/useAuth'
import { usePageMeta } from '@/composables/usePageMeta'
import { usePages } from '@/composables/usePages'
import { useSite } from '@/composables/useSite'
import { renderMarkdown } from '@/lib/markdown'
import { DEFAULT_BRANCH, editPath, historyPath, pagePath } from '@/lib/wikiPath'
import WikiShell from '@/components/wiki/WikiShell.vue'
import MarkdownView from '@/components/wiki/MarkdownView.vue'
import PageState from '@/components/ui/PageState.vue'

const route = useRoute()
const site = useSite()
const { isAuthenticated } = useAuth()

const branch = computed(() => (typeof route.params.branch === 'string' && route.params.branch) || DEFAULT_BRANCH)
const requested = computed(() => String(route.params.slug ?? '').replace(/^\/+|\/+$/g, ''))

const page = ref<Page | null>(null)
const loading = ref(true)
const error = ref<PageError | null>(null)
let seq = 0

const rendered = computed(() => (page.value && !page.value.missing ? renderMarkdown(page.value.markdown, branch.value) : null))
const slug = computed(() => page.value?.slug ?? requested.value)
const isHome = computed(() => !!page.value?.home || requested.value === '')
const branchRef = computed(() => branch.value)
const { pages } = usePages(branchRef)

async function load() {
  const my = ++seq
  loading.value = true
  error.value = null
  try {
    const res = await pagesApi.get(branch.value, requested.value || site.home.value)
    if (my !== seq) {
      return
    }

    page.value = res
  } catch (err) {
    if (my !== seq) {
      return
    }

    page.value = null
    error.value = pageError(err, 'errors.load_failed')
  } finally {
    if (my === seq) {
      loading.value = false
    }
  }
}

watch(() => [branch.value, requested.value, isAuthenticated.value], load, { immediate: true })

usePageMeta(() => {
  const p = page.value
  if (!p) {
    return { title: site.name.value, noindex: true, canonicalPath: route.path }
  }

  return {
    title: isHome.value ? site.name.value : p.title,
    description: p.description,
    canonicalPath: p.canonical || p.path || route.path,
    ogType: 'article',
    noindex: p.missing || !p.indexable,
  }
})

const catalog = computed(() => requested.value === '' && error.value?.kind === 'not_found')
</script>

<template>
  <WikiShell :branch="branch" :slug="slug" :headings="rendered?.headings" :tab="page ? 'read' : undefined">
    <template v-if="catalog">
      <h1 class="wiki-title">{{ $t('page.public_catalog') }}</h1>
      <p class="mb-3 text-wiki-muted">{{ $t('page.public_catalog_desc') }}</p>
      <ul class="list-none p-0">
        <li v-for="p in pages" :key="p.slug" class="border-b border-wiki-hover">
          <RouterLink :to="pagePath(branch, p.slug, site.home.value)" class="block py-2">{{ p.title }}</RouterLink>
        </li>
      </ul>
    </template>
    <PageState v-else :loading="loading && !page" :error="error">
      <article v-if="page">
        <h1 v-if="!isHome" id="page-title" class="wiki-title">{{ page.title }}</h1>
        <p v-if="page.missing" class="text-wiki-muted">
          {{ $t('page.missing_start') }} <code class="rounded bg-wiki-bg px-1 font-mono text-sm">{{ page.slug }}</code>{{ $t('page.missing_end') }}
        </p>
        <RouterLink v-if="page.missing && isAuthenticated" :to="editPath(branch, page.slug)" class="wiki-btn mt-3">
          {{ $t('page.create') }}
        </RouterLink>
        <template v-else>
          <MarkdownView :source="page.markdown" :branch="branch" />
          <p class="mt-6 flex justify-end print:hidden">
            <RouterLink :to="historyPath(branch, page.slug)" class="text-sm text-wiki-faint hover:text-wiki-ink">
              {{ $t('page.history') }}
            </RouterLink>
          </p>
        </template>
      </article>
    </PageState>
  </WikiShell>
</template>
