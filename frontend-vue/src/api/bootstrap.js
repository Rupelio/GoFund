import { api } from './client.js'

export function fetchBootstrap(token, { signal } = {}) {
  return api.get('/api/bootstrap', { token, signal })
}
