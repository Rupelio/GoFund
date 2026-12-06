import { api } from './client.js'

export const assistantApi = {
  getOverview(token) {
    return api.get('/api/assistant/overview', { token })
  },

  sendMessage(token, message) {
    return api.post('/api/assistant/chat', { message }, { token })
  },

  clearChat(token) {
    return api.delete('/api/assistant/chat', { token })
  },

  updateSettings(token, payload) {
    return api.put('/api/assistant/settings', payload, { token })
  },

  testSettings(token, payload) {
    return api.post('/api/assistant/settings/test', payload, { token })
  },

  listModels(token, payload) {
    return api.post('/api/assistant/models', payload, { token })
  },

  evaluateSpend(token, payload) {
    return api.post('/api/assistant/evaluate-spend', payload, { token })
  },

  confirmDecision(token, payload) {
    return api.post('/api/assistant/confirm-decision', payload, { token })
  },
}

// Backwards-compatible export name
export const guardianApi = assistantApi
