import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { DEFAULT_BRANCH } from '@/lib/wikiPath'

export function useCurrentBranch() {
  const route = useRoute()
  return computed(() => {
    const p = route.params.branch
    if (typeof p === 'string' && p) {
      return p
    }

    const q = route.query.branch
    if (typeof q === 'string' && q) {
      return q
    }

    return DEFAULT_BRANCH
  })
}
