import { api } from './client'
import type { SiteInfo } from './types'

export const siteApi = {
  get: () => api<SiteInfo>('/api/site'),
}
