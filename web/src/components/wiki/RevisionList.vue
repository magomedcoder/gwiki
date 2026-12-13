<script setup lang="ts">
import type { Revision } from '@/api/types'
import { formatDate } from '@/i18n'
import EmptyState from '@/components/ui/EmptyState.vue'

defineProps<{ revisions: Revision[] }>()
</script>

<template>
  <EmptyState v-if="!revisions.length" :message="$t('page.no_revisions')" />
  <ol v-else class="surface divide-y divide-wiki-hover">
    <li v-for="r in revisions" :key="r.hash" class="flex flex-wrap items-baseline gap-x-4 gap-y-1 px-4 py-2.5">
      <code class="rounded bg-wiki-bg px-1.5 font-mono text-xs text-wiki-muted">{{ r.hash.slice(0, 7) }}</code>
      <span class="min-w-0 flex-1 text-wiki-ink">{{ r.message }}</span>
      <span class="text-sm text-wiki-muted">{{ r.author }}</span>
      <time class="text-sm text-wiki-faint" :datetime="r.created_at">{{ formatDate(r.created_at) }}</time>
    </li>
  </ol>
</template>
