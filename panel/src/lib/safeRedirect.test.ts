import { describe, expect, it } from 'vitest'
import { safeRedirect } from '@/lib/safeRedirect'

describe('safeRedirect', () => {
  it.each(['/', '/posts', '/posts?page=2'])('keeps %s', (path) => {
    expect(safeRedirect(path)).toBe(path)
  })

  it.each([
    undefined,
    '',
    'posts',
    'https://evil.example',
    '//evil.example',
    '/\\evil.example',
    'javascript:alert(1)',
  ])('replaces %s with /', (path) => {
    expect(safeRedirect(path)).toBe('/')
  })
})
