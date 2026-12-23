import { computed, shallowRef } from 'vue'

export type ThemeId =
  | 'mulberry'
  | 'graphite'
  | 'cobalt'
  | 'editorial-ink'
  | 'nordic-slate'
  | 'terracotta'
  | 'iris'
  | 'pine'

export interface ThemeOption {
  id: ThemeId
  name: string
  themeColor: string
}

export const DEFAULT_THEME: ThemeId = 'mulberry'
const THEME_KEY = 'suite_theme'

export const THEMES: readonly ThemeOption[] = [
  { id: 'mulberry', name: '桑葚', themeColor: '#fffdfc' },
  { id: 'graphite', name: '石墨', themeColor: '#fff' },
  { id: 'pine', name: '松绿', themeColor: '#ffffff' },
  { id: 'cobalt', name: '靛蓝', themeColor: '#ffffff' },
  { id: 'editorial-ink', name: '暖墨', themeColor: '#ffffff' },
  { id: 'nordic-slate', name: '雾蓝', themeColor: '#ffffff' },
  { id: 'terracotta', name: '陶土', themeColor: '#ffffff' },
  { id: 'iris', name: '暮紫', themeColor: '#ffffff' },
]

const VALID_IDS = new Set<string>(THEMES.map(t => t.id))
const themeId = shallowRef<ThemeId>(DEFAULT_THEME)
let initialized = false

function isValidTheme(value: string | null | undefined): value is ThemeId {
  return Boolean(value && VALID_IDS.has(value))
}

function readCookie(name: string): string | null {
  if (typeof document === 'undefined' || !document.cookie) return null
  const prefix = `${name}=`
  for (const part of document.cookie.split(';')) {
    const item = part.trim()
    if (item.startsWith(prefix)) {
      return item.slice(prefix.length)
    }
  }
  return null
}

function readStoredTheme(): ThemeId {
  const fromCookie = readCookie(THEME_KEY)
  if (isValidTheme(fromCookie)) return fromCookie
  try {
    const fromStorage = localStorage.getItem(THEME_KEY)
    if (isValidTheme(fromStorage)) return fromStorage
  } catch {
    // 受限环境下使用默认配色
  }
  return DEFAULT_THEME
}

function persistTheme(id: ThemeId) {
  try {
    localStorage.setItem(THEME_KEY, id)
  } catch {
    // 存储不可用时保持当前配色
  }
  if (typeof document !== 'undefined') {
    const host = typeof location !== 'undefined' ? location.hostname : ''
    const isProdSuite =
      host === 'private.xuexikuaile.fun' || host.endsWith('.private.xuexikuaile.fun')
    const domainPart = isProdSuite ? '; Domain=.private.xuexikuaile.fun; Secure' : ''
    document.cookie = `${THEME_KEY}=${encodeURIComponent(id)}; Path=/; Max-Age=31536000; SameSite=Lax${domainPart}`
  }
}

function applyDomTheme(id: ThemeId) {
  if (typeof document === 'undefined') return
  document.documentElement.dataset.theme = id
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
  const option = THEMES.find(t => t.id === id) ?? THEMES[0]!
  if (meta) meta.content = option.themeColor
}

export function syncTheme(): ThemeId {
  const resolved = readStoredTheme()
  themeId.value = resolved
  applyDomTheme(resolved)
  return resolved
}

export function setTheme(next: ThemeId) {
  const resolved = isValidTheme(next) ? next : DEFAULT_THEME
  themeId.value = resolved
  applyDomTheme(resolved)
  persistTheme(resolved)
}

export function initTheme() {
  syncTheme()
  if (initialized || typeof document === 'undefined') return
  initialized = true
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) syncTheme()
  })
  window.addEventListener('pageshow', () => {
    syncTheme()
  })
}

export function useTheme() {
  const currentTheme = computed(() => THEMES.find(t => t.id === themeId.value) ?? THEMES[0]!)
  return {
    themeId,
    currentTheme,
    themes: THEMES,
    setTheme,
    syncTheme,
  }
}
