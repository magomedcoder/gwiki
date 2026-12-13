export const DEFAULT_BRANCH = 'main'

function encodeSlug(slug: string): string {
  return slug
    .split('/')
    .filter(Boolean)
    .map(encodeURIComponent)
    .join('/')
}

function branchBase(branch: string): string {
  if (!branch || branch === DEFAULT_BRANCH) {
    return ''
  }

  return `/b/${encodeURIComponent(branch)}`
}

export function pagePath(branch: string, slug: string, home = ''): string {
  const clean = slug.replace(/^\/+|\/+$/g, '')
  const base = branchBase(branch)
  if (!clean || (home && clean === home)) {
    return base || '/'
  }

  return `${base}/${encodeSlug(clean)}`
}

export function editPath(branch: string, slug = ''): { path: string; query: Record<string, string> } {
  const query: Record<string, string> = {}
  if (branch && branch !== DEFAULT_BRANCH) {
    query.branch = branch
  }

  if (slug) {
    query.slug = slug
  }

  return { path: '/edit', query }
}

export function historyPath(branch: string, slug = ''): { path: string; query: Record<string, string> } {
  const query: Record<string, string> = {}
  if (branch && branch !== DEFAULT_BRANCH) {
    query.branch = branch
  }

  if (slug) {
    query.slug = slug
  }

  return { path: '/history', query }
}

export function filesPath(branch: string, rel = ''): string {
  const clean = rel.replace(/^\/+|\/+$/g, '')
  const base = `${branchBase(branch)}/files`
  return clean ? `${base}/${encodeSlug(clean)}` : base
}

export function newPagePath(branch: string): { path: string; query: Record<string, string> } {
  return editPath(branch, '')
}

export function parentPath(rel: string): string {
  const parts = rel.split('/').filter(Boolean)
  parts.pop()
  return parts.join('/')
}

export function joinPath(dir: string, name: string): string {
  const d = dir.replace(/^\/+|\/+$/g, '')
  const n = name.replace(/^\/+|\/+$/g, '')
  return d ? `${d}/${n}` : n
}

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) {
    return ''
  }

  if (n < 1024) {
    return `${n} B`
  }

  const units = ['KB', 'MB', 'GB']
  let value = n / 1024
  let i = 0
  while (value >= 1024 && i < units.length - 1) {
    value /= 1024
    i++
  }

  return `${value.toFixed(value >= 10 ? 0 : 1)} ${units[i]}`
}
