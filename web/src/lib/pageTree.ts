import type { PageLink } from '@/api/types'

export type NavNode = {
  key: string
  name: string
  title: string
  slug?: string
  home?: boolean
  children: NavNode[]
}

type Draft = {
  name: string
  title: string
  slug?: string
  children: Map<string, Draft>
}

function partsOf(path: string): string[] {
  return path.split('/').filter(Boolean)
}

function displayName(part: string): string {
  return part.replaceAll('-', ' ')
}

export function buildPageTree(pages: PageLink[], folders: string[], home: string): NavNode[] {
  const root: Draft = {
    name: '',
    title: '',
    children: new Map()
  }

  function walk(parts: string[]): Draft {
    let cur = root
    for (const part of parts) {
      let next = cur.children.get(part)
      if (!next) {
        next = {
          name: part,
          title: displayName(part),
          children: new Map()
        }
        cur.children.set(part, next)
      }
      cur = next
    }

    return cur
  }

  for (const folder of folders) {
    const parts = partsOf(folder)
    if (parts.length) {
      walk(parts)
    }
  }

  const homeNodes: NavNode[] = []
  for (const page of pages) {
    if (page.home || page.slug === home) {
      homeNodes.push({
        key: page.slug,
        name: page.slug,
        title: page.title,
        slug: page.slug,
        home: true,
        children: [],
      })
      continue
    }

    const node = walk(partsOf(page.slug))
    node.slug = page.slug
    node.title = page.title || node.title
  }

  function toList(map: Map<string, Draft>, prefix: string): NavNode[] {
    return [...map.values()]
      .sort((a, b) => a.title.localeCompare(b.title, undefined, { sensitivity: 'base' }))
      .map((draft) => {
        const key = prefix ? `${prefix}/${draft.name}` : draft.name
        return {
          key,
          name: draft.name,
          title: draft.title,
          slug: draft.slug,
          children: toList(draft.children, key),
        }
      })
  }

  return [...homeNodes, ...toList(root.children, '')]
}

export function ancestorKeys(slug: string): string[] {
  const parts = partsOf(slug)
  const keys: string[] = []
  for (let i = 1; i < parts.length; i++) {
    keys.push(parts.slice(0, i).join('/'))
  }

  return keys
}
