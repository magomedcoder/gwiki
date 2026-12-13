<script setup lang="ts">
import { computed, onMounted, ref, toRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import type { Heading } from '@/lib/markdown'
import { filesApi } from '@/api/files'
import { useBranches } from '@/composables/useBranches'
import { usePages } from '@/composables/usePages'
import { useSite } from '@/composables/useSite'
import { ancestorKeys, buildPageTree, type NavNode } from '@/lib/pageTree'
import { pagePath } from '@/lib/wikiPath'
import WikiNavTree from '@/components/wiki/WikiNavTree.vue'

const props = defineProps<{
  branch: string
  slug?: string
  headings?: Heading[]
}>()

const router = useRouter()
const site = useSite()
const { branches, ensure } = useBranches()
const { pages } = usePages(toRef(props, 'branch'))
const folders = ref<string[]>([])
const open = ref(new Set<string>())

const toc = computed(() => (props.headings ?? []).filter((h) => h.level >= 2 && h.level <= 4))
const showBranches = computed(() => branches.value.length > 1)
const tree = computed(() => buildPageTree(pages.value, folders.value, site.home.value))

function switchBranch(ev: Event) {
  const name = (ev.target as HTMLSelectElement).value
  void router.push(pagePath(name, ''))
}

function toggle(key: string) {
  const next = new Set(open.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
  }

  open.value = next
}

function folderKeys(nodes: NavNode[]): string[] {
  const keys: string[] = []
  for (const node of nodes) {
    if (node.children.length) {
      keys.push(node.key, ...folderKeys(node.children))
    }
  }

  return keys
}

function ensureOpen(keys: string[]) {
  const next = new Set(open.value)
  let changed = false
  for (const key of keys) {
    if (!next.has(key)) {
      next.add(key)
      changed = true
    }
  }
  
  if (changed) {
    open.value = next
  }
}

async function loadFolders(name: string) {
  try {
    folders.value = await filesApi.listFolders(name)
  } catch {
    folders.value = []
  }
}

watch(
  () => props.branch,
  (name) => void loadFolders(name),
  { immediate: true },
)

watch(
  () => props.branch,
  () => {
    open.value = new Set()
  },
)

watch(
  tree,
  (nodes) => {
    if (!open.value.size) {
      ensureOpen([...folderKeys(nodes), ...ancestorKeys(props.slug ?? '')])
      return
    }

    ensureOpen(ancestorKeys(props.slug ?? ''))
  },
  { immediate: true },
)

watch(
  () => props.slug,
  (slug) => ensureOpen(ancestorKeys(slug ?? '')),
)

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

    <nav v-if="tree.length" :aria-label="$t('nav.pages')">
      <h2 class="mb-1 text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('nav.pages') }}</h2>
      <WikiNavTree :nodes="tree" :branch="branch" :slug="slug" :open="open" @toggle="toggle" />
    </nav>
  </aside>
</template>
