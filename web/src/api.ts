export interface Book {
  id: number
  title: string
  author: string
  tag1: string
  tag2: string
  wordCount: number
  chapterCount: number
  hasContent: boolean
  score: number
  popularity?: number
  intro?: string
  coverUrl?: string
}

export interface Identity {
  user: { id: string; nickname: string }
  logoutUrl: string
  portalUrl: string
}

export interface CatalogBook extends Book { popularity: number; xiancaoCount: number }
export interface CatalogPage {
  books: CatalogBook[]
  pagination: { page: number; limit: number; total: number; totalPages: number }
  summary: { authors: number; readable: number }
}
export interface Category { name: string; count: number; subcategories: { name: string; count: number }[] }

export interface ProgressSummary { chapterIdx: number; percent: number; updatedAt: number }
export interface CollectionEntry {
  book: Book
  inShelf: boolean
  addedAt: number | null
  progress: ProgressSummary | null
}
export interface CollectionPage {
  entries: CollectionEntry[]
  nextCursor: string | null
  counts: { shelf: number; reading: number }
}
export type VoteType = 'XIANCAO' | 'LIANGCAO' | 'GANCAO' | 'KUCAO' | 'DUCAO'
export interface VoteTotals { score: number; popularity: number; totalScore: number; counts: Record<VoteType, number> }
export interface VoteSummary { bookId: number; myVote: VoteType | null; source: VoteTotals; current: VoteTotals }
export interface BookState { book: Book; inShelf: boolean; progress: ProgressSummary | null; vote: VoteSummary; partialContent?: boolean }
export interface FeaturedBook extends Book { xiancaoCount: number }
export interface RecommendedBook extends Book { reason: string }
export interface CategoryPick { name: string; count: number; books: Book[] }
export interface HomeData {
  stats: { books: number; authors: number; categories: number; readable: number }
  featured: FeaturedBook[]
  highRated: Book[]
  latest: Book[]
  reading: CollectionEntry[]
  recommended?: RecommendedBook[]
  categoryPicks?: CategoryPick[]
}

export interface ProfileData {
  nickname: string
  accountUrl: string
  counts: { shelf: number; reading: number; votes: number }
  reading: CollectionEntry[]
}
export interface PersonalVotes {
  entries: { book: Book; type: VoteType; createdAt: number }[]
  nextCursor: string | null
}
export interface RelatedBooks { entries: { book: Book; reason: string }[] }

export interface ContentBlock {
  book: Pick<Book, 'id' | 'title' | 'author' | 'chapterCount'>
  chapter: { idx: number; title: string }
  text: string
  contentVersion: string
  nextCursor: string | null
  blockToken: string
  blockStart: number
  blockEnd: number
  chapterStart: number
  chapterEnd: number
}

export interface Position {
  chapterIdx: number
  percent: number
  contentVersion?: string
  anchor?: { block: string; paragraph: number; character: number }
}
export interface Progress extends Position { revision: number; updatedAt: number }
export interface Mutation extends Position {
  baseRevision: number
  deviceId: string
  clientSeq: number
  mutationId: string
}
export interface ReadingState {
  book: ContentBlock['book']
  content: ContentBlock | null
  progress: Progress | null
  inShelf: boolean
  previous: ContentBlock['chapter'] | null
  next: ContentBlock['chapter'] | null
  recoveryRequired: boolean
}

export class APIError extends Error {
  constructor(message: string, readonly status: number, readonly code = '', readonly progress: Progress | null = null) {
    super(message)
  }
}

export interface TtsVoice {
  id: string
  name: string
  tier: 'gemini-flash' | 'gemini-pro' | 'chirp3-hd' | 'wavenet' | 'standard'
  supportsStyle?: boolean
  lang: string
  microUsdPerChar: number
}

export interface TtsStyle {
  id: string
  name: string
  description: string
}

export interface TtsUsage {
  dailyChars: number
  monthlyChars: number
  totalMicroUsd: number
}

export type TtsConfig = { enabled: false } | {
  enabled: true
  voices: TtsVoice[]
  defaultVoice: string
  styles?: TtsStyle[]
  defaultStyle?: string
  dailyCharLimit: number
  monthlyCharLimit: number
  totalBudgetMicroUsd: number
  expiresAt?: string
  expired: boolean
  usage: TtsUsage
}

export async function getJSON<T>(path: string, signal: AbortSignal): Promise<T> {
  return requestJSON<T>(path, { signal })
}

async function checkedResponse(path: string, options: RequestInit) {
  const response = await fetch(path, { ...options, credentials: 'same-origin', cache: 'no-store', redirect: 'error' })
  if (!response.ok) {
    const isJSON = response.headers.get('content-type')?.startsWith('application/json')
    const body = isJSON ? await response.json().catch(() => null) : null
    const code = body?.error?.code
    if (response.status === 401 || (response.status === 403 && code !== 'invalid_origin')) {
      window.dispatchEvent(new Event('library:auth-lost'))
    }
    throw new APIError(body?.error?.message ?? (isJSON ? '暂时无法读取，请重试。' : '未能读取书房数据，请刷新页面后重试。'), response.status, code, body?.progress ?? null)
  }
  return response
}

export async function requestJSON<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await checkedResponse(path, options)
  if (!response.headers.get('content-type')?.startsWith('application/json')) {
    throw new APIError('未能读取书房数据，请刷新页面后重试。', response.status)
  }
  return await response.json() as T
}

export async function requestAudio(path: string, options: RequestInit = {}): Promise<{ blob: Blob; cache: string }> {
  const response = await checkedResponse(path, options)
  if (!/^audio\/mpeg\s*(?:;|$)/i.test(response.headers.get('content-type') ?? '')) {
    throw new APIError('云端朗读返回的音频格式无效', response.status, 'invalid_audio')
  }
  return { blob: await response.blob(), cache: response.headers.get('X-TTS-Cache') ?? '' }
}
