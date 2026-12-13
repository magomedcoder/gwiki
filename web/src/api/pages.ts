import { api, jsonBody, q } from './client'
import type { EditForm, HistoryResponse, Page, PageLink, PreviewResponse } from './types'

function base(branch: string) {
  return `/api/branches/${encodeURIComponent(branch)}`
}

function slugPath(slug: string) {
  return slug
    .split('/')
    .filter(Boolean)
    .map(encodeURIComponent)
    .join('/')
}

export const pagesApi = {
  list: async (branch: string) => (await api<{ branch: string; pages: PageLink[] }>(`${base(branch)}/pages`)).pages ?? [],

  get: (branch: string, slug: string) => api<Page>(`${base(branch)}/pages/${slugPath(slug)}`),

  history: (branch: string, slug: string) => api<HistoryResponse>(`${base(branch)}/history${q({ slug })}`),

  edit: (branch: string, slug: string) => api<EditForm>(`${base(branch)}/edit${q({ slug })}`),

  save: (branch: string, slug: string, content: string) => api<{ slug: string; path: string }>(`${base(branch)}/pages/${slugPath(slug)}`, {
    method: 'PUT',
    ...jsonBody({ content }),
  }),

  preview: (content: string, branch: string) => api<PreviewResponse>('/api/preview', { 
    method: 'POST', 
    ...jsonBody({ content, branch })
  }),
}
