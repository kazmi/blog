import { renderHook } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { useAuth } from './useAuth'

it('throws when used outside AuthProvider', () => {
  vi.spyOn(console, 'error').mockImplementation(() => {})

  expect(() => renderHook(() => useAuth())).toThrow(
    'useAuth must be used inside AuthProvider',
  )
})
