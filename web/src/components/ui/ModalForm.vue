<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import Icon from '@/components/ui/Icon.vue'

const props = defineProps<{
  title: string
  submitLabel?: string
  busy?: boolean
  hideSubmit?: boolean
  wide?: boolean
  xl?: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: []
}>()

const visible = ref(true)
const dialogRef = ref<HTMLElement | null>(null)
let previousFocus: Element | null = null
let closing = false

const FOCUSABLE = 'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'

function focusables(): HTMLElement[] {
  if (!dialogRef.value) {
    return []
  }

  return Array.from(dialogRef.value.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
    (el) => !el.hasAttribute('disabled') && el.tabIndex !== -1,
  )
}

function requestClose() {
  if (closing) {
    return
  }

  closing = true
  visible.value = false
}

function onAfterLeave() {
  emit('close')
}

function onKey(ev: KeyboardEvent) {
  if (ev.key === 'Escape') {
    requestClose()
    return
  }

  if (ev.key !== 'Tab' || !dialogRef.value) {
    return
  }

  const list = focusables()
  if (!list.length) {
    return
  }

  const first = list[0]!
  const last = list[list.length - 1]!
  const active = document.activeElement
  if (ev.shiftKey) {
    if (active === first || !dialogRef.value.contains(active)) {
      ev.preventDefault()
      last.focus()
    }
  } else if (active === last) {
    ev.preventDefault()
    first.focus()
  }
}

onMounted(async () => {
  previousFocus = document.activeElement
  window.addEventListener('keydown', onKey)
  await nextTick()
  const list = focusables()
  if (list.length) {
    list[0]!.focus()
  } else {
    dialogRef.value?.focus()
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  if (previousFocus instanceof HTMLElement) {
    previousFocus.focus()
  }
})
</script>

<template>
  <Transition name="modal" appear @after-leave="onAfterLeave">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-wiki-ink/30 p-4 sm:p-6"
      @click.self="requestClose"
    >
      <div
        ref="dialogRef"
        class="my-auto flex max-h-[calc(100vh-2rem)] w-full flex-col overflow-hidden rounded border border-wiki-line bg-white shadow-xl outline-none sm:max-h-[calc(100vh-3rem)]"
        :class="props.xl ? 'max-w-4xl' : props.wide ? 'max-w-2xl' : 'max-w-md'"
        role="dialog"
        aria-modal="true"
        tabindex="-1"
      >
        <div class="flex shrink-0 items-center justify-between border-b border-wiki-line-soft bg-wiki-well px-4 py-3">
          <h2 class="font-serif text-lg text-wiki-ink">{{ title }}</h2>
          <button
            type="button"
            class="inline-flex cursor-pointer border-0 bg-transparent p-0 text-wiki-muted hover:text-wiki-ink"
            :aria-label="$t('common.close')"
            @click="requestClose"
          >
            <Icon name="close" />
          </button>
        </div>
        <form class="flex min-h-0 flex-1 flex-col" @submit.prevent="!busy && emit('submit')">
          <div class="min-h-0 flex-1 space-y-3 overflow-y-auto overscroll-contain px-4 py-3">
            <slot />
          </div>
          <div class="flex shrink-0 justify-end gap-2 border-t border-wiki-line-soft px-4 py-3">
            <button type="button" class="wiki-btn" @click="requestClose">
              {{ hideSubmit ? $t('common.close') : $t('common.cancel') }}
            </button>
            <button v-if="!hideSubmit" type="submit" class="wiki-btn wiki-btn-solid" :disabled="busy">
              {{ submitLabel || $t('common.ok') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Transition>
</template>
