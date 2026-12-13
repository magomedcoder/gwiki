<script setup lang="ts">
import { computed, onMounted, toRef } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import type { Heading } from '@/lib/markdown'
import { useBranches } from '@/composables/useBranches'
import { usePages } from '@/composables/usePages'
import { pagePath } from '@/lib/wikiPath'
import { useSite } from '@/composables/useSite'

const props = defineProps<{
  branch: string
  slug?: string
  headings?: Heading[]
}>()

const router = useRouter()
const site = useSite()
const { branches, ensure } = useBranches()
const { pages } = usePages(toRef(props, 'branch'))

const toc = computed(() => (props.headings ?? []).filter((h) => h.level >= 2 && h.level <= 4))
const showBranches = computed(() => branches.value.length > 1)

function switchBranch(ev: Event) {
  const name = (ev.target as HTMLSelectElement).value
  void router.push(pagePath(name, ''))
}

onMounted(() => void ensure())
</script>

<template>
  <aside class="space-y-5 text-sm print:hidden" :aria-label="$t('nav.menu')">
    <div v-if="showBranches">
      <label class="wiki-label">
        <span class="text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('files.branch') }}</span>
        <select class="wiki-input py-1.5 text-sm" :value="branch" @change="switchBranch">
          <option v-for="b in branches" :key="b.name" :value="b.name">
            {{ b.name }}{{ b.public ? '' : $t('edit.branch_private') }}
          </option>
        </select>
      </label>
    </div>

    <nav v-if="toc.length" :aria-label="$t('nav.toc')">
      <h2 class="mb-1 text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('nav.toc') }}</h2>
      <ul class="space-y-1 border-s border-wiki-line-soft">
        <li v-for="h in toc" :key="h.id" :style="{ paddingInlineStart: `${(h.level - 2) * 0.75 + 0.75}rem` }">
          <a :href="`#${h.id}`" class="block text-wiki-link hover:underline">{{ h.text }}</a>
        </li>
      </ul>
    </nav>

    <nav v-if="pages.length" :aria-label="$t('nav.pages')">
      <h2 class="mb-1 text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('nav.pages') }}</h2>
      <ul class="space-y-1">
        <li v-for="p in pages" :key="p.slug">
          <RouterLink
            :to="pagePath(branch, p.slug, site.home.value)"
            class="block truncate hover:underline"
            :class="p.slug === slug ? 'font-semibold text-wiki-ink no-underline' : 'text-wiki-link'"
            :aria-current="p.slug === slug ? 'page' : undefined"
          >
            {{ p.title }}
          </RouterLink>
        </li>
      </ul>
    </nav>
  </aside>
</template>
