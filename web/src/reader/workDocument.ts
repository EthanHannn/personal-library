// Helpers for the "搬砖模式" Word document disguise. Keep the fake document
// plausible and deterministic so the chrome never reveals the novel behind it.

const digits = ['零', '一', '二', '三', '四', '五', '六', '七', '八', '九']
const units = ['', '十', '百', '千']

/** Convert a positive integer to the Chinese numerals used in document headings. */
export function chineseNumber(value: number): string {
  if (!Number.isSafeInteger(value) || value <= 0 || value > 9999) return String(value)
  const text = String(value)
  let result = ''
  let pendingZero = false
  for (let index = 0; index < text.length; index++) {
    const digit = Number(text[index])
    const unit = units[text.length - index - 1]
    if (digit === 0) {
      if (result) pendingZero = true
      continue
    }
    if (pendingZero) { result += '零'; pendingZero = false }
    result += digits[digit] + unit
  }
  return result.replace(/^一十/, '十')
}

/** Strip the novel-style "第N章" prefix so the heading reads like a document section. */
export function cleanChapterTitle(title: string): string {
  return title
    .replace(/^\s*第\s*[0-9一二三四五六七八九十百千万零〇两]+\s*[章节回卷部篇集]\s*[:：、.．\-—]?\s*/, '')
    .replace(/^[\s:：、.．\-—]+/, '')
    .trim()
}

export function workHeading(chapter: number, title: string): string {
  const cleaned = cleanChapterTitle(title)
  return `${chineseNumber(chapter)}、${cleaned || '重点工作'}`
}

export interface WorkDocument {
  fileName: string
  title: string
  meta: string
}

/** A stable fake work document identity derived from the current month. */
export function workDocument(date = new Date()): WorkDocument {
  const year = date.getFullYear()
  const month = date.getMonth() + 1
  const day = date.getDate()
  return {
    fileName: `${year}年${month}月工作总结.docx`,
    title: `${year}年${month}月工作总结`,
    meta: `综合管理部 · ${year} 年 ${month} 月 ${day} 日`,
  }
}
