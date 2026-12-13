<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { filesApi } from '@/api/files'
import type { FilesView } from '@/api/types'
import { localizeError, pageError, formatDate, type PageError } from '@/i18n'
import { useBranches } from '@/composables/useBranches'
import { useSite } from '@/composables/useSite'
import { invalidatePages } from '@/composables/usePages'
import { filesPath, joinPath, pagePath, parentPath } from '@/lib/wikiPath'
import PageState from '@/components/ui/PageState.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import ModalForm from '@/components/ui/ModalForm.vue'
import FilePick from '@/components/ui/FilePick.vue'
import Icon from '@/components/ui/Icon.vue'

const props = defineProps<{
  branch: string
  path: string
}>()

const { t } = useI18n()
const router = useRouter()
const site = useSite()
const { branches, ensure } = useBranches()

const view = ref<FilesView | null>(null)
const loading = ref(true)
const error = ref<PageError | null>(null)
const actionError = ref('')
const busy = ref(false)
const copied = ref(false)

type Dialog = null | 'upload' | 'create' | 'move' | 'delete'
const dialog = ref<Dialog>(null)
const target = ref('')
const nameField = ref('')
const contentField = ref('')
const asDir = ref(false)
const overwrite = ref(false)
const fileField = ref<File | null>(null)
const moveTo = ref('')
const folders = ref<string[]>([])
const folderField = ref('')

const folder = computed(() => (view.value?.is_dir ? view.value.path : parentPath(view.value?.path ?? props.path)))
const cloneCommand = computed(() => (view.value?.clone_url ? `git clone ${view.value.clone_url}` : ''))

async function load() {
  loading.value = true
  error.value = null
  try {
    view.value = await filesApi.browse(props.branch, props.path.replace(/^\/+|\/+$/g, ''))
  } catch (err) {
    view.value = null
    error.value = pageError(err, 'errors.load_failed')
  } finally {
    loading.value = false
  }
}

function open(kind: Exclude<Dialog, null>, entryPath = '') {
  actionError.value = ''
  target.value = entryPath
  nameField.value = ''
  contentField.value = ''
  asDir.value = false
  overwrite.value = false
  fileField.value = null
  moveTo.value = entryPath
  folderField.value = folder.value
  dialog.value = kind
  if (kind === 'create' || kind === 'upload') {
    void loadFolders()
  }
}

async function loadFolders() {
  try {
    folders.value = await filesApi.listFolders(props.branch)
  } catch {
    folders.value = []
  }
}

function close() {
  dialog.value = null
}

async function run(fn: () => Promise<void>) {
  busy.value = true
  actionError.value = ''
  try {
    await fn()
    invalidatePages(props.branch)
    close()
    await load()
  } catch (err) {
    actionError.value = localizeError(err, 'errors.save_failed')
  } finally {
    busy.value = false
  }
}

function submit() {
  if (dialog.value === 'upload') {
    if (!fileField.value) {
      actionError.value = t('media.choose_file')
      return
    }

    const f = fileField.value
    return run(async () => {
      await filesApi.upload(props.branch, folderField.value, f, nameField.value.trim(), overwrite.value)
    })
  }

  if (dialog.value === 'create') {
    return run(async () => {
      await filesApi.createFile(props.branch, folderField.value, nameField.value.trim(), contentField.value, asDir.value)
    })
  }

  if (dialog.value === 'move') {
    return run(async () => {
      const res = await filesApi.move(props.branch, target.value, moveTo.value.trim())
      await router.replace(filesPath(props.branch, parentPath(res.path)))
    })
  }

  if (dialog.value === 'delete') {
    return run(async () => {
      await filesApi.remove(props.branch, target.value)
      if (view.value && !view.value.is_dir && target.value === view.value.path) {
        await router.replace(filesPath(props.branch, parentPath(target.value)))
      }
    })
  }
}

function onPicked(f: File | null) {
  fileField.value = f
  if (f && !nameField.value) {
    nameField.value = f.name
  }
}

function switchBranch(ev: Event) {
  void router.push(filesPath((ev.target as HTMLSelectElement).value, ''))
}

async function copyClone() {
  try {
    await navigator.clipboard.writeText(cloneCommand.value)
    copied.value = true
    setTimeout(() => (copied.value = false), 1500)
  } catch {}
}

const titles: Record<Exclude<Dialog, null>, string> = {
  upload: 'files.upload',
  create: 'files.create_file',
  move: 'files.move',
  delete: 'files.delete',
}

watch(() => [props.branch, props.path], load)
onMounted(() => {
  void ensure()
  void load()
})
</script>

<template>
  <PageState :loading="loading && !view" :error="error">
    <div v-if="view" class="space-y-4">
      <div class="flex flex-wrap items-center gap-3">
        <label v-if="branches.length > 1" class="flex items-center gap-2 text-sm text-wiki-muted">
          {{ $t('files.branch') }}
          <select class="wiki-input w-auto py-1 text-sm" :value="branch" @change="switchBranch">
            <option v-for="b in branches" :key="b.name" :value="b.name">{{ b.name }}</option>
          </select>
        </label>
        <nav class="flex min-w-0 flex-1 flex-wrap items-center gap-1 text-sm" :aria-label="$t('files.breadcrumbs')">
          <RouterLink :to="filesPath(branch, '')">{{ branch }}</RouterLink>
          <template v-for="c in view.crumbs" :key="c.path">
            <span class="text-wiki-faint">/</span>
            <RouterLink :to="filesPath(branch, c.path)">{{ c.name }}</RouterLink>
          </template>
        </nav>
        <div v-if="view.can_edit" class="flex flex-wrap gap-1.5">
          <button type="button" class="wiki-btn wiki-btn-sm" @click="open('upload')">
            <Icon name="upload" :size="14" />{{ $t('files.upload') }}
          </button>
          <button type="button" class="wiki-btn wiki-btn-sm" @click="open('create')">
            <Icon name="plus" :size="14" />{{ $t('files.create_file') }}
          </button>
        </div>
      </div>

      <template v-if="view.is_dir">
        <div class="surface overflow-x-auto">
          <table class="wiki-table">
            <thead>
              <tr>
                <th>{{ $t('files.col_name') }}</th>
                <th class="w-28">{{ $t('files.col_size') }}</th>
                <th class="hidden w-56 sm:table-cell" />
                <th v-if="view.can_edit" class="w-40">{{ $t('files.col_actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="path.replace(/^\/+|\/+$/g, '')">
                <td colspan="4">
                  <RouterLink :to="filesPath(branch, parentPath(view.path))" class="inline-flex items-center gap-2">
                    <Icon name="arrow-up" :size="14" />..
                  </RouterLink>
                </td>
              </tr>
              <tr v-for="e in view.entries" :key="e.path">
                <td>
                  <RouterLink :to="filesPath(branch, e.path)" class="inline-flex items-center gap-2">
                    <Icon :name="e.kind === 'dir' ? 'folder' : 'file'" :size="15" class="text-wiki-muted" />
                    {{ e.name }}
                  </RouterLink>
                </td>
                <td class="text-wiki-muted">{{ e.kind === 'dir' ? '' : e.size_text }}</td>
                <td class="hidden text-wiki-faint sm:table-cell">
                  <RouterLink v-if="e.page_slug" :to="pagePath(branch, e.page_slug, site.home.value)">
                    {{ $t('files.open_page') }}
                  </RouterLink>
                  <span v-else-if="e.updated">{{ formatDate(e.updated) }}</span>
                </td>
                <td v-if="view.can_edit">
                  <div class="flex gap-1">
                    <button type="button" class="wiki-btn wiki-btn-sm" :title="$t('files.move')" @click="open('move', e.path)">
                      <Icon name="move" :size="14" />
                    </button>
                    <button
                      type="button"
                      class="wiki-btn wiki-btn-sm wiki-btn-danger"
                      :title="$t('files.delete')"
                      @click="open('delete', e.path)"
                    >
                      <Icon name="trash" :size="14" />
                    </button>
                  </div>
                </td>
              </tr>
              <tr v-if="!view.entries.length">
                <EmptyState as="td" :colspan="4" :message="$t('files.empty')" />
              </tr>
            </tbody>
          </table>
        </div>
      </template>

      <section v-else class="surface">
        <div class="flex flex-wrap items-center gap-2 border-b border-wiki-line-soft bg-wiki-well px-3 py-2">
          <Icon name="file" :size="15" class="text-wiki-muted" />
          <span class="min-w-0 flex-1 truncate font-mono text-sm">{{ view.path }}</span>
          <RouterLink
            v-if="view.page_slug"
            :to="pagePath(branch, view.page_slug, site.home.value)"
            class="wiki-btn wiki-btn-sm"
          >
            {{ $t('files.open_page') }}
          </RouterLink>
          <template v-if="view.can_edit">
            <button type="button" class="wiki-btn wiki-btn-sm" @click="open('move', view.path)">
              <Icon name="move" :size="14" />{{ $t('files.move') }}
            </button>
            <button type="button" class="wiki-btn wiki-btn-sm wiki-btn-danger" @click="open('delete', view.path)">
              <Icon name="trash" :size="14" />{{ $t('files.delete') }}
            </button>
          </template>
        </div>
        <div class="p-3">
          <img v-if="view.image && view.raw_url" :src="view.raw_url" alt="" class="max-w-full" />
          <video v-else-if="view.video && view.raw_url" :src="view.raw_url" controls playsinline class="max-w-full" />
          <pre
            v-else-if="view.content !== undefined && view.content !== ''"
            class="max-h-[32rem] overflow-auto whitespace-pre-wrap break-words font-mono text-sm"
          >{{ view.content }}</pre>
          <p v-else-if="view.size === 0" class="text-sm text-wiki-muted">{{ $t('files.empty') }}</p>
          <p v-else class="text-sm text-wiki-muted">{{ $t('files.binary') }}</p>
        </div>
      </section>

      <section v-if="view.clone_url" class="surface p-3 text-sm">
        <h2 class="mb-2 font-semibold text-wiki-ink">{{ $t('files.git_title') }}</h2>
        <div class="flex items-center gap-2">
          <code class="min-w-0 flex-1 truncate rounded bg-wiki-bg px-2 py-1.5 font-mono text-xs">{{ cloneCommand }}</code>
          <button type="button" class="wiki-btn wiki-btn-sm" @click="copyClone">
            <Icon :name="copied ? 'check' : 'copy'" :size="14" />
          </button>
        </div>
        <p class="mt-2 text-wiki-muted">{{ $t('files.git_auth') }}</p>
      </section>
    </div>

    <ModalForm
      v-if="dialog"
      :title="$t(titles[dialog])"
      :busy="busy"
      :submit-label="dialog === 'delete' ? $t('files.delete') : dialog === 'move' ? $t('files.move') : $t('common.save')"
      @close="close"
      @submit="submit"
    >
      <p v-if="actionError" class="wiki-alert" role="alert">{{ actionError }}</p>

      <template v-if="dialog === 'upload'">
        <FilePick :model-value="fileField" @update:model-value="onPicked" />
        <label class="wiki-label">
          {{ $t('files.folder') }}
          <select v-model="folderField" class="wiki-input">
            <option value="">{{ $t('media.root') }}</option>
            <option v-for="f in folders" :key="f" :value="f">{{ f }}</option>
          </select>
        </label>
        <label class="wiki-label">
          {{ $t('files.name') }}
          <input v-model="nameField" class="wiki-input" />
        </label>
        <label class="flex items-center gap-2 text-sm"><input v-model="overwrite" type="checkbox" />{{ $t('files.overwrite') }}</label>
      </template>

      <template v-else-if="dialog === 'create'">
        <label class="wiki-label">
          {{ $t('files.folder') }}
          <select v-model="folderField" class="wiki-input">
            <option value="">{{ $t('media.root') }}</option>
            <option v-for="f in folders" :key="f" :value="f">{{ f }}</option>
          </select>
        </label>
        <label class="wiki-label">
          {{ $t('files.name') }}
          <input v-model="nameField" class="wiki-input" required />
        </label>
        <label class="flex items-center gap-2 text-sm"><input v-model="asDir" type="checkbox" />{{ $t('files.create_dir') }}</label>
        <label v-if="!asDir" class="wiki-label">
          {{ $t('files.content') }}
          <textarea v-model="contentField" rows="8" class="wiki-input font-mono text-sm" />
        </label>
      </template>

      <template v-else-if="dialog === 'move'">
        <label class="wiki-label">
          {{ $t('files.from') }}
          <input :value="target" class="wiki-input" readonly />
        </label>
        <label class="wiki-label">
          {{ $t('files.to') }}
          <input v-model="moveTo" class="wiki-input" required />
        </label>
      </template>

      <template v-else-if="dialog === 'delete'">
        <p class="text-sm">{{ $t('js.files.delete_confirm', { name: target }) }}</p>
      </template>
    </ModalForm>
  </PageState>
</template>
