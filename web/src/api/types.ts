export type User = {
  email: string
  name: string
  admin: boolean
}

export type ManagedUser = {
  email: string
  first_name: string
  last_name: string
  admin: boolean
  blocked: boolean
  self: boolean
}

export type Branch = {
  name: string
  public: boolean
  path: string
  created_at?: string
}

export type Language = {
  code: string
  label: string
}

export type SiteInfo = {
  name: string
  default_branch: string
  home: string
  default_lang: string
  languages: Language[]
  public_url: string
  git_enabled: boolean
  max_upload_bytes: number
}

export type PageLink = {
  slug: string
  title: string
  path: string
  home: boolean
  updated_at?: string
}

export type Page = {
  branch: Branch
  slug: string
  title: string
  markdown: string
  description: string
  missing: boolean
  home: boolean
  indexable: boolean
  path: string
  canonical?: string
  updated_at?: string
}

export type Revision = {
  hash: string
  message: string
  author: string
  created_at?: string
}

export type HistoryResponse = {
  branch: Branch
  slug: string
  title: string
  path: string
  revisions: Revision[]
}

export type EditForm = {
  branch: Branch
  slug: string
  content: string
  is_new: boolean
}

export type MediaItem = {
  path: string
  url: string
  ref: string
  name: string
  size: number
  staged: boolean
  image: boolean
}

export type FileEntry = {
  name: string
  path: string
  kind: 'dir' | 'file' | string
  size: number
  size_text: string
  icon: string
  updated?: string
  page_slug?: string
}

export type Crumb = {
  name: string
  path: string
}

export type FilesView = {
  branch: string
  path: string
  is_dir: boolean
  entries: FileEntry[]
  crumbs: Crumb[]
  content?: string
  content_type?: string
  image: boolean
  video: boolean
  markdown: boolean
  page_slug?: string
  raw_url?: string
  size: number
  clone_url?: string
  can_edit: boolean
  empty: boolean
}

export type PreviewResponse = {
  html: string
  headings: { level: number; id: string; text: string }[]
}
