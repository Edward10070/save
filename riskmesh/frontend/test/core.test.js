import test from 'node:test'
import assert from 'node:assert/strict'
import { BUILD_CONFIG, DEFAULT_CONFIG, MESSAGE_PAGE_SIZE, mergeConfig } from '../src/core/config.js'
import { conversationPreview, conversationTitle, displayUser, getRecipient, mergeMessages, messageStatusLabel, sortConversations, sortMessages } from '../src/core/helpers.js'
import { EMOJI, insertAtCaret } from '../src/core/emoji.js'
import { messagePreview } from '../src/core/message-preview.js'
import { validateMessage } from '../src/core/message-guard.js'
import { IMClient } from '../src/api.js'
import { sortGroupMembers } from '../src/modules/groups.js'
import { MessagesModule } from '../src/modules/messages.js'
import { AuthModule } from '../src/modules/auth.js'
import { getLocale, setLocale, t } from '../src/core/i18n.js'

class FakeWebSocket {
  static OPEN = 1

  static instances = []

  constructor(url) {
    this.url = url
    this.readyState = 0
    this.listeners = new Map()
    this.sent = []
    FakeWebSocket.instances.push(this)
  }

  addEventListener(type, handler) {
    if (!this.listeners.has(type)) this.listeners.set(type, [])
    this.listeners.get(type).push(handler)
  }

  emit(type, value = {}) {
    for (const handler of this.listeners.get(type) || []) handler(value)
  }

  open() {
    this.readyState = FakeWebSocket.OPEN
    this.emit('open')
  }

  send(value) {
    this.sent.push(JSON.parse(value))
  }

  close() {
    this.readyState = 3
    this.emit('close')
  }
}

test('configuration merge keeps build endpoints and applies session values', () => {
  const config = mergeConfig({ actorUserId: 'usr_a', httpBaseUrl: 'http://localhost:1' })
  assert.equal(config.userBaseUrl, BUILD_CONFIG.userBaseUrl)
  assert.equal(config.controlBaseUrl, BUILD_CONFIG.controlBaseUrl)
  assert.equal(config.actorUserId, 'usr_a')
  assert.equal(config.httpBaseUrl, DEFAULT_CONFIG.httpBaseUrl)
})

test('localization catalogs provide Chinese, English, and Thai labels', () => {
  const previous = getLocale()
  assert.equal(setLocale('zh-CN'), 'zh-CN')
  assert.equal(t('incident.title'), '事件中心')
  assert.equal(setLocale('en'), 'en')
  assert.equal(t('incident.title'), 'Incident Center')
  assert.equal(setLocale('th'), 'th')
  assert.equal(t('incident.title'), 'ศูนย์เหตุการณ์')
  setLocale(previous)
})

test('incident API uses the control plane and carries the logged-in user for acknowledgement', async () => {
  const client = new IMClient({ actorUserId: 'usr_a', controlBaseUrl: 'http://localhost:8080' })
  const requests = []
  client.requestControl = async (path, options = {}) => {
    requests.push({ path, options })
    return path.includes('/ack') ? { incident: { incidentId: 'inc-1', status: 'ACKNOWLEDGED' } } : { items: [] }
  }
  await client.listIncidents({ status: 'TRIGGERED' })
  await client.acknowledgeIncident('inc-1', { userId: 'usr_a', channel: 'WEB', ackToken: 'ack-1' })
  assert.equal(requests[0].path, '/api/v1/incidents?status=TRIGGERED')
  assert.equal(requests[1].path, '/api/v1/incidents/inc-1/ack')
  assert.equal(JSON.parse(requests[1].options.body).userId, 'usr_a')
})

test('message merge is idempotent for server and client identifiers', () => {
  const merged = mergeMessages([
    { messageId: 'local-1', clientMessageId: 'client-1', status: 'SENDING' }
  ], [
    { messageId: 'server-1', clientMessageId: 'client-1', status: 'SENT', serverSeq: 7 },
    { messageId: 'server-2', clientMessageId: 'client-2', status: 'READ' }
  ])
  assert.deepEqual(merged, [
    { messageId: 'server-1', clientMessageId: 'client-1', status: 'SENT', serverSeq: 7 },
    { messageId: 'server-2', clientMessageId: 'client-2', status: 'READ' }
  ])
})

test('failed local messages stay in chronological position', () => {
  const sorted = sortMessages([
    { messageId: 'server-2', serverSeq: 2, createdAt: '2026-08-10T10:02:00.000Z' },
    { messageId: 'failed', serverSeq: 0, status: 'FAILED', createdAt: '2026-08-10T10:03:00.000Z' },
    { messageId: 'server-1', serverSeq: 1, createdAt: '2026-08-10T10:01:00.000Z' }
  ])
  assert.deepEqual(sorted.map((message) => message.messageId), ['server-1', 'server-2', 'failed'])
})

test('conversation recipient and message status remain transport-independent', () => {
  assert.equal(getRecipient({ participantA: 'usr_a', participantB: 'usr_b' }, 'usr_a'), 'usr_b')
  assert.equal(getRecipient({ participantA: 'usr_a', participantB: 'usr_b' }, 'usr_b'), 'usr_a')
  assert.equal(messageStatusLabel({ status: 'READ' }, true), '已读')
  assert.equal(messageStatusLabel({ status: 'RETRACTED' }, true), '已撤回')
})

test('group conversations use the group identity instead of a fake peer', () => {
  const state = { config: { actorUserId: 'usr_a' }, friends: [] }
  const group = { kind: 'GROUP', groupId: 'grp_risk', groupName: 'Risk Team', participantA: '', participantB: '' }
  assert.equal(getRecipient(group, 'usr_a'), '')
  assert.equal(conversationTitle(group, state), 'Risk Team')
})

test('group members are ordered by role and displayed by username', () => {
  const members = sortGroupMembers([
    { userId: 'usr_member', role: 'MEMBER' },
    { userId: 'usr_admin', role: 'ADMIN' },
    { userId: 'usr_owner', role: 'OWNER' }
  ], [
    { user: { userId: 'usr_member', username: 'charlie', displayName: 'Charlie Name' } },
    { user: { userId: 'usr_admin', username: 'bob', displayName: 'Bob Name' } },
    { user: { userId: 'usr_owner', username: 'alice', displayName: 'Alice Name' } }
  ], { actorUserId: 'usr_owner', username: 'alice' })
  assert.deepEqual(members.map((member) => member.userId), ['usr_owner', 'usr_admin', 'usr_member'])
})

test('global websocket connects after login without a conversation and carries read context', () => {
  const previousWebSocket = globalThis.WebSocket
  globalThis.WebSocket = FakeWebSocket
  FakeWebSocket.instances = []
  const client = new IMClient({ actorUserId: 'usr_b', websocketBaseUrl: 'ws://localhost:8083' })
  const statuses = []
  client.on('status', (value) => statuses.push(value.connected))
  client.connect()
  const socket = FakeWebSocket.instances[0]
  assert.equal(new URL(socket.url).searchParams.get('actorUserId'), 'usr_b')
  assert.equal(new URL(socket.url).searchParams.get('recipientUserId'), null)
  socket.open()
  client.selectConversation({ conversationId: 'cnv_a_b', participantA: 'usr_a', participantB: 'usr_b' })
  assert.deepEqual(socket.sent[0], { type: 'PRESENCE', payload: { conversationId: 'cnv_a_b', userId: 'usr_a' } })
  client.markRead(4)
  assert.deepEqual(socket.sent[1], { type: 'READ', payload: { conversationId: 'cnv_a_b', sequence: 4 } })
  assert.deepEqual(statuses, [true])
  client.disconnect()
  assert.deepEqual(statuses, [true, false])
  globalThis.WebSocket = previousWebSocket
})

test('conversation update polling carries only the cursor and page size', async () => {
  const client = new IMClient({ actorUserId: 'usr_a', httpBaseUrl: 'http://localhost:8086' })
  let requestedPath = ''
  client.request = async (path) => {
    requestedPath = path
    return { items: [], nextCursor: 'next', hasMore: false }
  }
  const page = await client.listConversationUpdates({ cursor: 'cursor-value', limit: 3 })
  assert.equal(requestedPath, '/api/v1/im/conversations/updates?limit=3&cursor=cursor-value')
  assert.equal(page.nextCursor, 'next')
})

test('opening a conversation only fetches the newest bounded page, including notifications', async () => {
  const conversation = {
    conversationId: 'cnv_a_b',
    participantA: 'usr_a',
    participantB: 'usr_b',
    lastMessageSeq: 21
  }
  const latest = {
    conversationId: conversation.conversationId,
    messageId: 'msg_21',
    senderUserId: 'usr_b',
    serverSeq: 21,
    type: 'SYSTEM_NOTIFICATION',
    category: 'NOTIFICATION',
    content: { notification: { kind: 'RISK_ALERT', body: 'action required' } },
    createdAt: '2026-08-10T10:21:00.000Z'
  }
  const requests = []
  const cachedRequests = []
  const state = {
    config: { actorUserId: 'usr_a', displayName: 'Alice' },
    conversations: [conversation],
    currentConversation: null,
    messages: [],
    friends: [],
    replyingTo: null,
    loadingMessages: false,
    messagesLoadingOlder: false,
    messagesHasOlder: true,
    connected: false,
    presence: {}
  }
  const module = new MessagesModule({
    state,
    elements: { 'conversation-panel': { classList: { remove() {} } } },
    client: {
      connected: false,
      selectConversation() {},
      connect() {},
      async getMessages(...args) {
        requests.push(args)
        return { items: [latest], nextCursor: '20' }
      }
    },
    db: {
      async getMessagesPage(...args) { cachedRequests.push(args); return [] },
      async putMessages() {},
      async putConversation() {}
    },
    ui: { showToast() {} },
    onChange() {}
  })
  module.render = () => {}
  module.markCurrentReadIfIncoming = async () => {}

  await module.open(conversation)

  assert.equal(cachedRequests[0][1].limit, MESSAGE_PAGE_SIZE)
  assert.equal(requests[0][1].limit, MESSAGE_PAGE_SIZE)
  assert.equal(state.messages.length, 1)
  assert.equal(state.messages[0].type, 'SYSTEM_NOTIFICATION')
  assert.equal(state.messagesHasOlder, true)
})

test('scrolling to the top requests the next older page without reloading the timeline', async () => {
  const conversation = { conversationId: 'cnv_a_b' }
  const state = {
    config: { actorUserId: 'usr_a' },
    currentConversation: conversation,
    messages: Array.from({ length: MESSAGE_PAGE_SIZE }, (_, index) => ({
      conversationId: conversation.conversationId,
      messageId: `msg_${index + 21}`,
      senderUserId: 'usr_b',
      serverSeq: index + 21,
      type: 'TEXT',
      body: `message ${index + 21}`,
      createdAt: `2026-08-10T10:${String(index + 21).padStart(2, '0')}:00.000Z`
    })),
    friends: [],
    messagesLoadingOlder: false,
    messagesHasOlder: true,
    conversations: []
  }
  const list = { scrollHeight: 1000, scrollTop: 0 }
  const requests = []
  const module = new MessagesModule({
    state,
    elements: { 'message-list': list },
    client: {
      async getMessages(...args) {
        requests.push(args)
        return {
          items: [{
            conversationId: conversation.conversationId,
            messageId: 'msg_1',
            senderUserId: 'usr_b',
            serverSeq: 1,
            type: 'FRIEND_REQUEST',
            category: 'NOTIFICATION',
            content: { notification: { kind: 'FRIEND_REQUEST', body: 'friend request' } },
            createdAt: '2026-08-10T10:01:00.000Z'
          }],
          nextCursor: ''
        }
      }
    },
    db: { async putMessages() {}, async getMessagesPage() { return [] } },
    ui: { showToast() {} },
    onChange() {}
  })
  module.render = () => {}

  await module.loadOlderMessages()

  assert.deepEqual(requests[0][1], { beforeSeq: 21, limit: MESSAGE_PAGE_SIZE })
  assert.equal(state.messages.length, MESSAGE_PAGE_SIZE + 1)
  assert.equal(state.messages[0].type, 'FRIEND_REQUEST')
  assert.equal(state.messagesHasOlder, false)
})

test('friend display uses the directory name instead of the user id', () => {
  const state = { config: { actorUserId: 'usr_b', displayName: 'Bob' }, friends: [{ user: { userId: 'usr_a', displayName: 'Alice', username: 'alice' } }] }
  assert.equal(displayUser('usr_a', state), 'Alice')
})

test('conversation list uses bounded last-message metadata', () => {
  assert.equal(conversationPreview({ lastMessagePreview: '😀 hello' }), '😀 hello')
  assert.equal(conversationPreview({ lastMessageDeleted: true }), '消息已撤回')
  assert.equal(conversationPreview({ lastMessageType: 'IMAGE' }), '[图片]')
  const preview = messagePreview({ type: 'TEXT', body: '😀'.repeat(100) })
  assert.equal(Array.from(preview).length, 17)
  assert.equal(preview.endsWith('…'), true)
})

test('conversation sorting uses last message time instead of selection time', () => {
  const sorted = sortConversations([
    { conversationId: 'older', lastMessageAt: '2026-08-10T08:00:00.000Z', updatedAt: '2026-08-10T08:00:00.000Z' },
    { conversationId: 'newer', lastMessageAt: '2026-08-10T09:00:00.000Z', updatedAt: '2026-08-10T09:00:00.000Z' }
  ])
  assert.deepEqual(sorted.map((item) => item.conversationId), ['newer', 'older'])
})

test('emoji picker inserts unicode at the textarea caret', () => {
  const input = {
    value: 'Hi there',
    selectionStart: 2,
    selectionEnd: 2,
    setSelectionRange(start, end) { this.selectionStart = start; this.selectionEnd = end },
    dispatchEvent() {}
  }
  insertAtCaret(input, EMOJI[0])
  assert.equal(input.value, 'Hi😀 there')
  assert.equal(input.selectionStart, 4)
})

test('message guard quarantines malformed or oversized server messages', () => {
  const base = {
    conversationId: 'cnv_a_b',
    messageId: 'msg_1',
    senderUserId: 'usr_a',
    serverSeq: 1,
    type: 'TEXT',
    body: 'hello'
  }
  assert.equal(validateMessage({ ...base, serverSeq: 0 }).ok, false)
  assert.equal(validateMessage({ ...base, body: 'x'.repeat(65537) }).ok, false)
  assert.equal(validateMessage(base).ok, true)
  assert.equal(validateMessage({ ...base, serverSeq: 0 }, { allowLocal: true }).ok, true)
})

test('disconnected message frames are queued and flushed after reconnect', () => {
  const previousWebSocket = globalThis.WebSocket
  globalThis.WebSocket = FakeWebSocket
  FakeWebSocket.instances = []
  const client = new IMClient({ actorUserId: 'usr_a', websocketBaseUrl: 'ws://localhost:8083' })
  client.connect()
  const socket = FakeWebSocket.instances[0]
  assert.equal(client.sendMessage('TEXT', { conversationId: 'cnv_a_b', body: 'hello' }, 'client_1'), false)
  assert.equal(client.pendingFrames.size, 1)
  socket.open()
  assert.deepEqual(socket.sent, [{
    type: 'TEXT',
    clientMessageId: 'client_1',
    payload: { conversationId: 'cnv_a_b', body: 'hello' }
  }])
  client.disconnect()
  globalThis.WebSocket = previousWebSocket
})

test('invalid websocket frames emit protocol errors without throwing', () => {
  const client = new IMClient({ actorUserId: 'usr_a' })
  const errors = []
  client.on('protocol-error', (value) => errors.push(value.reason))
  client.handleFrame(null)
  client.handleFrame({ type: 42 })
  assert.deepEqual(errors, ['frame_shape_invalid', 'frame_shape_invalid'])
})

test('realtime sequence gaps trigger bounded history recovery', () => {
  const toasts = []
  const module = new MessagesModule({
    state: {
      config: { actorUserId: 'usr_a' },
      conversations: [{ conversationId: 'cnv_a_b', lastMessageSeq: 1 }],
      currentConversation: null,
      friends: []
    },
    elements: {},
    client: {},
    db: {},
    ui: { showToast: (message) => toasts.push(message) },
    onChange() {}
  })
  const pulls = []
  module.pullConversationMessages = async (...args) => pulls.push(args)
  const accepted = module.acceptMessage({
    conversationId: 'cnv_a_b',
    messageId: 'msg_3',
    senderUserId: 'usr_b',
    serverSeq: 3,
    type: 'TEXT',
    body: 'latest'
  })
  assert.equal(accepted, true)
  assert.deepEqual(pulls, [['cnv_a_b', 1, 2, 'recovery']])
  assert.equal(toasts.length, 0)
  module.stopConversationSync()
})

test('pending messages retry with the same client id while disconnected', async () => {
  const sent = []
  const persisted = []
  const module = new MessagesModule({
    state: {
      authenticated: true,
      config: { actorUserId: 'usr_a' },
      conversations: [],
      currentConversation: null,
      messages: [],
      friends: []
    },
    elements: {},
    client: {
      sendMessage: (...args) => { sent.push(args); return false }
    },
    db: {
      putOutbox: async (value) => persisted.push(value),
      putMessage: async () => {},
      deleteOutbox: async () => {}
    },
    ui: { showToast() {} },
    onChange() {}
  })
  const pending = {
    clientMessageId: 'client_retry_1',
    type: 'TEXT',
    payload: { conversationId: 'cnv_a_b', body: 'retry me' },
    attempts: 0,
    nextAttemptAt: 0,
    message: {
      conversationId: 'cnv_a_b',
      messageId: 'local_client_retry_1',
      clientMessageId: 'client_retry_1',
      senderUserId: 'usr_a',
      serverSeq: 0,
      type: 'TEXT',
      body: 'retry me',
      status: 'SENDING',
      createdAt: new Date().toISOString()
    }
  }
  module.outbox.set(pending.clientMessageId, pending)
  await module.dispatchPendingMessage(pending)
  assert.deepEqual(sent, [['TEXT', pending.payload, 'client_retry_1']])
  assert.equal(pending.attempts, 1)
  assert.equal(persisted.length, 1)
  module.stopConversationSync()
})

test('successful login still opens the main shell when optional initialization fails', async () => {
  const classList = { add() {}, remove() {}, toggle() {} }
  const elements = {
    'auth-screen': { classList },
    'app-topbar': { classList },
    'app-main': { classList }
  }
  const toasts = []
  const state = { config: { accessToken: '' }, authenticated: false }
  const auth = new AuthModule({
    state,
    elements,
    client: { configure() {}, connect() {} },
    db: { saveSettings: async () => { throw new Error('cache unavailable') } },
    ui: { showToast: (message) => toasts.push(message) },
    onAuthenticated: async () => { throw new Error('directory unavailable') },
    onLoggedOut() {}
  })
  await auth.activate({ user: { userId: 'usr_a', username: 'alice' }, accessToken: 'token' }, true)
  assert.equal(state.authenticated, true)
  assert.equal(state.config.actorUserId, 'usr_a')
  assert.equal(toasts.length, 1)
})
