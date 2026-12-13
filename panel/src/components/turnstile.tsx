import { useEffect, useRef } from 'react'

type TurnstileOptions = {
  sitekey: string
  action?: string
  size?: 'normal' | 'flexible' | 'compact'
  'response-field-name'?: string
}

declare global {
  interface Window {
    turnstile?: {
      render(el: HTMLElement, options: TurnstileOptions): string
      remove(id: string): void
    }
  }
}

// Renders the widget, which adds a hidden turnstile_token input to the form.
export function Turnstile() {
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!ref.current || !window.turnstile) return
    const id = window.turnstile.render(ref.current, {
      sitekey: import.meta.env.VITE_TURNSTILE_SITE_KEY,
      action: 'login',
      size: 'flexible',
      'response-field-name': 'turnstile_token',
    })
    return () => window.turnstile?.remove(id)
  }, [])

  return <div ref={ref} />
}
