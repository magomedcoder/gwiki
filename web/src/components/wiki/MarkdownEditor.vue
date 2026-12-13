<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { pagesApi } from '@/api/pages'
import MarkdownView from '@/components/wiki/MarkdownView.vue'
import MarkdownHelpModal from '@/components/wiki/MarkdownHelpModal.vue'
import MediaPanel from '@/components/wiki/MediaPanel.vue'

const props = defineProps<{
  modelValue: string
  branch: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()
const area = ref<HTMLTextAreaElement | null>(null)
const mode = ref<'edit' | 'preview'>('edit')
const previewHTML = ref('')
const previewBusy = ref(false)
const panel = ref<'upload' | 'pick' | null>(null)
const helpOpen = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

function setValue(v: string) {
  emit('update:modelValue', v)
}

function surround(before: string, after: string, placeholder: string) {
  const el = area.value
  if (!el) {
    return
  }

  const { selectionStart: s, selectionEnd: e, value } = el
  const selected = value.slice(s, e) || placeholder
  setValue(value.slice(0, s) + before + selected + after + value.slice(e))
  requestAnimationFrame(() => {
    el.focus()
    el.setSelectionRange(s + before.length, s + before.length + selected.length)
  })
}

function prefixLines(prefix: string, placeholder: string) {
  const el = area.value
  if (!el) {
    return
  }

  const { selectionStart: s, selectionEnd: e, value } = el
  const start = value.lastIndexOf('\n', s - 1) + 1
  const chunk = value.slice(start, e) || placeholder
  const next = chunk
    .split('\n')
    .map((l) => prefix + l)
    .join('\n')
  setValue(value.slice(0, start) + next + value.slice(e))
  requestAnimationFrame(() => {
    el.focus()
    el.setSelectionRange(start, start + next.length)
  })
}

function insertAtCursor(text: string) {
  const el = area.value
  const value = props.modelValue
  if (!el) {
    setValue(value + text)
    return
  }

  const s = el.selectionStart
  const e = el.selectionEnd
  setValue(value.slice(0, s) + text + value.slice(e))
  requestAnimationFrame(() => {
    el.focus()
    el.setSelectionRange(s + text.length, s + text.length)
  })
}

async function loadPreview() {
  previewBusy.value = true
  try {
    previewHTML.value = (await pagesApi.preview(props.modelValue, props.branch)).html
  } catch {
    previewHTML.value = ''
  } finally {
    previewBusy.value = false
  }
}

watch(
  [() => props.modelValue, mode],
  () => {
    clearTimeout(timer)
    if (mode.value === 'preview') {
      timer = setTimeout(loadPreview, 200)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="surface overflow-hidden">
    <div class="flex flex-wrap items-center gap-1 border-b border-wiki-line-soft bg-wiki-well px-2 py-1.5">
      <template v-if="mode === 'edit'">
        <button type="button" class="wiki-btn wiki-btn-sm font-bold" @click="surround('**', '**', t('edit.ph_text'))">
          {{ $t('edit.bold') }}
        </button>
        <button type="button" class="wiki-btn wiki-btn-sm italic" @click="surround('*', '*', t('edit.ph_text'))">
          {{ $t('edit.italic') }}
        </button>
        <button type="button" class="wiki-btn wiki-btn-sm" @click="prefixLines('## ', t('edit.ph_heading'))">
          {{ $t('edit.heading') }}
        </button>
        <button type="button" class="wiki-btn wiki-btn-sm" @click="prefixLines('- ', t('edit.ph_item'))">
          {{ $t('edit.list') }}
        </button>
        <button type="button" class="wiki-btn wiki-btn-sm font-mono" @click="surround('`', '`', t('edit.ph_code'))">
          {{ $t('edit.code') }}
        </button>
        <button
          type="button"
          class="wiki-btn wiki-btn-sm"
          @click="surround('[', t('edit.link_after'), t('edit.ph_link'))"
        >
          {{ $t('edit.link') }}
        </button>
        <span class="mx-1 h-5 border-s border-wiki-line-soft" />
        <button type="button" class="wiki-btn wiki-btn-sm" @click="panel = 'upload'">{{ $t('edit.upload_media') }}</button>
        <button type="button" class="wiki-btn wiki-btn-sm" @click="panel = 'pick'">{{ $t('edit.from_uploaded') }}</button>
        <button type="button" class="wiki-btn wiki-btn-sm" @click="helpOpen = true">{{ $t('help.title') }}</button>
      </template>
      <div class="ms-auto flex gap-1">
        <button type="button" class="wiki-btn wiki-btn-sm" :data-active="mode === 'edit'" @click="mode = 'edit'">
          {{ $t('edit.mode_edit') }}
        </button>
        <button type="button" class="wiki-btn wiki-btn-sm" :data-active="mode === 'preview'" @click="mode = 'preview'">
          {{ $t('edit.mode_preview') }}
        </button>
      </div>
    </div>

    <textarea
      v-show="mode === 'edit'"
      ref="area"
      :value="modelValue"
      class="block min-h-[26rem] w-full resize-y border-0 bg-white p-3 font-mono text-sm leading-relaxed outline-none"
      spellcheck="false"
      :aria-label="$t('edit.text')"
      @input="setValue(($event.target as HTMLTextAreaElement).value)"
    />

    <div v-if="mode === 'preview'" class="min-h-[26rem] p-4">
      <p v-if="!modelValue.trim()" class="text-sm text-wiki-faint">{{ $t('common.preview_empty') }}</p>
      <MarkdownView v-else :html="previewHTML" :class="{ 'opacity-60': previewBusy }" />
    </div>

    <Teleport to="body">
      <MediaPanel
        v-if="panel"
        :mode="panel"
        :branch="branch"
        @close="panel = null"
        @insert="insertAtCursor"
      />
      <MarkdownHelpModal v-if="helpOpen" @close="helpOpen = false" />
    </Teleport>
  </div>
</template>
