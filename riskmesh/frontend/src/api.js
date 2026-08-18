import * as db from './db.js'
import { MESSAGE_PAGE_SIZE } from './core/config.js'
import { t } from './core/i18n.js'

const MAX_PENDING_FRAMES = 1000
const INITIAL_RECONNECT_DELAY_MS = 500
const MAX_RECONNECT_DELAY_MS = 30000

export const MESSAGE_TYPES = [
  ['TEXT', '文本'],
  ['RICH_TEXT', '富文本'],
  ['IMAGE', '图片'],
  ['VOICE', '语音'],
  ['VIDEO', '视频'],
  ['QUOTE', '引用']
]

export class IMClient {
  constructor(config) {
    this.config = { ...config }
    this.socket = null
    this.handlers = new Map()
    this.currentConversation = null
    this.connected = false
    this.reconnectTimer = null
    this.presenceTimer = null
    this.shouldReconnect = false
    this.connectionGeneration = 0
    this.pendingFrames = new Map()
    this.reconnectAttempt = 0
    this.lastTransportErrorAt = 0
    if (typeof globalThis.addEventListener === 'function') {
      globalThis.addEventListener('online', () => {
        if (this.shouldReconnect) this.connect()
      })
    }
  }

  configure(config) {
    this.config = { ...this.config, ...config }
  }

  on(type, handler) {
    if (!this.handlers.has(type)) this.handlers.set(type, new Set())
    this.handlers.get(type).add(handler)
    return () => this.handlers.get(type)?.delete(handler)
  }

  emit(type, payload) {
    for (const handler of this.handlers.get(type) || []) {
      try {
        const result = handler(payload)
        if (result && typeof result.catch === 'function') result.catch((error) => this.emit('handler-error', error))
      } catch (error) {
        this.emit('handler-error', error)
      }
    }
  }

  headers() {
    const headers = {
      'X-Actor-User-ID': this.config.actorUserId,
      'Content-Type': 'application/json'
    }
    if (this.config.accessToken) headers.Authorization = `Bearer ${this.config.accessToken}`
    return headers
  }

  async request(path, options = {}) {
    return this.requestBase(this.config.httpBaseUrl, path, options)
  }

  async requestControl(path, options = {}) {
    return this.requestBase(this.config.controlBaseUrl || this.config.httpBaseUrl, path, options)
  }

  async requestBase(baseURL, path, options = {}) {
    const request = {
      method: options.method || 'GET',
      headers: { ...this.headers(), ...(options.headers || {}) },
      body: options.body
    }
    const url = `${baseURL.replace(/\/$/, '')}${path}`
    const bridge = window.riskmeshDesktop?.request
    const response = bridge ? await bridge({ url, ...request }) : await fetch(url, request)
    const body = typeof response.body === 'string' ? response.body : await response.text()
    let value = null
    try { value = body ? JSON.parse(body) : null } catch { value = { message: body } }
    if (!response.ok && !(response.status >= 200 && response.status < 300)) {
      const message = value?.error?.message || value?.message || t('api.requestFailed', { status: response.status })
      throw new Error(message)
    }
    return value
  }

  async register(input) {
    return this.requestBase(this.config.userBaseUrl, '/api/v1/auth/register', { method: 'POST', body: JSON.stringify(input) })
  }

  async login(input) {
    return this.requestBase(this.config.userBaseUrl, '/api/v1/auth/login', { method: 'POST', body: JSON.stringify(input) })
  }

  async me() {
    return this.requestBase(this.config.userBaseUrl, '/api/v1/auth/me')
  }

  async listFriends() {
    return this.requestBase(this.config.userBaseUrl, '/api/v1/friends?limit=100')
  }

  async listContacts({ cursor = '', limit = 100 } = {}) {
    const params = new URLSearchParams({ limit: String(limit) })
    if (cursor) params.set('cursor', cursor)
    return this.requestBase(this.config.userBaseUrl, `/api/v1/contacts?${params}`)
  }

  async updateContactRemark(friendUserId, remark) {
    return this.requestBase(this.config.userBaseUrl, `/api/v1/contacts/${encodeURIComponent(friendUserId)}`, {
      method: 'PATCH', body: JSON.stringify({ remark })
    })
  }

  async searchUsers(query) {
    return this.requestBase(this.config.userBaseUrl, `/api/v1/users/search?q=${encodeURIComponent(query)}&limit=100`)
  }

  async getUser(userId) {
    return this.requestBase(this.config.userBaseUrl, `/api/v1/users/${encodeURIComponent(userId)}`)
  }

  async addFriend(friendUserId) {
    return this.requestBase(this.config.userBaseUrl, '/api/v1/friends', { method: 'POST', body: JSON.stringify({ friendUserId }) })
  }

  async listGroups({ cursor = '', limit = 50 } = {}) {
    const params = new URLSearchParams({ limit: String(limit) })
    if (cursor) params.set('cursor', cursor)
    return this.request(`/api/v1/im/groups?${params}`)
  }

  async createGroup(input) {
    return this.request('/api/v1/im/groups', { method: 'POST', body: JSON.stringify(input) })
  }

  async getGroup(groupId) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}`)
  }

  async updateGroup(groupId, input) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}`, { method: 'PATCH', body: JSON.stringify(input) })
  }

  async addGroupMembers(groupId, userIds) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}/members`, { method: 'POST', body: JSON.stringify({ userIds }) })
  }

  async removeGroupMember(groupId, userId) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}/members/${encodeURIComponent(userId)}`, { method: 'DELETE' })
  }

  async leaveGroup(groupId) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}/leave`, { method: 'POST' })
  }

  async getGroupConversation(groupId) {
    return this.request(`/api/v1/im/groups/${encodeURIComponent(groupId)}/conversation`, { method: 'POST' })
  }

  async listConversations({ cursor = '', limit = 50 } = {}) {
    const params = new URLSearchParams({ limit: String(limit) })
    if (cursor) params.set('cursor', cursor)
    return this.request(`/api/v1/im/conversations?${params}`)
  }

  async listIncidents({ status = '' } = {}) {
    const query = status ? `?status=${encodeURIComponent(status)}` : ''
    return this.requestControl(`/api/v1/incidents${query}`)
  }

  async getIncident(incidentId) {
    return this.requestControl(`/api/v1/incidents/${encodeURIComponent(incidentId)}`)
  }

  async acknowledgeIncident(incidentId, input) {
    return this.requestControl(`/api/v1/incidents/${encodeURIComponent(incidentId)}/ack`, {
      method: 'POST',
      body: JSON.stringify(input)
    })
  }

  async listConversationUpdates({ cursor = '', limit = 100 } = {}) {
    const params = new URLSearchParams({ limit: String(limit) })
    if (cursor) params.set('cursor', cursor)
    return this.request(`/api/v1/im/conversations/updates?${params}`)
  }

  async getOrCreateConversation(recipientUserId) {
    return this.request('/api/v1/im/conversations', {
      method: 'POST',
      body: JSON.stringify({ recipientUserId })
    })
  }

  async getMessages(conversationId, { beforeSeq = 0, afterSeq = 0, limit = 50 } = {}) {
    const params = new URLSearchParams({ limit: String(limit) })
    if (beforeSeq > 0) params.set('beforeSeq', String(beforeSeq))
    if (afterSeq > 0) params.set('afterSeq', String(afterSeq))
    return this.request(`/api/v1/im/conversations/${encodeURIComponent(conversationId)}/messages?${params}`)
  }

  async getPeerReadCursor(conversationId) {
    return this.request(`/api/v1/im/conversations/${encodeURIComponent(conversationId)}/peer-read`)
  }

  selectConversation(conversation) {
    this.currentConversation = conversation || null
    this.startPresencePolling()
    if (this.connected) this.sendPresenceWatch()
  }

  startPresencePolling() {
    if (this.presenceTimer) clearInterval(this.presenceTimer)
    this.presenceTimer = null
    if (!this.currentConversation) return
    this.presenceTimer = setInterval(() => this.sendPresenceWatch(), 5000)
  }

  connect() {
    this.shouldReconnect = true
    if (!this.config.actorUserId || (globalThis.navigator && globalThis.navigator.onLine === false)) return
    if (typeof WebSocket !== 'function') {
      this.reportTransportError(new Error('WebSocket unavailable'))
      this.scheduleReconnect()
      return
    }
    if (this.socket && [WebSocket.OPEN, WebSocket.CONNECTING].includes(this.socket.readyState)) return
    this.connectionGeneration += 1
    const generation = this.connectionGeneration
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    const previousSocket = this.socket
    this.socket = null
    if (previousSocket) previousSocket.close()
    const base = this.config.websocketBaseUrl.replace(/\/$/, '').replace(/^http/, 'ws')
    const params = new URLSearchParams({ actorUserId: this.config.actorUserId })
    let socket
    try {
      socket = new WebSocket(`${base}/ws?${params}`)
    } catch (error) {
      this.reportTransportError(error)
      this.scheduleReconnect()
      return
    }
    this.socket = socket
    socket.addEventListener('open', () => {
      if (this.socket !== socket || generation !== this.connectionGeneration) return
      this.connected = true
      this.reconnectAttempt = 0
      this.emit('status', { connected: true })
      this.sendPresenceWatch()
      this.flushPendingFrames()
    })
    socket.addEventListener('message', (event) => {
      try {
        this.handleFrame(JSON.parse(event.data))
      } catch (error) {
        this.emit('error', new Error(t('api.messageParseFailed', { error: error.message })))
      }
    })
    socket.addEventListener('error', () => this.emit('error', new Error(t('api.websocketFailed'))))
    socket.addEventListener('close', () => {
      if (this.socket !== socket || generation !== this.connectionGeneration) return
      this.socket = null
      this.connected = false
      this.emit('status', { connected: false })
      this.scheduleReconnect()
    })
  }

  scheduleReconnect() {
    if (!this.shouldReconnect || this.reconnectTimer || (globalThis.navigator && globalThis.navigator.onLine === false)) return
    const exponent = Math.min(this.reconnectAttempt, 6)
    const baseDelay = Math.min(MAX_RECONNECT_DELAY_MS, INITIAL_RECONNECT_DELAY_MS * (2 ** exponent))
    const delay = Math.round(baseDelay * (0.8 + Math.random() * 0.4))
    this.reconnectAttempt += 1
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      this.connect()
    }, delay)
  }

  reportTransportError(error) {
    const now = Date.now()
    if (now - this.lastTransportErrorAt < 3000) return
    this.lastTransportErrorAt = now
    this.emit('error', error instanceof Error ? error : new Error(String(error || 'WebSocket connection failed')))
  }

  disconnect() {
    this.shouldReconnect = false
    this.connectionGeneration += 1
    if (this.reconnectTimer) clearTimeout(this.reconnectTimer)
    this.reconnectTimer = null
    this.pendingFrames.clear()
    this.reconnectAttempt = 0
    if (this.presenceTimer) clearInterval(this.presenceTimer)
    this.presenceTimer = null
    const socket = this.socket
    this.socket = null
    if (socket) socket.close()
    this.connected = false
    this.emit('status', { connected: false })
  }

  handleFrame(frame) {
    if (!frame || typeof frame !== 'object' || Array.isArray(frame) || typeof frame.type !== 'string') {
      this.emit('protocol-error', { reason: 'frame_shape_invalid', frame })
      return
    }
    if (frame.type === 'history') {
      this.emit('history', frame.payload || { items: [] })
      return
    }
    if (frame.type === 'message') {
      this.emit('message', frame.payload)
      return
    }
    if (frame.type === 'message_retracted') {
      this.emit('retracted', frame.payload)
      return
    }
    if (frame.type === 'read') {
      this.emit('read', frame.payload)
      return
    }
    if (frame.type === 'presence') {
      this.emit('presence', frame.payload)
      return
    }
    if (frame.type === 'accepted') {
      this.emit('accepted', frame)
      return
    }
    if (frame.type === 'error') {
      const payload = frame.payload && typeof frame.payload === 'object' ? frame.payload : {}
      this.emit('rejected', { ...payload, clientMessageId: frame.clientMessageId || payload.clientMessageId || '' })
      this.emit('error', new Error(frame.payload?.message || t('api.imOperationFailed')))
    }
  }

  sendMessage(type, payload, clientMessageId) {
    return this.sendReliable({ type, clientMessageId, payload })
  }

  markRead(sequence, conversationId = this.currentConversation?.conversationId) {
    return this.sendReliable({ type: 'READ', payload: { conversationId, sequence } })
  }

  sendPresenceWatch() {
    const conversation = this.currentConversation
    if (!conversation || !this.socket || this.socket.readyState !== WebSocket.OPEN) return
    if (conversation.kind === 'GROUP' || conversation.groupId) return
    const userId = conversation.participantA === this.config.actorUserId
      ? conversation.participantB
      : conversation.participantA
    this.sendReliable({ type: 'PRESENCE', payload: { conversationId: conversation.conversationId, userId } })
  }

  retract(messageId, clientMessageId, conversationId = this.currentConversation?.conversationId) {
    return this.sendReliable({ type: 'RETRACT', clientMessageId, payload: { conversationId, messageId } })
  }

  sendReliable(value) {
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      try {
        this.socket.send(JSON.stringify(value))
        const key = value?.clientMessageId
          ? `message:${value.clientMessageId}`
          : `${value?.type || 'frame'}:${value?.payload?.conversationId || ''}`
        this.pendingFrames.delete(key)
        return true
      } catch (error) {
        this.reportTransportError(error)
      }
    }
    this.queueFrame(value)
    return false
  }

  queueFrame(value) {
    const conversationId = value?.payload?.conversationId || ''
    const key = value?.clientMessageId
      ? `message:${value.clientMessageId}`
      : `${value?.type || 'frame'}:${conversationId}`
    this.pendingFrames.set(key, value)
    while (this.pendingFrames.size > MAX_PENDING_FRAMES) {
      this.pendingFrames.delete(this.pendingFrames.keys().next().value)
    }
  }

  flushPendingFrames() {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN || !this.pendingFrames.size) return
    const frames = [...this.pendingFrames.values()]
    this.pendingFrames.clear()
    for (const value of frames) {
      try {
        this.socket.send(JSON.stringify(value))
      } catch (error) {
        this.reportTransportError(error)
        this.queueFrame(value)
        break
      }
    }
  }

  send(value) {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) throw new Error(t('api.notConnected'))
    this.socket.send(JSON.stringify(value))
  }

  async loadConversation(conversation) {
    await db.putConversation(conversation, this.config.actorUserId)
    try {
      const page = await this.getMessages(conversation.conversationId, { limit: MESSAGE_PAGE_SIZE })
      await db.putMessages(page.items || [])
      return page.items || []
    } catch {
      return db.getMessagesPage(conversation.conversationId, { limit: MESSAGE_PAGE_SIZE }).catch(() => [])
    }
  }
}
