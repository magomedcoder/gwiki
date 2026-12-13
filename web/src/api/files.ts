import { api, jsonBody, q } from './client'
import type { FilesView } from './types'

function base(branch: string) {
  return `/api/branches/${encodeURIComponent(branch)}/files`
}

export const filesApi = {
  browse: (branch: string, path: string) => api<FilesView>(`${base(branch)}${q({ path })}`),

  listFolders: async (branch: string) => (await api<{ folders: string[] }>(`/api/branches/${encodeURIComponent(branch)}/folders`)).folders ?? [],

  createFile: (branch: string, folder: string, name: string, content: string, dir: boolean) => api<{ path: string }>(base(branch), { method: 'POST', ...jsonBody({ folder, name, content, dir }) }),

  upload: (branch: string, folder: string, file: File, name: string, overwrite: boolean) => {
    const form = new FormData()
    form.set('file', file)
    form.set('folder', folder)
    if (name) {
      form.set('name', name)
    }

    if (overwrite) {
      form.set('overwrite', '1')
    }

    return api<{ path: string }>(base(branch), { method: 'POST', body: form })
  },

  move: (branch: string, from: string, to: string) => api<{ path: string }>(`${base(branch)}/move`, { method: 'POST', ...jsonBody({ from, to }) }),

  remove: (branch: string, path: string) => api<void>(`${base(branch)}${q({ path })}`, { method: 'DELETE' }),
}
