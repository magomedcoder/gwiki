<script setup lang="ts">
import LocaleSwitch from '@/components/ui/LocaleSwitch.vue'

const year = new Date().getFullYear()
</script>

<template>
  <footer class="mt-auto border-t border-wiki-line-soft bg-wiki-bg print:hidden">
    <div class="mx-auto flex max-w-screen-2xl flex-wrap items-center justify-between gap-2 px-4 py-1.5 text-xs text-wiki-muted">
      <span>
        {{ $t('footer.copyright', { year }) }}
        <span aria-hidden="true"> · </span>
        {{ $t('footer.powered_by') }}
        <a
          class="font-medium text-wiki-fg underline decoration-wiki-line underline-offset-2 hover:text-wiki-accent"
          href="https://github.com/magomedcoder/gwiki"
          rel="noopener noreferrer"
          target="_blank"
        >GWiki</a>
      </span>
      <LocaleSwitch />
    </div>
  </footer>
</template>
