import '@testing-library/jest-dom/vitest'
import { afterEach, beforeEach, vi } from 'vitest'
import { cleanup } from '@testing-library/react'
import { fetchMocker } from './fetchMocker'
import { clearToken } from '@/lib/token'

fetchMocker.enableMocks()

window.turnstile = {
  render: (el, options) => {
    el.innerHTML = `<input type="hidden" name="${options['response-field-name']}" value="test-token">`
    return 'widget-1'
  },
  remove: () => {},
}

beforeEach(() => {
  fetchMocker.resetMocks()
})

afterEach(() => {
  cleanup()
  clearToken()
  vi.restoreAllMocks()
})
