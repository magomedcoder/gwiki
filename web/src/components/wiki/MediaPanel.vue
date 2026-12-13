<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mediaApi } from '@/api/media'
import type { MediaItem } from '@/api/types'
import { localizeError } from '@/i18n'
import { useSite } from '@/composables/useSite'
import { formatBytes } from '@/lib/wikiPath'
import ModalForm from '@/components/ui/ModalForm.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import FilePick from '@/components/ui/FilePick.vue'

const props = defineProps<{
  mode: 'upload' | 'pick'
  branch: string
}>()

const emit = defineEmits<{
  close: []
  insert: [markdown: string]
}>()

const { t } = useI18n()
const site = useSite()

const items = ref<MediaItem[]>([])
const error = ref('')
const busy = ref(false)
const page = ref(0)
const PAGE_SIZE = 8

const file = ref<File | null>(null)
const folder = ref('')
const name = ref('')
const alt = ref('')
const width = ref('')
const height = ref('')

const folders = computed(() => {
  const set = new Set<string>()
  for (const item of items.value) {
    const parts = item.path.split('/')
    parts.pop()
    if (parts.length) {
      set.add(parts.join('/'))
    }
  }

  return [...set].sort()
})

const pageCount = computed(() => Math.max(1, Math.ceil(items.value.length / PAGE_SIZE)))
const visible = computed(() => items.value.slice(page.value * PAGE_SIZE, (page.value + 1) * PAGE_SIZE))

function isVideo(n: string) {
  return /\.(mp4|webm)$/i.test(n)
}

function markdownFor(item: Pick<MediaItem, 'ref' | 'name' | 'image'>, caption: string, w: string, h: string): string {
  const label = caption.trim() || item.name
  if (item.image || isVideo(item.name)) {
    const size = (w || h) && /^\d*$/.test(w + h) ? ` =${w}x${h}` : ''
    return `![${label}](${item.ref}${size})`
  }

  return `[${label}](${item.ref})`
}

async function load() {
  try {
    items.value = await mediaApi.list(props.branch)
  } catch (err) {
    error.value = localizeError(err, 'media.list_failed')
  }
}

function onPicked(f: File | null) {
  file.value = f
  if (f && !name.value) {
    name.value = f.name
  }
}

async function doUpload(overwrite = false) {
  error.value = ''
  if (!file.value) {
    error.value = t('media.choose_file')
    return
  }

  if (file.value.size > site.maxUpload.value) {
    error.value = t('media.too_large')
    return
  }

  busy.value = true
  try {
    const item = await mediaApi.upload(props.branch, file.value, folder.value.trim(), name.value.trim(), overwrite)
    emit('insert', markdownFor(item, alt.value, width.value, height.value))
    emit('close')
  } catch (err) {
    const code = (err as { code?: string }).code
    if (code === 'path_exists' && !overwrite && window.confirm(t('media.exists_overwrite'))) {
      busy.value = false
      return doUpload(true)
    }

    error.value = localizeError(err, 'media.upload_failed')
  } finally {
    busy.value = false
  }
}

function insert(item: MediaItem) {
  emit('insert', markdownFor(item, alt.value, '', ''))
  emit('close')
}

async function remove(item: MediaItem) {
  if (!window.confirm(t('media.delete_confirm', { name: item.name }))) {
    return
  }

  try {
    await mediaApi.remove(props.branch, item.path)
    items.value = items.value.filter((i) => i.path !== item.path)
    page.value = Math.min(page.value, pageCount.value - 1)
  } catch (err) {
    error.value = localizeError(err, 'media.delete_failed')
  }
}

onMounted(load)
</script>

<template>
  <ModalForm
    :title="mode === 'upload' ? $t('media.upload_title') : $t('media.pick_title')"
    :submit-label="$t('media.upload_insert')"
    :busy="busy"
    :hide-submit="mode === 'pick'"
    :wide="mode === 'pick'"
    @close="emit('close')"
    @submit="doUpload()"
  >
    <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>

    <template v-if="mode === 'upload'">
      <p class="text-sm text-wiki-muted">{{ $t('media.upload_hint') }}</p>
      <FilePick :model-value="file" @update:model-value="onPicked" />
      <label class="wiki-label">
        {{ $t('media.folder') }}
        <input v-model="folder" class="wiki-input" list="media-folders" :placeholder="$t('media.root')" />
        <datalist id="media-folders">
          <option v-for="f in folders" :key="f" :value="f" />
        </datalist>
      </label>
      <label class="wiki-label">
        {{ $t('media.file_name') }}
        <input v-model="name" class="wiki-input" />
      </label>
      <label class="wiki-label">
        {{ $t('media.alt') }}
        <input v-model="alt" class="wiki-input" />
      </label>
      <div class="grid grid-cols-2 gap-3">
        <label class="wiki-label">
          {{ $t('media.width') }}
          <input v-model="width" class="wiki-input" inputmode="numeric" pattern="\d*" />
        </label>
        <label class="wiki-label">
          {{ $t('media.height') }}
          <input v-model="height" class="wiki-input" inputmode="numeric" pattern="\d*" />
        </label>
      </div>
    </template>

    <template v-else>
      <label class="wiki-label">
        {{ $t('media.alt') }}
        <input v-model="alt" class="wiki-input" />
      </label>
      <EmptyState v-if="!items.length" :message="$t('media.empty')" />
      <ul v-else class="divide-y divide-wiki-hover">
        <li v-for="item in visible" :key="item.path" class="flex items-center gap-3 py-2">
          <img
            v-if="item.image"
            :src="item.url"
            alt=""
            class="h-12 w-12 shrink-0 rounded border border-wiki-line-soft object-cover"
          />
          <span
            v-else
            class="flex h-12 w-12 shrink-0 items-center justify-center rounded border border-wiki-line-soft bg-wiki-well text-xs text-wiki-faint"
          >
            {{ item.name.split('.').pop() }}
          </span>
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm text-wiki-ink">
              {{ item.path }}<span v-if="item.staged" class="text-wiki-faint">{{ $t('media.staged') }}</span>
            </p>
            <p class="text-xs text-wiki-faint">{{ formatBytes(item.size) }}</p>
          </div>
          <button type="button" class="wiki-btn wiki-btn-sm" @click="insert(item)">{{ $t('media.insert') }}</button>
          <button type="button" class="wiki-btn wiki-btn-sm wiki-btn-danger" @click="remove(item)">
            {{ $t('media.delete') }}
          </button>
        </li>
      </ul>
      <div v-if="pageCount > 1" class="flex items-center justify-between text-sm">
        <button type="button" class="wiki-btn wiki-btn-sm" :disabled="page === 0" @click="page--">
          {{ $t('media.prev') }}
        </button>
        <span class="text-wiki-muted">{{ page + 1 }} / {{ pageCount }}</span>
        <button type="button" class="wiki-btn wiki-btn-sm" :disabled="page >= pageCount - 1" @click="page++">
          {{ $t('media.next') }}
        </button>
      </div>
    </template>
  </ModalForm>
</template>
