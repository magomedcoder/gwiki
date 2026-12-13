import { Marked, type Tokens } from 'marked'
import DOMPurify from 'dompurify'

export type Heading = {
  id: string
  level: number
  text: string
}

export type Rendered = {
  html: string
  headings: Heading[]
}

const IMAGE_EXT = /\.(jpe?g|png|gif|webp|svg|avif|bmp|ico)$/i
const VIDEO_EXT = /\.(mp4|webm)$/i
const SIZE_MARK = '#gwiki-size='
const SIZED_IMAGE = /(!\[[^\]]*\]\()\s*([^)\s]+)\s+=(\d*)x(\d*)\s*\)/g

function escapeHTML(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
}

function plainText(src: string): string {
  return src
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[`*_~]/g, '')
    .trim()
}

function anchorID(text: string): string {
  const id = text
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, '-')
    .replace(/^-+|-+$/g, '')
  return id || 'section'
}

function preprocess(src: string): string {
  const lines = src.split('\n')
  let fenced = false
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!
    if (/^\s*(```|~~~)/.test(line)) {
      fenced = !fenced
      continue
    }

    if (fenced || !line.includes('![')) {
      continue
    }

    lines[i] = line
      .split('`')
      .map((part, idx) =>
        idx % 2 === 1
          ? part
          : part.replace(SIZED_IMAGE, (_m, head: string, url: string, w: string, h: string) => `${head}${url}${SIZE_MARK}${w}x${h})`),
      )
      .join('`')
  }

  return lines.join('\n')
}

export function resolveMediaHref(href: string, branch: string): string {
  const url = href.trim()
  if (!url || /^[a-z][a-z0-9+.-]*:/i.test(url) || url.startsWith('//') || url.startsWith('#') || url.startsWith('?')) {
    return url
  }

  if (url.startsWith('/')) {
    return url
  }

  const clean = url.replace(/^\.\//, '')
  const b = encodeURIComponent(branch || 'main')
  return `/b/${b}/media/${clean.split('/').map(encodeURIComponent).join('/')}`
}

function isMediaHref(href: string): boolean {
  const bare = href.split(/[?#]/)[0] ?? ''
  return IMAGE_EXT.test(bare) || VIDEO_EXT.test(bare)
}

function dimAttr(name: string, value: string | undefined): string {
  return value && /^\d+$/.test(value) ? ` ${name}="${value}"` : ''
}

export function renderMarkdown(source: string, branch = 'main'): Rendered {
  const headings: Heading[] = []
  const used = new Map<string, number>()
  const marked = new Marked({ gfm: true, breaks: false })

  marked.use({
    renderer: {
      html(token: Tokens.HTML | Tokens.Tag) {
        return escapeHTML(token.text)
      },
      heading(this, token: Tokens.Heading) {
        const text = plainText(token.text)
        const base = anchorID(text)
        const n = used.get(base) ?? 0
        used.set(base, n + 1)
        const id = n === 0 ? base : `${base}-${n}`
        headings.push({ id, level: token.depth, text })
        return `<h${token.depth} id="${escapeHTML(id)}">${this.parser.parseInline(token.tokens)}</h${token.depth}>\n`
      },
      image(token: Tokens.Image) {
        let href = token.href
        let w = ''
        let h = ''
        const at = href.indexOf(SIZE_MARK)
        if (at >= 0) {
          const [sw, sh] = href.slice(at + SIZE_MARK.length).split('x')
          w = sw ?? ''
          h = sh ?? ''
          href = href.slice(0, at)
        }

        const src = resolveMediaHref(href, branch)
        const dims = dimAttr('width', w) + dimAttr('height', h)
        const bare = href.split(/[?#]/)[0] ?? ''
        if (VIDEO_EXT.test(bare)) {
          return `<video controls playsinline preload="metadata" src="${escapeHTML(src)}"${dims}></video>`
        }

        const title = token.title ? ` title="${escapeHTML(token.title)}"` : ''
        return `<img src="${escapeHTML(src)}" alt="${escapeHTML(token.text)}"${title}${dims} loading="lazy">`
      },
      link(this, token: Tokens.Link) {
        const inner = this.parser.parseInline(token.tokens)
        const href = isMediaHref(token.href) ? resolveMediaHref(token.href, branch) : token.href
        const title = token.title ? ` title="${escapeHTML(token.title)}"` : ''
        const external = /^[a-z][a-z0-9+.-]*:/i.test(href) || href.startsWith('//')
        const rel = external ? ' rel="noopener noreferrer nofollow"' : ''
        return `<a href="${escapeHTML(href)}"${title}${rel}>${inner}</a>`
      },
    },
  })

  const raw = marked.parse(preprocess(source), { async: false }) as string
  return { html: sanitize(raw), headings }
}

export function sanitize(html: string): string {
  return DOMPurify.sanitize(html, {
    ADD_TAGS: ['video'],
    ADD_ATTR: ['controls', 'playsinline', 'preload', 'loading', 'rel'],
    FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select'],
  })
}
