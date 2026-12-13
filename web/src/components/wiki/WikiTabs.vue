<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { useSite } from '@/composables/useSite'
import { editPath, historyPath, pagePath } from '@/lib/wikiPath'

defineProps<{
  branch: string
  slug: string
  active: 'read' | 'edit' | 'history'
}>()

const { isAuthenticated } = useAuth()
const site = useSite()
</script>

<template>
  <nav class="mb-4 flex border-b border-wiki-line print:hidden" :aria-label="$t('nav.page_actions')">
    <RouterLink
      :to="pagePath(branch, slug, site.home.value)"
      class="wiki-tab"
      :aria-current="active === 'read' ? 'page' : undefined"
    >
      {{ $t('page.read') }}
    </RouterLink>
    <RouterLink
      v-if="isAuthenticated"
      :to="editPath(branch, slug)"
      class="wiki-tab"
      :aria-current="active === 'edit' ? 'page' : undefined"
    >
      {{ $t('page.edit') }}
    </RouterLink>
    <RouterLink
      :to="historyPath(branch, slug)"
      class="wiki-tab"
      :aria-current="active === 'history' ? 'page' : undefined"
    >
      {{ $t('page.history') }}
    </RouterLink>
  </nav>
</template>
