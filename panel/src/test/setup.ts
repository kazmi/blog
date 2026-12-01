import '@testing-library/jest-dom/vitest'
import { afterEach, beforeEach, vi } from 'vitest'
import { cleanup } from '@testing-library/react'
import { fetchMocker } from './fetchMocker'
import { clearToken } from '@/lib/token'

fetchMocker.enableMocks()

beforeEach(() => {
  fetchMocker.resetMocks()
})

afterEach(() => {
  cleanup()
  clearToken()
  vi.restoreAllMocks()
})
