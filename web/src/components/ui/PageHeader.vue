<script setup lang="ts">
import Icon from '@/components/ui/Icon.vue'
import type { IconName } from '@/components/ui/Icon.vue'

defineProps<{
  title: string
  icon?: IconName
  hint?: string
}>()
</script>

<template>
  <div class="mb-4 flex flex-wrap items-start justify-between gap-3 border-b border-wiki-line pb-2">
    <div>
      <h1 class="inline-flex items-center gap-2 font-serif text-[1.75rem] font-normal leading-tight text-wiki-ink">
        <Icon v-if="icon" :name="icon" :size="22" class="text-wiki-muted" />
        {{ title }}
      </h1>
      <p v-if="hint || $slots.hint" class="mt-1 text-sm text-wiki-muted">
        <slot name="hint">{{ hint }}</slot>
      </p>
    </div>
    <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
