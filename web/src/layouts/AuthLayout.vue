<script setup lang="ts">
import { RouterView } from 'vue-router'
import AppFooter from '@/components/layout/AppFooter.vue'
import { useSite } from '@/composables/useSite'

const site = useSite()
</script>

<template>
  <div class="flex min-h-screen flex-col bg-wiki-bg">
    <main class="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center px-4 py-8">
      <p class="mb-4 text-center font-serif text-3xl text-wiki-ink">{{ site.name.value }}</p>
      <RouterView />
    </main>
    <AppFooter />
  </div>
</template>
