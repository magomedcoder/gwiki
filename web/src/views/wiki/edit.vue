<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { pagesApi } from '@/api/pages'
import type { EditForm } from '@/api/types'
import { localizeError, pageError, type PageError } from '@/i18n'
import { useBranches } from '@/composables/useBranches'
import { usePageMeta } from '@/composables/usePageMeta'
import { invalidatePages } from '@/composables/usePages'
import { useSite } from '@/composables/useSite'
import { DEFAULT_BRANCH, pagePath } from '@/lib/wikiPath'
import WikiShell from '@/components/wiki/WikiShell.vue'
import MarkdownEditor from '@/components/wiki/MarkdownEditor.vue'
import PageState from '@/components/ui/PageState.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const site = useSite()
const { branches, ensure } = useBranches()

const queryBranch = computed(() => (typeof route.query.branch === 'string' && route.query.branch) || DEFAULT_BRANCH)
const querySlug = computed(() => (typeof route.query.slug === 'string' ? route.query.slug : ''))

const branch = ref(queryBranch.value)
const slug = ref(querySlug.value)
const isNew = ref(!querySlug.value)
const content = ref('')
const initial = ref('')
const loading = ref(true)
const error = ref<PageError | null>(null)
const saveError = ref('')
const saving = ref(false)
let saved = false

async function load() {
  loading.value = true
  error.value = null
  branch.value = queryBranch.value
  slug.value = querySlug.value
  try {
    const form: EditForm = await pagesApi.edit(branch.value, querySlug.value)
    slug.value = form.slug || querySlug.value
    isNew.value = form.is_new || !querySlug.value
    content.value = form.content
    initial.value = form.content
  } catch (err) {
    error.value = pageError(err, 'errors.load_failed')
  } finally {
    loading.value = false
  }
}

const dirty = computed(() => content.value !== initial.value)
const readPath = computed(() => pagePath(branch.value, slug.value, site.home.value))

async function save() {
  saveError.value = ''
  const target = slug.value.trim().replace(/^\/+|\/+$/g, '')
  if (!target) {
    saveError.value = t('edit.address_required')
    return
  }

  saving.value = true
  try {
    const res = await pagesApi.save(branch.value, target, content.value)
    saved = true
    invalidatePages(branch.value)
    await router.push(res.path || pagePath(branch.value, res.slug, site.home.value))
  } catch (err) {
    saveError.value = localizeError(err, 'errors.save_failed')
  } finally {
    saving.value = false
  }
}

function onBeforeUnload(ev: BeforeUnloadEvent) {
  if (dirty.value && !saved) {
    ev.preventDefault()
  }
}

watch(() => [queryBranch.value, querySlug.value], load)
watch(branch, (b) => {
  if (isNew.value && b !== queryBranch.value) {
    void router.replace({ path: '/edit', query: b === DEFAULT_BRANCH ? {} : { branch: b } })
  }
})

usePageMeta(() => ({
  title: isNew.value ? t('page.new_title') : t('page.edit_title', { name: slug.value }),
  noindex: true,
  canonicalPath: route.path,
}))

onMounted(() => {
  void ensure()
  void load()
  window.addEventListener('beforeunload', onBeforeUnload)
})
onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))

onBeforeRouteLeave(() => {
  if (dirty.value && !saved) {
    return window.confirm(t('edit.leave_confirm'))
  }
})
</script>

<template>
  <WikiShell :branch="branch" :slug="isNew ? undefined : slug" tab="edit">
    <PageState :loading="loading" :error="error">
      <h1 class="wiki-title">{{ isNew ? $t('page.new_title') : $t('page.edit_title', { name: slug }) }}</h1>
      <p v-if="saveError" class="wiki-alert" role="alert">{{ saveError }}</p>

      <div class="grid items-start gap-x-6 gap-y-3 md:grid-cols-[minmax(0,1fr)_12rem]">
        <label class="wiki-label">
          {{ $t('edit.address') }}
          <input
            v-model="slug"
            class="wiki-input"
            :readonly="!isNew"
            spellcheck="false"
            :placeholder="$t('edit.address_hint')"
            required
          />
        </label>
        <label class="wiki-label">
          {{ $t('edit.branch') }}
          <select v-if="isNew && branches.length" v-model="branch" class="wiki-input">
            <option v-for="b in branches" :key="b.name" :value="b.name">
              {{ b.name }}{{ b.public ? '' : $t('edit.branch_private') }}
            </option>
          </select>
          <input v-else class="wiki-input" :value="branch" readonly />
        </label>
      </div>

      <div class="mt-4">
        <MarkdownEditor v-model="content" :branch="branch" />
      </div>

      <div class="mt-4 flex flex-wrap items-center gap-3">
        <button type="button" class="wiki-btn wiki-btn-solid" :disabled="saving" @click="save">
          {{ $t('common.save') }}
        </button>
        <RouterLink :to="isNew ? pagePath(branch, '') : readPath">{{ $t('common.cancel') }}</RouterLink>
      </div>
    </PageState>
  </WikiShell>
</template>
