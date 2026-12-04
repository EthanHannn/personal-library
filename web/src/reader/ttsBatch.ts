import type { Paragraph } from './text'

export interface SpeechBatch {
  key: string
  startIndex: number
  endIndex: number
  text: string
}

interface Slice {
  paragraph: Paragraph
  index: number
  start: number
  end: number
  text: string
}

const targetMin = 200
const targetMax = 320
const hardLimit = 420
const splitThreshold = 340
const sliceLimit = 260
const sentenceEnd = /[。！？!?；;]/

export function buildSpeechBatches(paragraphs: readonly Paragraph[], startFrom = 0): SpeechBatch[] {
  const batches: SpeechBatch[] = []
  let group: Slice[] = []
  let size = 0

  function flush() {
    const first = group[0]
    const last = group.at(-1)
    if (!first || !last) return
    batches.push({
      key: JSON.stringify([first.paragraph.block.blockToken, first.paragraph.id, first.start,
        last.paragraph.block.blockToken, last.paragraph.id, last.end]),
      startIndex: first.index,
      endIndex: last.index,
      text: group.map(slice => slice.text).join('\n'),
    })
    group = []
    size = 0
  }

  for (let index = Math.max(0, startFrom); index < paragraphs.length; index++) {
    const paragraph = paragraphs[index]
    const text = paragraph.text.trim()
    if (!text) continue
    const offset = Array.from(paragraph.text.slice(0, paragraph.text.length - paragraph.text.trimStart().length)).length
    const chars = Array.from(text)
    if (chars.length > splitThreshold) {
      flush()
      for (let start = 0; start < chars.length;) {
        let end = Math.min(start + sliceLimit, chars.length)
        if (end < chars.length) {
          for (let i = end - 1; i >= start; i--) {
            if (sentenceEnd.test(chars[i])) {
              end = i + 1
              break
            }
          }
        }
        const raw = chars.slice(start, end).join('')
        const piece = raw.trim()
        if (piece) {
          const first = offset + start + Array.from(raw.slice(0, raw.length - raw.trimStart().length)).length
          group.push({ paragraph, index, start: first, end: first + Array.from(piece).length, text: piece })
          flush()
        }
        start = end
      }
      continue
    }

    const combined = size + (group.length ? 1 : 0) + chars.length
    // 很短的段落可以与下一段合读，前提是仍在硬上限内。
    if (group.length && (combined > hardLimit || (combined > targetMax && (size >= targetMin || combined - targetMax >= targetMin - size)))) flush()
    size += (group.length ? 1 : 0) + chars.length
    group.push({ paragraph, index, start: offset, end: offset + chars.length, text })
    if (size >= targetMax) flush()
  }
  flush()
  return batches
}

export function appendSpeechBatches(batches: SpeechBatch[], paragraphs: readonly Paragraph[], previousCount: number): SpeechBatch[] {
  return previousCount >= paragraphs.length ? batches : [...batches, ...buildSpeechBatches(paragraphs, previousCount)]
}
