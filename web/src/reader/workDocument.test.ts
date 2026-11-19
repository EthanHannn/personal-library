import { expect, it } from 'vitest'
import { chineseNumber, cleanChapterTitle, workDocument, workHeading } from './workDocument'

it('formats document section numbers in Chinese numerals', () => {
  expect([1, 9, 10, 11, 20, 21, 101, 110, 1001].map(chineseNumber)).toEqual(['一', '九', '十', '十一', '二十', '二十一', '一百零一', '一百一十', '一千零一'])
  expect(chineseNumber(0)).toBe('0')
  expect(chineseNumber(10000)).toBe('10000')
})

it('turns novel chapter titles into plausible document sections', () => {
  expect(cleanChapterTitle('第12章 风起于青萍之末')).toBe('风起于青萍之末')
  expect(cleanChapterTitle('第三回：夜航')).toBe('夜航')
  expect(cleanChapterTitle('第 7 节')).toBe('')
  expect(workHeading(12, '第12章 风起于青萍之末')).toBe('十二、风起于青萍之末')
  expect(workHeading(7, '第 7 节')).toBe('七、重点工作')
})

it('builds a stable monthly work document identity', () => {
  const document = workDocument(new Date(2026, 10, 19))
  expect(document).toEqual({
    fileName: '2026年11月工作总结.docx',
    title: '2026年11月工作总结',
    meta: '综合管理部 · 2026 年 11 月 19 日',
  })
})
