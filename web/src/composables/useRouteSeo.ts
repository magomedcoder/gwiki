import { useRoute } from 'vue-router'
import { i18n } from '@/i18n'
import { usePageMeta } from '@/composables/usePageMeta'
import { useSite } from '@/composables/useSite'

export function useRouteSeo() {
  const route = useRoute()
  const site = useSite()

  usePageMeta(() => {
    const siteName = site.name.value
    const name = String(route.name || '')
    const titleKey = typeof route.meta.titleKey === 'string' ? route.meta.titleKey : ''
    const title = titleKey ? String(i18n.global.t(titleKey)) : siteName

    if (route.meta.noindex || route.meta.requiresAuth || route.meta.requiresAdmin || route.meta.guest) {
      return { title, noindex: true, canonicalPath: route.path }
    }

    if (name === 'not-found') {
      return {
        title: String(i18n.global.t('seo.notFoundTitle')),
        noindex: true,
        robots: 'noindex,follow',
        canonicalPath: route.path,
      }
    }

    if (name === 'wiki-home' || name === 'wiki-page' || name === 'wiki-branch') {
      return { title: siteName, canonicalPath: route.path }
    }

    return { title, canonicalPath: route.path }
  })
}
