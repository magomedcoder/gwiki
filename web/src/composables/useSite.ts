import { computed, ref } from 'vue'
import { siteApi } from '@/api/site'
import type { Language } from '@/api/types'
import { i18n } from '@/i18n'

const name = ref('')
const publicURL = ref('')
const home = ref('README')
const defaultBranch = ref('main')
const gitEnabled = ref(false)
const maxUpload = ref(2 * 1024 * 1024)
const languages = ref<Language[]>([])
const ready = ref(false)
let loading: Promise<void> | null = null

export function useSite() {
  async function fetchSite(): Promise<void> {
    if (ready.value) {
      return
    }

    if (loading) {
      return loading
    }

    loading = (async () => {
      try {
        const res = await siteApi.get()
        name.value = (res.name || '').trim() || i18n.global.t('brand.name')
        publicURL.value = (res.public_url || '').trim()
        home.value = res.home || 'README'
        defaultBranch.value = res.default_branch || 'main'
        gitEnabled.value = !!res.git_enabled
        maxUpload.value = res.max_upload_bytes || maxUpload.value
        languages.value = res.languages ?? []
      } catch {
        name.value = i18n.global.t('brand.name')
      } finally {
        ready.value = true
        loading = null
      }
    })()

    return loading
  }

  return {
    name: computed(() => name.value || i18n.global.t('brand.name')),
    publicURL: computed(() => publicURL.value),
    home: computed(() => home.value),
    defaultBranch: computed(() => defaultBranch.value),
    gitEnabled: computed(() => gitEnabled.value),
    maxUpload: computed(() => maxUpload.value),
    languages: computed(() => languages.value),
    ready,
    fetchSite,
  }
}
