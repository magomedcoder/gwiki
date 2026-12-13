import { createI18n } from 'vue-i18n'
import { ApiError } from '@/api/client'
import en from '../../../langs/en/web.json'
import ru from '../../../langs/ru/web.json'

type MessageSchema = typeof en
export type AppLocale = 'en' | 'ru'

export type PageError =
  | { kind: 'unauthorized' }
  | { kind: 'not_found' }
  | { kind: 'message'; text: string }

const STORAGE_KEY = 'gwiki.locale'
const COOKIE_NAME = 'gwiki_lang'
const SUPPORTED: readonly AppLocale[] = ['en', 'ru']

export function normalizeLocale(tag: string): AppLocale | null {
  const lower = tag.trim().toLowerCase().replaceAll('_', '-')
  if (lower === 'ru' || lower.startsWith('ru-')) {
    return 'ru'
  }

  if (lower === 'en' || lower.startsWith('en-')) {
    return 'en'
  }

  return null
}

function cookieLocale(): AppLocale | null {
  if (typeof document === 'undefined') {
    return null
  }

  const m = document.cookie.match(new RegExp(`(?:^|; )${COOKIE_NAME}=([^;]*)`))
  return m ? normalizeLocale(decodeURIComponent(m[1] ?? '')) : null
}

export function detectBrowserLocale(): AppLocale {
  const candidates: string[] = []
  if (typeof navigator !== 'undefined') {
    if (Array.isArray(navigator.languages)) {
      candidates.push(...navigator.languages)
    }

    if (navigator.language) {
      candidates.push(navigator.language)
    }
  }

  for (const tag of candidates) {
    const matched = normalizeLocale(tag)
    if (matched) {
      return matched
    }
  }

  return 'en'
}

export function detectLocale(): AppLocale {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'en' || saved === 'ru') {
      return saved
    }
  } catch {}

  return cookieLocale() ?? detectBrowserLocale()
}

export function getLocale(): AppLocale {
  const value = i18n.global.locale.value
  return value === 'ru' ? 'ru' : 'en'
}

export const i18n = createI18n<MessageSchema, AppLocale, false>({
  legacy: false,
  locale: detectLocale(),
  fallbackLocale: 'en',
  messages: { en, ru },
})

function applyDocumentLocale(locale: AppLocale) {
  if (typeof document === 'undefined') {
    return
  }

  document.documentElement.lang = locale
  document.documentElement.dir = 'ltr'
}

export function setLocale(locale: AppLocale) {
  if (!SUPPORTED.includes(locale)) {
    locale = 'en'
  }

  i18n.global.locale.value = locale
  try {
    localStorage.setItem(STORAGE_KEY, locale)
  } catch {}

  try {
    document.cookie = `${COOKIE_NAME}=${locale}; Path=/; Max-Age=31536000; SameSite=Lax`
  } catch {}

  applyDocumentLocale(locale)
}

applyDocumentLocale(i18n.global.locale.value === 'ru' ? 'ru' : 'en')

export function localizeError(err: unknown, fallbackKey: string): string {
  if (err instanceof ApiError) {
    if (err.code) {
      const codeKey = `errors.codes.${err.code}`
      if (i18n.global.te(codeKey)) {
        return i18n.global.t(codeKey)
      }
    }

    return err.message
  }

  return i18n.global.t(fallbackKey)
}

export function pageError(err: unknown, fallbackKey: string): PageError {
  if (err instanceof ApiError && err.status === 401) {
    return { kind: 'unauthorized' }
  }

  if (err instanceof ApiError && err.status === 404) {
    return { kind: 'not_found' }
  }

  return { kind: 'message', text: localizeError(err, fallbackKey) }
}

export function formatDate(value?: string): string {
  if (!value) {
    return ''
  }

  const tag = getLocale() === 'ru' ? 'ru-RU' : 'en-GB'
  return new Date(value).toLocaleString(tag, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
