<script setup lang="ts">
import { ref } from 'vue'
import type { Heading } from '@/lib/markdown'
import Icon from '@/components/ui/Icon.vue'
import WikiSidebar from '@/components/wiki/WikiSidebar.vue'
import WikiTabs from '@/components/wiki/WikiTabs.vue'

defineProps<{
  branch: string
  slug?: string
  headings?: Heading[]
  tab?: 'read' | 'edit' | 'history'
}>()

const open = ref(false)
</script>

<template>
  <div class="grid gap-6 md:grid-cols-[14rem_minmax(0,1fr)]">
    <div class="md:hidden print:hidden">
      <button type="button" class="wiki-btn wiki-btn-sm" :aria-expanded="open" @click="open = !open">
        <Icon name="menu" :size="14" />{{ $t('nav.menu') }}
      </button>
    </div>
    <div :class="open ? 'block' : 'hidden md:block'">
      <WikiSidebar :branch="branch" :slug="slug" :headings="headings" />
    </div>
    <div class="min-w-0">
      <WikiTabs v-if="tab && slug !== undefined" :branch="branch" :slug="slug" :active="tab" />
      <slot />
    </div>
  </div>
</template>
