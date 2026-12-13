<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatBytes } from '@/lib/wikiPath'
import Icon from '@/components/ui/Icon.vue'

const props = defineProps<{
  modelValue: File | null
  accept?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [file: File | null]
}>()

const input = ref<HTMLInputElement | null>(null)
const over = ref(false)

const label = computed(() => {
  const f = props.modelValue
  if (!f) {
    return ''
  }

  return `${f.name} · ${formatBytes(f.size)}`
})

function setFile(f: File | null) {
  emit('update:modelValue', f)
}

function onChange(ev: Event) {
  setFile((ev.target as HTMLInputElement).files?.[0] ?? null)
}

function onDrop(ev: DragEvent) {
  over.value = false
  const f = ev.dataTransfer?.files?.[0] ?? null
  setFile(f)
  if (input.value) {
    input.value.value = ''
  }
}

function open() {
  input.value?.click()
}

function onKey(ev: KeyboardEvent) {
  if (ev.key === 'Enter' || ev.key === ' ') {
    ev.preventDefault()
    open()
  }
}
</script>

<template>
  <div
    class="flex cursor-pointer flex-col items-center gap-2 rounded border border-dashed bg-wiki-well px-4 py-5 text-center transition-colors"
    :class="over ? 'border-wiki-ink bg-wiki-bg' : 'border-wiki-line'"
    role="button"
    tabindex="0"
    :aria-label="$t('media.choose_file')"
    @click="open"
    @keydown="onKey"
    @dragenter.prevent="over = true"
    @dragover.prevent="over = true"
    @dragleave.prevent="over = false"
    @drop.prevent="onDrop"
  >
    <input ref="input" type="file" class="sr-only" :accept="accept" @change="onChange" @click.stop />
    <Icon name="upload" :size="22" class="text-wiki-muted" />
    <span class="wiki-btn wiki-btn-sm pointer-events-none">{{ $t('media.choose_file') }}</span>
    <p v-if="modelValue" class="m-0 max-w-full truncate text-sm text-wiki-ink">{{ label }}</p>
    <p v-else class="m-0 text-sm text-wiki-faint">{{ $t('media.no_file') }}</p>
    <p class="m-0 text-xs text-wiki-faint">{{ $t('media.drop_hint') }}</p>
  </div>
</template>
