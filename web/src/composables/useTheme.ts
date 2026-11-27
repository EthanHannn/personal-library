import { computed, shallowRef } from 'vue'

export type ThemeId =
  | 'cobalt'
  | 'editorial-ink'
  | 'nordic-slate'
  | 'terracotta'
  | 'iris'
  | 'pine'

export interface ThemeOption {
  id: ThemeId
  name: string
  tagline: string
  themeColor: string
}

export const DEFAULT_THEME: ThemeId = 'cobalt'
const THEME_KEY = 'suite_theme'

export const THEMES: readonly ThemeOption[] = [
  { id: 'cobalt', name: '晴空靛蓝', tagline: '现代知性 · 默认', themeColor: '#f6f7f9' },
  { id: 'editorial-ink', name: '暖纸墨黑', tagline: '独立出版 · 画册感', themeColor: '#f7f5f0' },
  { id: 'nordic-slate', name: '雾蓝黛青', tagline: '静谧阅读 · 冷静', themeColor: '#f5f7f8' },
  { id: 'terracotta', name: '陶土暖杏', tagline: '温润书卷 · 松弛', themeColor: '#f9f6f2' },
  { id: 'iris', name: '暮紫丁香', tagline: '轻盈现代 · 明快', themeColor: '#f7f7fa' },
  { id: 'pine', name: '经典松绿', tagline: '沉静松林 · 深卡', themeColor: '#f7f6f2' },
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
      return decodeURIComponent(item.slice(prefix.length))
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
    // Ignore storage access errors in restricted contexts
  }
  return DEFAULT_THEME
}

function persistTheme(id: ThemeId) {
  try {
    localStorage.setItem(THEME_KEY, id)
  } catch {
    // Ignore storage access errors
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
