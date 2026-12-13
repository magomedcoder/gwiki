import { ref, watch, type Ref } from 'vue'
import { pagesApi } from '@/api/pages'
import type { PageLink } from '@/api/types'

const cache = new Map<string, PageLink[]>()

export function invalidatePages(branch?: string) {
  if (branch) {
    cache.delete(branch)
  } else {
    cache.clear()
  }
}

export function usePages(branch: Ref<string>) {
  const pages = ref<PageLink[]>([])

  async function load(name: string) {
    const hit = cache.get(name)
    if (hit) {
      pages.value = hit
    }

    try {
      const list = await pagesApi.list(name)
      cache.set(name, list)
      if (branch.value === name) {
        pages.value = list
      }
    } catch {
      if (!hit && branch.value === name) {
        pages.value = []
      }
    }
  }

  watch(branch, (b) => void load(b), { immediate: true })

  return { pages, reload: () => load(branch.value) }
}
