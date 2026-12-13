<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { renderMarkdown, sanitize } from '@/lib/markdown'

const props = defineProps<{
  source?: string
  html?: string
  branch?: string
}>()

const router = useRouter()

const out = computed(() =>
  props.html !== undefined ? sanitize(props.html) : renderMarkdown(props.source ?? '', props.branch ?? 'main').html,
)

function onClick(ev: MouseEvent) {
  if (ev.defaultPrevented || ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) {
    return
  }

  const a = (ev.target as HTMLElement).closest('a')
  if (!a) {
    return
  }

  const href = a.getAttribute('href') ?? ''
  if (!href || href.startsWith('#') || a.target === '_blank' || a.hasAttribute('download')) {
    return
  }

  let url: URL
  try {
    url = new URL(a.href, window.location.href)
  } catch {
    return
  }

  if (url.origin !== window.location.origin) {
    return
  }

  if (/^\/(b\/[^/]+\/media\/|git(\/|$)|api\/)/.test(url.pathname)) {
    return
  }

  ev.preventDefault()
  void router.push(`${url.pathname}${url.search}${url.hash}`)
}
</script>

<template>
  <div class="wiki-prose" @click="onClick" v-html="out" />
</template>
