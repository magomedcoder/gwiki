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
import { filesApi } from '@/api/files'
import { DEFAULT_BRANCH, joinPath, pagePath } from '@/lib/wikiPath'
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
const NEW_FOLDER = '__new__'
const slug = ref(querySlug.value)
const isNew = ref(!querySlug.value)
const folders = ref<string[]>([])
const folderChoice = ref('')
const newFolder = ref('')
const pageName = ref('')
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
    const parts = splitSlug(slug.value)
    folderChoice.value = parts.folder
    newFolder.value = ''
    pageName.value = parts.name
    content.value = form.content
    initial.value = form.content
    await loadFolders()
  } catch (err) {
    error.value = pageError(err, 'errors.load_failed')
  } finally {
    loading.value = false
  }
}

const dirty = computed(() => content.value !== initial.value)
const folderPath = computed(() => {
  if (folderChoice.value === NEW_FOLDER) {
    return newFolder.value.trim().replace(/^\/+|\/+$/g, '')
  }

  return folderChoice.value
})
const composedSlug = computed(() => (isNew.value ? joinPath(folderPath.value, pageName.value.trim()) : slug.value))
const readPath = computed(() => pagePath(branch.value, composedSlug.value, site.home.value))

function splitSlug(raw: string) {
  const clean = raw.replace(/^\/+|\/+$/g, '')
  const i = clean.lastIndexOf('/')
  if (i < 0) {
    return { folder: '', name: clean }
  }

  return { folder: clean.slice(0, i), name: clean.slice(i + 1) }
}

async function loadFolders() {
  try {
    folders.value = await filesApi.listFolders(branch.value)
  } catch {
    folders.value = []
  }
}

async function save() {
  saveError.value = ''
  const target = composedSlug.value.trim().replace(/^\/+|\/+$/g, '')
  if (!target || (isNew.value && !pageName.value.trim())) {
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
  if (isNew.value) {
    void loadFolders()
    if (b !== queryBranch.value) {
      void router.replace({ path: '/edit', query: b === DEFAULT_BRANCH ? {} : { branch: b } })
    }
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

      <div class="grid items-start gap-x-6 gap-y-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_12rem]">
        <label v-if="isNew" class="wiki-label">
          {{ $t('edit.folder') }}
          <select v-model="folderChoice" class="wiki-input">
            <option value="">{{ $t('edit.root') }}</option>
            <option v-for="f in folders" :key="f" :value="f">{{ f }}</option>
            <option :value="NEW_FOLDER">{{ $t('edit.new_folder_option') }}</option>
          </select>
        </label>
        <label v-if="isNew && folderChoice === NEW_FOLDER" class="wiki-label">
          {{ $t('edit.new_folder') }}
          <input v-model="newFolder" class="wiki-input" spellcheck="false" :placeholder="$t('edit.address_hint')" />
        </label>
        <label class="wiki-label">
          {{ isNew ? $t('edit.page_name') : $t('edit.address') }}
          <input
            v-if="isNew"
            v-model="pageName"
            class="wiki-input"
            spellcheck="false"
            :placeholder="$t('edit.address_hint')"
            required
          />
          <input v-else v-model="slug" class="wiki-input" readonly spellcheck="false" />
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
      <p v-if="isNew && composedSlug" class="mt-1 font-mono text-sm text-wiki-muted">{{ composedSlug }}.md</p>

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
