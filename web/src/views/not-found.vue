<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useCurrentBranch } from '@/composables/useCurrentBranch'
import { pagePath } from '@/lib/wikiPath'

const branch = useCurrentBranch()
</script>

<template>
  <section>
    <h1 class="wiki-title">{{ $t('page.not_found') }}</h1>
    <p class="text-wiki-muted">{{ $t('page.not_found_body') }}</p>
    <p class="mt-4">
      <RouterLink :to="pagePath(branch, '')">{{ $t('common.home') }}</RouterLink>
    </p>
  </section>
</template>
