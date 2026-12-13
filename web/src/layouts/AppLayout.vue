<script setup lang="ts">
import { RouterView } from 'vue-router'
import AppHeader from '@/components/layout/AppHeader.vue'
import AppFooter from '@/components/layout/AppFooter.vue'
</script>

<template>
  <div class="flex min-h-screen flex-col">
    <a
      href="#main"
      class="sr-only focus:not-sr-only focus:absolute focus:left-2 focus:top-2 focus:z-50 focus:bg-white focus:p-2"
    >
      {{ $t('nav.skip') }}
    </a>
    <AppHeader />
    <main id="main" class="mx-auto w-full max-w-screen-2xl flex-1 px-4 py-5">
      <RouterView />
    </main>
    <AppFooter />
  </div>
</template>
