<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { NavNode } from '@/lib/pageTree'
import { pagePath } from '@/lib/wikiPath'
import { useSite } from '@/composables/useSite'
import Icon from '@/components/ui/Icon.vue'

defineProps<{
  nodes: NavNode[]
  branch: string
  slug?: string
  open: Set<string>
}>()

const emit = defineEmits<{
  toggle: [key: string]
}>()

const site = useSite()
</script>

<template>
  <ul class="space-y-0.5">
    <li v-for="node in nodes" :key="node.key">
      <div class="flex min-w-0 items-center gap-0.5">
        <button
          v-if="node.children.length"
          type="button"
          class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-wiki-faint hover:bg-wiki-hover hover:text-wiki-ink"
          :aria-expanded="open.has(node.key)"
          @click="emit('toggle', node.key)"
        >
          <Icon name="chevron-down" :size="12" :class="open.has(node.key) ? '' : '-rotate-90'" />
        </button>
        <span v-else class="inline-block w-6 shrink-0" />
        <Icon v-if="!node.slug" name="folder" :size="13" class="shrink-0 text-wiki-faint" />
        <RouterLink
          v-if="node.slug"
          :to="pagePath(branch, node.slug, site.home.value)"
          class="min-w-0 flex-1 truncate hover:underline"
          :class="node.slug === slug ? 'font-semibold text-wiki-ink no-underline' : 'text-wiki-link'"
          :aria-current="node.slug === slug ? 'page' : undefined"
        >
          {{ node.title }}
        </RouterLink>
        <span v-else class="min-w-0 flex-1 truncate text-wiki-muted">{{ node.title }}</span>
      </div>
      <div v-if="node.children.length && open.has(node.key)" class="ms-3 border-s border-wiki-line-soft ps-1">
        <WikiNavTree :nodes="node.children" :branch="branch" :slug="slug" :open="open" @toggle="emit('toggle', $event)" />
      </div>
    </li>
  </ul>
</template>
