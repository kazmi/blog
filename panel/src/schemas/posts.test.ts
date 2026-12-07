import { describe, expect, it } from 'vitest'
import { postFormSchema } from '@/schemas/posts'

const valid = { title: 'x', body: 'y', tags: '', visibility: 'draft' as const }

describe('postFormSchema', () => {
  it('counts title characters like the API does', () => {
    const ok = postFormSchema.safeParse({ ...valid, title: '🚀'.repeat(200) })
    const tooLong = postFormSchema.safeParse({
      ...valid,
      title: '🚀'.repeat(201),
    })

    expect(ok.success).toBe(true)
    expect(tooLong.success).toBe(false)
  })
})
