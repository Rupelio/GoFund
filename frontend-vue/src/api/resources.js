import { api } from './client.js'

export const budgetsApi = {
  create(token, payload) {
    return api.post('/api/budgets', payload, { token })
  },
  update(token, id, payload) {
    return api.put(`/api/budgets/${encodeURIComponent(id)}`, payload, { token })
  },
  remove(token, id) {
    return api.del(`/api/budgets/${encodeURIComponent(id)}`, { token })
  },
}

export const goalsApi = {
  create(token, payload) {
    return api.post('/api/goals', payload, { token })
  },
  update(token, id, payload) {
    return api.put(`/api/goals/${encodeURIComponent(id)}`, payload, { token })
  },
  remove(token, id) {
    return api.del(`/api/goals/${encodeURIComponent(id)}`, { token })
  },
  addContribution(token, id, amount) {
    return api.post(`/api/goals/${encodeURIComponent(id)}/contributions`, { amount }, { token })
  },
}

export const accountsApi = {
  create(token, payload) {
    return api.post('/api/accounts', payload, { token })
  },
  update(token, id, payload) {
    return api.put(`/api/accounts/${encodeURIComponent(id)}`, payload, { token })
  },
  remove(token, id) {
    return api.del(`/api/accounts/${encodeURIComponent(id)}`, { token })
  },
}

export const categoriesApi = {
  create(token, payload) {
    return api.post('/api/categories', payload, { token })
  },
  update(token, id, payload) {
    return api.put(`/api/categories/${encodeURIComponent(id)}`, payload, { token })
  },
  remove(token, id) {
    return api.del(`/api/categories/${encodeURIComponent(id)}`, { token })
  },
}

export const projectionApi = {
  update(token, payload) {
    return api.put('/api/projection', payload, { token })
  },
}

export const summaryApi = {
  send(token, month) {
    return api.post(`/api/summary/send?month=${month}`, undefined, { token })
  },
}

export const marketRatesApi = {
  get(token, refresh = false) {
    return api.get('/api/market/rates', {
      token,
      params: refresh ? { refresh: '1' } : undefined,
    })
  },
}

export const inboxApi = {
  list(token) {
    return api.get('/api/inbox', { token })
  },
  confirm(token, id, payload) {
    return api.post(`/api/inbox/${encodeURIComponent(id)}/confirm`, payload, { token })
  },
  dismiss(token, id) {
    return api.post(`/api/inbox/${encodeURIComponent(id)}/dismiss`, undefined, { token })
  },
  getSettings(token) {
    return api.get('/api/inbox/settings', { token })
  },
  updateSettings(token, payload) {
    return api.put('/api/inbox/settings', payload, { token })
  },
  rotateToken(token) {
    return api.post('/api/inbox/token/rotate', undefined, { token })
  },
  simulateTest(token) {
    return api.post('/api/inbox/test', undefined, { token })
  },
}

export const profileApi = {
  deleteAccount(token, password) {
    return api.del('/api/me', { token, body: { password } })
  },
}

export const investmentsApi = {
  searchMarket(token, query, limit = 10) {
    return api.get('/api/investments/market/search', {
      token,
      params: { q: query, limit },
    })
  },
  quoteMarket(token, symbol) {
    return api.get('/api/investments/market/quote', {
      token,
      params: { symbol },
    })
  },
  list(token) {
    return api.get('/api/investments/assets', { token })
  },
  create(token, payload) {
    return api.post('/api/investments/assets', payload, { token })
  },
  update(token, id, payload) {
    return api.put(`/api/investments/assets/${encodeURIComponent(id)}`, payload, { token })
  },
  remove(token, id) {
    return api.del(`/api/investments/assets/${encodeURIComponent(id)}`, { token })
  },
  refreshQuote(token, id) {
    return api.post(`/api/investments/assets/${encodeURIComponent(id)}/quote`, undefined, { token })
  },
}
