import { computed, ref } from 'vue'
import { branchesApi } from '@/api/branches'
import type { Branch } from '@/api/types'

const branches = ref<Branch[]>([])
const loaded = ref(false)
let loading: Promise<void> | null = null

export function useBranches() {
  async function refresh(): Promise<void> {
    if (loading) {
      return loading
    }

    loading = (async () => {
      try {
        branches.value = await branchesApi.list()
      } catch {
        branches.value = []
      } finally {
        loaded.value = true
        loading = null
      }
    })()

    return loading
  }

  async function ensure() {
    if (!loaded.value) {
      await refresh()
    }
  }

  function reset() {
    loaded.value = false
    branches.value = []
  }

  return {
    branches: computed(() => branches.value),
    loaded: computed(() => loaded.value),
    refresh,
    ensure,
    reset,
  }
}
