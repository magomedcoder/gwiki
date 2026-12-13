import { api, q } from './client'
import type { MediaItem } from './types'

export const mediaApi = {
  list: async (branch: string) =>
    (await api<{ items: MediaItem[] }>(`/api/media${q({ branch })}`)).items ?? [],

  upload: (branch: string, file: File, folder: string, name: string, overwrite: boolean) => {
    const form = new FormData()
    form.set('file', file)
    form.set('branch', branch)
    form.set('folder', folder)
    if (name) {
      form.set('name', name)
    }

    if (overwrite) {
      form.set('overwrite', '1')
    }

    return api<MediaItem>('/api/media', { method: 'POST', body: form })
  },

  remove: (branch: string, path: string) => api<void>(`/api/media${q({ branch, path })}`, { method: 'DELETE' }),
}
