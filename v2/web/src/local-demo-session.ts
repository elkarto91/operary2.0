/// <reference types="vite/client" />

import { validateTenant, type AuthContext } from './api'

const prefix = '#local-demo='

export function takeLocalDemoSession(): AuthContext | null {
  if (import.meta.env.VITE_LOCAL_DEMO !== 'true' || window.location.origin !== 'http://127.0.0.1:5175') return null
  const hash = window.location.hash
  if (!hash.startsWith(prefix)) return null

  // Remove the one-time launch fragment before React starts or sends API requests.
  window.history.replaceState(window.history.state, '', window.location.pathname + window.location.search)
  const credentials = hash.slice(prefix.length)
  const separator = credentials.indexOf('.')
  const tenant = credentials.slice(0, separator)
  const token = credentials.slice(separator + 1)
  if (separator < 0 || !validateTenant(tenant) || token.length > 8192 ||
      !/^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/.test(token)) return null
  return { tenant, token }
}
