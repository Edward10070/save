import {
  createAvatar,
  displayUser,
  formatDate,
  formatTime,
  getRecipient,
  mergeMessages,
  messageStatusLabel,
  randomID,
  sortConversations,
  sortMessages
} from '../core/helpers.js'
import { EMOJI, insertAtCaret } from '../core/emoji.js'
import { CONVERSATION_SYNC_INTERVAL_MS, MESSAGE_PAGE_SIZE } from '../core/config.js'
import { messagePreview } from '../core/message-preview.js'
import { validateMessage } from '../core/message-guard.js'
import { t } from '../core/i18n.js'

export class MessagesModule {
  constructor({ state, elements, client, db, ui, onChange, onDirectoryChanged }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.db = db
    this.ui = ui
    this.onChange = onChange
    this.onDirectoryChanged = onDirectoryChanged
    this.emojiBound = false
    this.conversationPulls = new Map()
    this.pendingConversationPulls = new Map()
    this.syncCursor = ''
    this.syncTimer = null
    this.syncInFlight = false
    this.outbox = new Map()
    this.retryTimer = null
    this.sequenceWatermarks = new Map()
    this.quarantinedMessages = new Set()
    this.lastClientErrorAt = 0
  }

  bindClientEvents() {
    this.client.on('status', ({ connected }) => {
      this.state.connected = connected
      if (!connected && this.state.currentConversation) {
        const peer = getRecipient(this.state.currentConversation, this.state.config.actorUserId)
        delete this.state.presence[peer]
      }
      this.onChange()
      if (connected) void this.retryPendingMessages()
    })
    this.client.on('history', (page) => {
      const values = (Array.isArray(page?.items) ? page.items : [])
        .filter((value) => this.acceptMessage(value, { source: 'history' }))
      this.state.messages = mergeMessages(this.state.messages, values)
      void this.db.putMessages(values).catch(() => {})
      this.markSequenceWatermark(values)
      this.state.loadingMessages = false
      this.render()
      void this.markCurrentReadIfIncoming()
    })
    this.client.on('message', (message) => void this.receive(message, { source: 'realtime' }))
    this.client.on('retracted', (message) => void this.receive(message, { source: 'realtime' }))
    this.client.on('accepted', (frame) => void this.accepted(frame))
    this.client.on('rejected', (value) => void this.rejected(value))
    this.client.on('protocol-error', (value) => this.reportBadTransport(value))
    this.client.on('handler-error', (error) => this.reportBadTransport({ reason: 'handler_error', error }))
    this.client.on('read', (cursor) => {
      void this.db.putReadCursor(cursor).catch(() => {})
      this.state.messages = this.state.messages.map((message) => {
        if (message.conversationId !== cursor.conversationId || message.serverSeq > cursor.lastReadSeq) return message
        const readByActor = cursor.userId === this.state.config.actorUserId
        const shouldMark = readByActor
          ? message.senderUserId !== this.state.config.actorUserId
          : message.senderUserId === this.state.config.actorUserId
        return shouldMark ? { ...message, read: true, status: message.deleted ? 'RETRACTED' : 'READ' } : message
      })
      if (cursor.userId === this.state.config.actorUserId) this.clearConversationUnread(cursor.conversationId)
      this.render()
      this.onChange()
    })
    this.client.on('presence', (presence) => {
      if (!presence?.userId) return
      this.state.presence[presence.userId] = Boolean(presence.online)
      this.onChange()
    })
    this.client.on('error', (error) => {
      this.state.connected = false
      this.onChange('error')
      const now = Date.now()
      if (now - this.lastClientErrorAt < 3000) return
      this.lastClientErrorAt = now
      this.ui.showToast(error.message || t('auth.connectionFailed'), true)
    })
  }

  acceptMessage(value, { source = 'realtime', allowLocal = false } = {}) {
    const result = validateMessage(value, { allowLocal })
    if (!result.ok) {
      this.quarantineMessage(value, result.reason)
      return false
    }
    if (source === 'realtime') this.observeRealtimeSequence(result.value)
    return true
  }

  quarantineMessage(value, reason) {
    const key = `${value?.conversationId || 'unknown'}:${value?.messageId || reason}`
    if (this.quarantinedMessages.has(key)) return
    this.quarantinedMessages.add(key)
    if (this.quarantinedMessages.size > 1000) this.quarantinedMessages.delete(this.quarantinedMessages.values().next().value)
    this.ui.showToast(t('message.invalidSkipped'), true)
    const sequence = Number(value?.serverSeq || 0)
    if (value?.conversationId && sequence > 1) this.scheduleGapRecovery(value.conversationId, sequence - 1, sequence)
  }

  reportBadTransport(value) {
    const now = Date.now()
    if (now - this.lastClientErrorAt < 3000) return
    this.lastClientErrorAt = now
    this.ui.showToast(t('message.transportRecovered'), true)
    this.onChange('error')
    void value
  }

  observeRealtimeSequence(message) {
    const conversationId = message.conversationId
    const sequence = Number(message.serverSeq || 0)
    if (!conversationId || sequence <= 0) return
    const current = this.state.conversations.find((item) => item.conversationId === conversationId)
    const known = this.sequenceWatermarks.get(conversationId) ?? Number(current?.lastMessageSeq || 0)
    if (known > 0 && sequence > known + 1) this.scheduleGapRecovery(conversationId, known, sequence - 1)
    this.sequenceWatermarks.set(conversationId, Math.max(known, sequence))
  }

  markSequenceWatermark(values) {
    for (const value of values || []) {
      const conversationId = value?.conversationId
      const sequence = Number(value?.serverSeq || 0)
      if (!conversationId || sequence <= 0) continue
      this.sequenceWatermarks.set(conversationId, Math.max(this.sequenceWatermarks.get(conversationId) || 0, sequence))
    }
  }

  scheduleGapRecovery(conversationId, afterSeq, targetSeq) {
    if (!conversationId || targetSeq <= afterSeq) return
    const pending = this.pendingConversationPulls.get(conversationId)
    if (pending) {
      pending.afterSeq = Math.min(Number(pending.afterSeq || afterSeq), afterSeq)
      pending.targetSeq = Math.max(Number(pending.targetSeq || 0), targetSeq)
      return
    }
    this.pendingConversationPulls.set(conversationId, { afterSeq, targetSeq })
    void this.pullConversationMessages(conversationId, afterSeq, targetSeq, 'recovery').catch(() => {})
  }

  async open(conversation) {
    this.state.currentConversation = conversation
    this.clearConversationUnread(conversation.conversationId)
    this.client.selectConversation(conversation)
    this.state.loadingMessages = true
    this.state.messages = []
    this.state.messagesLoadingOlder = false
    this.state.messagesHasOlder = true
    this.state.replyingTo = null
    this.onChange()
    this.elements['conversation-panel'].classList.remove('open')

    const cached = await this.db.getMessagesPage(conversation.conversationId, { limit: MESSAGE_PAGE_SIZE }).catch(() => [])
    this.state.messages = cached
    this.render()
    try {
      // With no cursor the service returns the newest page. Keep normal and
      // notification messages in the same sequence-based pagination.
      const page = await this.client.getMessages(conversation.conversationId, { limit: MESSAGE_PAGE_SIZE })
      const values = (Array.isArray(page?.items) ? page.items : [])
        .filter((value) => this.acceptMessage(value, { source: 'history' }))
      this.state.messages = mergeMessages([], values)
      await this.db.putMessages(values)
      this.markSequenceWatermark(values)
      const latest = values.reduce((current, value) =>
        !current || Number(value.serverSeq || 0) > Number(current.serverSeq || 0) ? value : current, null)
      if (latest) {
        const updatedConversation = this.upsertConversation(latest)
        await this.db.putConversation(updatedConversation, this.state.config.actorUserId).catch(() => {})
        this.onChange()
      }
      this.state.messagesHasOlder = Boolean(page.nextCursor)
    } catch (error) {
      if (!cached.length) this.ui.showToast(t('message.historyFailed', { error: error.message }), true)
    }
    this.state.loadingMessages = false
    this.render()
    if (!this.client.connected) this.client.connect()
    await this.markCurrentReadIfIncoming()
  }

  async loadOlderMessages() {
    const conversation = this.state.currentConversation
    if (!conversation || this.state.messagesLoadingOlder || !this.state.messagesHasOlder) return
    const sequences = this.state.messages.map((message) => Number(message.serverSeq || 0)).filter((value) => value > 0)
    const oldest = Math.min(...sequences)
    if (!Number.isFinite(oldest) || oldest <= 1) {
      this.state.messagesHasOlder = false
      return
    }
    this.state.messagesLoadingOlder = true
    const list = this.elements['message-list']
    const previousHeight = list.scrollHeight
    const previousTop = list.scrollTop
    try {
      const page = await this.client.getMessages(conversation.conversationId, { beforeSeq: oldest, limit: MESSAGE_PAGE_SIZE })
      const values = (Array.isArray(page?.items) ? page.items : [])
        .filter((value) => this.acceptMessage(value, { source: 'history' }))
      this.state.messages = mergeMessages(values, this.state.messages)
      this.state.messagesHasOlder = Boolean(page.nextCursor)
      await this.db.putMessages(values)
      this.markSequenceWatermark(values)
      this.render({ preserveScroll: true, previousHeight, previousTop })
    } catch (error) {
      const cached = await this.db.getMessagesPage(conversation.conversationId, { beforeSeq: oldest, limit: MESSAGE_PAGE_SIZE }).catch(() => [])
      if (cached.length) {
        this.state.messages = mergeMessages(cached, this.state.messages)
        this.state.messagesHasOlder = cached.length >= MESSAGE_PAGE_SIZE
        this.render({ preserveScroll: true, previousHeight, previousTop })
      } else {
        this.ui.showToast(t('message.historyFailed', { error: error.message }), true)
      }
    } finally {
      this.state.messagesLoadingOlder = false
    }
  }

  async send() {
    const body = this.elements['message-input'].value.trim()
    if (!body || !this.state.currentConversation) return
    const type = this.elements['message-type'].value
    const prepared = this.prepare(type, body)
    if (prepared.error) {
      this.ui.showToast(prepared.error, true)
      return
    }
    const clientMessageId = 'client_' + randomID()
    const now = new Date().toISOString()
    const optimistic = {
      messageId: 'local_' + clientMessageId,
      conversationId: this.state.currentConversation.conversationId,
      groupId: this.state.currentConversation.groupId || '',
      serverSeq: 0,
      senderUserId: this.state.config.actorUserId,
      recipientUserId: getRecipient(this.state.currentConversation, this.state.config.actorUserId),
      clientMessageId,
      type,
      category: type === 'SYSTEM_NOTICE' ? 'NOTIFICATION' : 'NORMAL',
      body: prepared.body,
      content: prepared.content,
      replyToMessageId: prepared.replyToMessageId,
      status: 'SENDING',
      createdAt: now,
      updatedAt: now,
      read: false
    }
    this.state.messages = mergeMessages(this.state.messages, [optimistic])
    const conversation = this.upsertConversation(optimistic)
    void this.db.putConversation(conversation, this.state.config.actorUserId).catch(() => {})
    this.onChange()
    await this.db.putMessage(optimistic).catch(() => {})
    this.elements['message-input'].value = ''
    this.ui.resizeComposer()
    this.render()
    try {
      const payload = {
        conversationId: this.state.currentConversation.conversationId,
        groupId: this.state.currentConversation.groupId || '',
        recipientUserId: optimistic.recipientUserId,
        body: prepared.body,
        content: prepared.content,
        replyToMessageId: prepared.replyToMessageId
      }
      const pending = {
        message: optimistic,
        type,
        payload,
        clientMessageId,
        attempts: 0,
        nextAttemptAt: 0,
        acceptedAt: 0
      }
      this.outbox.set(clientMessageId, pending)
      await this.db.putOutbox(pending, this.state.config.actorUserId).catch(() => {})
      await this.dispatchPendingMessage(pending)
    } catch (error) {
      // The optimistic message and outbox are already durable. A later
      // reconnect or application start will retry the same client id.
      this.ui.showToast(error.message || t('message.savedRetrying'), true)
    }
  }

  async receive(value, { notify = true, markRead = true, source = 'realtime' } = {}) {
    if (!this.acceptMessage(value, { source })) return
    this.markSequenceWatermark([value])
    if (value.clientMessageId) void this.resolvePendingMessage(value.clientMessageId)
    const conversation = this.upsertConversation(value)
    this.onChange()
    void this.db.putConversation(conversation, this.state.config.actorUserId).catch(() => {})
    const message = { ...value, status: value.status || 'SENT' }
    void this.db.putMessage(message).catch(() => {})
    const senderKnown = this.state.friends.some((item) => (item.user || item)?.userId === message.senderUserId)
    if (!senderKnown && message.senderUserId !== this.state.config.actorUserId) {
      await this.onDirectoryChanged?.()
    }
    if (message.conversationId !== this.state.currentConversation?.conversationId) {
      if (!notify) {
        this.onChange()
        return
      }
      this.onChange()
      this.ui.showToast(t('message.newMessage', { user: displayUser(message.senderUserId, this.state) }))
      return
    }
    this.state.messages = mergeMessages(this.state.messages, [message])
    this.render()
    if (markRead && (message.recipientUserId === this.state.config.actorUserId || message.senderUserId !== this.state.config.actorUserId)) {
      void this.markCurrentReadIfIncoming()
    }
  }

  async resolvePendingMessage(clientMessageId) {
    const pending = this.outbox.get(clientMessageId)
    this.outbox.delete(clientMessageId)
    await this.db.deleteOutbox(clientMessageId, this.state.config.actorUserId).catch(() => {})
    if (pending) this.scheduleRetry()
  }

  async accepted(frame) {
    const payload = frame?.payload && typeof frame.payload === 'object' ? frame.payload : frame
    const clientMessageId = frame?.clientMessageId || payload?.clientMessageId
    const pending = this.outbox.get(clientMessageId)
    if (!pending) return
    pending.acceptedAt = Date.now()
    pending.nextAttemptAt = Date.now() + 10000
    await this.db.putOutbox(pending, this.state.config.actorUserId).catch(() => {})
    this.scheduleRetry()
  }

  async rejected(value) {
    const clientMessageId = value?.clientMessageId || value?.payload?.clientMessageId
    if (!clientMessageId) return
    const pending = this.outbox.get(clientMessageId)
    if (!pending) return
    this.outbox.delete(clientMessageId)
    await this.db.deleteOutbox(clientMessageId, this.state.config.actorUserId).catch(() => {})
    const failed = {
      ...pending.message,
      status: 'FAILED',
      failureReason: value?.message || value?.code || 'server_rejected'
    }
    this.state.messages = mergeMessages(this.state.messages, [failed])
    await this.db.putMessage(failed).catch(() => {})
    this.render()
    this.ui.showToast(value?.message || t('message.serverRejected'), true)
  }

  async restoreOutbox() {
    const actorUserId = this.state.config.actorUserId
    if (!actorUserId) return
    const values = await this.db.listOutbox(actorUserId).catch(() => [])
    for (const record of values) {
      if (!record?.clientMessageId || !this.acceptMessage(record.message, { source: 'outbox', allowLocal: true })) {
        await this.db.deleteOutbox(record?.clientMessageId, actorUserId).catch(() => {})
        continue
      }
      const pending = {
        ...record,
        message: { ...record.message, status: 'SENDING' }
      }
      this.outbox.set(record.clientMessageId, pending)
      const conversation = this.upsertConversation(pending.message)
      await this.db.putConversation(conversation, actorUserId).catch(() => {})
      if (this.state.currentConversation?.conversationId === pending.message.conversationId) {
        this.state.messages = mergeMessages(this.state.messages, [pending.message])
      }
    }
    this.onChange()
    this.render()
    this.scheduleRetry()
  }

  async dispatchPendingMessage(pending) {
    if (!pending || !this.outbox.has(pending.clientMessageId) || !this.state.authenticated) return
    const now = Date.now()
    if (Number(pending.nextAttemptAt || 0) > now) return
    let sent = false
    try {
      sent = Boolean(this.client.sendMessage(pending.type, pending.payload, pending.clientMessageId))
    } catch {
      sent = false
    }
    pending.attempts = Number(pending.attempts || 0) + 1
    pending.nextAttemptAt = now + (sent
      ? Math.min(30000, 5000 * (2 ** Math.min(pending.attempts - 1, 3)))
      : 1000)
    pending.message = { ...pending.message, status: sent ? 'SENDING' : 'RETRYING' }
    await this.db.putOutbox(pending, this.state.config.actorUserId).catch(() => {})
    await this.db.putMessage(pending.message).catch(() => {})
    this.state.messages = mergeMessages(this.state.messages, [pending.message])
    this.render()
    this.scheduleRetry()
  }

  async retryPendingMessages() {
    if (!this.state.authenticated) return
    const now = Date.now()
    for (const pending of this.outbox.values()) {
      if (Number(pending.nextAttemptAt || 0) <= now) await this.dispatchPendingMessage(pending)
    }
    this.scheduleRetry()
  }

  scheduleRetry() {
    if (this.retryTimer) clearTimeout(this.retryTimer)
    this.retryTimer = null
    let earliest = Infinity
    for (const pending of this.outbox.values()) earliest = Math.min(earliest, Number(pending.nextAttemptAt || 0))
    if (!Number.isFinite(earliest)) return
    this.retryTimer = setTimeout(() => {
      this.retryTimer = null
      void this.retryPendingMessages()
    }, Math.max(100, earliest - Date.now()))
  }

  async bootstrapConversationSync() {
    this.syncCursor = ''
    try {
      const page = await this.client.listConversationUpdates({ limit: 1 })
      this.syncCursor = page?.nextCursor || ''
    } catch {
      this.syncCursor = ''
    }
  }

  startConversationSync() {
    this.stopConversationSync({ resetCursor: false })
    if (!this.state.authenticated || !this.syncCursor) return
    this.syncTimer = setInterval(() => void this.pollConversationUpdates(), CONVERSATION_SYNC_INTERVAL_MS)
    void this.pollConversationUpdates()
  }

  stopConversationSync({ resetCursor = true, clearOutbox = false } = {}) {
    if (this.syncTimer) clearInterval(this.syncTimer)
    if (this.retryTimer) clearTimeout(this.retryTimer)
    this.syncTimer = null
    this.retryTimer = null
    this.syncInFlight = false
    this.conversationPulls.clear()
    this.pendingConversationPulls.clear()
    if (clearOutbox) this.outbox.clear()
    this.sequenceWatermarks.clear()
    if (resetCursor) this.syncCursor = ''
  }

  async pollConversationUpdates() {
    if (!this.state.authenticated || this.syncInFlight || !this.syncCursor) return
    this.syncInFlight = true
    try {
      for (let pageNumber = 0; pageNumber < 5; pageNumber += 1) {
        const page = await this.client.listConversationUpdates({ cursor: this.syncCursor, limit: 100 })
        this.syncCursor = page?.nextCursor || this.syncCursor
        for (const conversation of page?.items || []) await this.applyConversationUpdate(conversation)
        if (!page?.hasMore) break
      }
      await this.drainPendingConversationPulls()
      await this.pollPeerReadCursor()
    } catch {
      // Keep the cursor. The next interval retries the same idempotent pull.
    } finally {
      this.syncInFlight = false
    }
  }

  async applyConversationUpdate(summary) {
    if (!summary?.conversationId) return
    const current = this.state.conversations.find((item) => item.conversationId === summary.conversationId)
    const knownSeq = Number(current?.lastMessageSeq || 0)
    const targetSeq = Number(summary.lastMessageSeq || 0)
    const summaryTime = Date.parse(summary.updatedAt || summary.lastMessageAt || '') || 0
    const currentTime = Date.parse(current?.updatedAt || current?.lastMessageAt || '') || 0
    const revisionChanged = targetSeq <= knownSeq && summaryTime > currentTime
    const pending = this.pendingConversationPulls.get(summary.conversationId)
    if (pending && targetSeq > pending.targetSeq) pending.targetSeq = targetSeq
    const merged = { ...(current || {}), ...summary }
    this.state.conversations = sortConversations([
      ...this.state.conversations.filter((item) => item.conversationId !== summary.conversationId),
      merged
    ])
    await this.db.putConversation(merged, this.state.config.actorUserId).catch(() => {})
    this.onChange()

    if (targetSeq > knownSeq || pending) {
      await this.pullConversationMessages(summary.conversationId, pending?.afterSeq ?? knownSeq, Math.max(targetSeq, pending?.targetSeq || 0))
    } else if (revisionChanged && targetSeq > 0) {
      await this.pullConversationMessages(summary.conversationId, Math.max(0, targetSeq - 1), targetSeq)
    }

    const latest = this.state.conversations.find((item) => item.conversationId === summary.conversationId)
    const authoritative = { ...(latest || {}), ...summary }
    this.state.conversations = sortConversations([
      ...this.state.conversations.filter((item) => item.conversationId !== summary.conversationId),
      authoritative
    ])
    await this.db.putConversation(authoritative, this.state.config.actorUserId).catch(() => {})
    this.onChange()
  }

  pullConversationMessages(conversationId, afterSeq, targetSeq, source = 'sync') {
    const existing = this.conversationPulls.get(conversationId)
    if (existing) return existing
    const promise = this.pullConversationMessagesLoop(conversationId, afterSeq, targetSeq, source).finally(() => {
      if (this.conversationPulls.get(conversationId) === promise) this.conversationPulls.delete(conversationId)
    })
    this.conversationPulls.set(conversationId, promise)
    return promise
  }

  async pullConversationMessagesLoop(conversationId, afterSeq, targetSeq, source = 'sync') {
    let cursor = Math.max(0, Number(afterSeq || 0))
    const pending = this.pendingConversationPulls.get(conversationId) || { afterSeq: cursor, targetSeq }
    pending.afterSeq = cursor
    pending.targetSeq = Math.max(Number(pending.targetSeq || 0), Number(targetSeq || 0))
    this.pendingConversationPulls.set(conversationId, pending)
    targetSeq = pending.targetSeq
    for (let pageNumber = 0; pageNumber < 5 && cursor < targetSeq; pageNumber += 1) {
      const page = await this.client.getMessages(conversationId, { afterSeq: cursor, limit: 100 })
      const values = page?.items || []
      if (!values.length) break
      for (const value of values) {
        await this.receive(value, { notify: false, markRead: false, source })
        cursor = Math.max(cursor, Number(value.serverSeq || 0))
      }
      const next = Number(page.nextCursor || 0)
      if (next > cursor) cursor = next
      pending.afterSeq = cursor
      targetSeq = Math.max(targetSeq, Number(pending.targetSeq || 0))
      if (!page.nextCursor || cursor >= targetSeq) break
    }
    const finalTargetSeq = Math.max(targetSeq, Number(pending.targetSeq || 0))
    if (cursor >= finalTargetSeq) this.pendingConversationPulls.delete(conversationId)
    else pending.afterSeq = cursor
    if (this.state.currentConversation?.conversationId === conversationId) {
      await this.markCurrentReadIfIncoming()
    }
  }

  async drainPendingConversationPulls() {
    for (const [conversationId, pending] of this.pendingConversationPulls) {
      await this.pullConversationMessages(conversationId, pending.afterSeq, pending.targetSeq)
    }
  }

  async pollPeerReadCursor() {
    const conversation = this.state.currentConversation
    if (!conversation || (!conversation.groupId && conversation.kind !== 'GROUP')) return
    try {
      const cursor = await this.client.getPeerReadCursor(conversation.conversationId)
      const sequence = Number(cursor?.lastReadSeq || 0)
      if (!sequence) return
      let changed = false
      this.state.messages = this.state.messages.map((message) => {
        if (message.senderUserId !== this.state.config.actorUserId || Number(message.serverSeq || 0) > sequence || message.read) return message
        changed = true
        return { ...message, read: true, status: message.deleted ? 'RETRACTED' : 'READ' }
      })
      if (changed) {
        await this.db.putMessages(this.state.messages).catch(() => {})
        this.render()
        this.onChange()
      }
    } catch {
      // Read receipts are eventually consistent and retry on the next poll.
    }
  }

  async markRead() {
    const sequence = Math.max(...this.state.messages.map((item) => item.serverSeq || 0), 0)
    if (!this.state.currentConversation || sequence <= 0) return
    try {
      this.client.markRead(sequence, this.state.currentConversation.conversationId)
      const cursor = {
        conversationId: this.state.currentConversation.conversationId,
        userId: this.state.config.actorUserId,
        lastReadSeq: sequence,
        updatedAt: new Date().toISOString()
      }
      await this.db.putReadCursor(cursor)
      this.state.messages = this.state.messages.map((message) => {
        if (message.serverSeq > sequence) return message
        return message.senderUserId !== this.state.config.actorUserId
          ? { ...message, read: true, status: message.deleted ? 'RETRACTED' : 'READ' }
          : message
      })
      this.clearConversationUnread(this.state.currentConversation.conversationId)
      this.render()
      this.onChange()
    } catch (error) {
      this.ui.showToast(t('message.readFailed', { error: error.message }), true)
    }
  }

  async markCurrentReadIfIncoming() {
    if (!this.state.currentConversation || !this.state.messages.length) return
    const hasIncoming = this.state.messages.some((message) =>
      message.senderUserId && message.senderUserId !== this.state.config.actorUserId && message.serverSeq > 0)
    if (hasIncoming && this.client.connected) await this.markRead()
  }

  async retract(message) {
    if (!window.confirm(t('message.confirmRecall'))) return
    try {
      this.client.retract(message.messageId, 'retract_' + randomID(), message.conversationId)
      const updated = { ...message, status: 'RETRACTED', deleted: true, body: '', content: {} }
      this.state.messages = mergeMessages(this.state.messages, [updated])
      await this.db.putMessage(updated)
      this.render()
    } catch (error) {
      this.ui.showToast(t('message.retractFailed', { error: error.message }), true)
    }
  }

  upsertConversation(message) {
    const current = this.state.conversations.find((item) => item.conversationId === message.conversationId)
    const preview = messagePreview(message)
    if (current) {
      const messageSeq = Number(message.serverSeq || 0)
      if (messageSeq > 0 && Number(current.lastMessageSeq || 0) > messageSeq) return current
      const currentTime = Date.parse(current.lastMessageAt || '') || 0
      const messageTime = Date.parse(message.createdAt || '') || 0
      const summaryChanged = messageSeq > Number(current.lastMessageSeq || 0)
        || messageTime > currentTime
        || (messageSeq === Number(current.lastMessageSeq || 0) && Boolean(message.deleted || message.status === 'RETRACTED') !== Boolean(current.lastMessageDeleted))
      const currentIsOpen = this.state.currentConversation?.conversationId === message.conversationId
      const incoming = message.senderUserId && message.senderUserId !== this.state.config.actorUserId
      const updated = {
        ...current,
        lastMessageSeq: Math.max(current.lastMessageSeq || 0, message.serverSeq || 0),
        lastMessageAt: message.createdAt,
        lastMessagePreview: preview || current.lastMessagePreview,
        lastMessageType: message.type || current.lastMessageType,
        lastMessageDeleted: Boolean(message.deleted || message.status === 'RETRACTED'),
        updatedAt: message.createdAt
      }
      updated.unreadCount = currentIsOpen
        ? 0
        : Math.max(0, Number(current.unreadCount || 0) + (summaryChanged && incoming && !message.deleted ? 1 : 0))
      const values = this.state.conversations.map((item) => item.conversationId === message.conversationId ? updated : item)
      this.state.conversations = summaryChanged ? sortConversations(values) : values
      return updated
    }
    const isGroup = Boolean(message.groupId)
    const participants = [message.senderUserId, message.recipientUserId].filter(Boolean).sort()
    const conversation = {
      conversationId: message.conversationId,
      kind: isGroup ? 'GROUP' : 'DIRECT',
      groupId: message.groupId || '',
      participantKey: participants.join(':'),
      participantA: participants[0] || '',
      participantB: participants[1] || '',
      lastMessageSeq: message.serverSeq || 0,
      lastMessageAt: message.createdAt,
      lastMessagePreview: preview,
      lastMessageType: message.type,
      lastMessageDeleted: Boolean(message.deleted || message.status === 'RETRACTED'),
      createdAt: message.createdAt,
      updatedAt: message.createdAt
    }
    conversation.unreadCount = this.state.currentConversation?.conversationId === message.conversationId || message.senderUserId === this.state.config.actorUserId ? 0 : 1
    this.state.conversations = sortConversations([conversation, ...this.state.conversations])
    return conversation
  }

  clearConversationUnread(conversationId) {
    if (!conversationId) return
    const current = this.state.conversations.find((item) => item.conversationId === conversationId)
    if (!current || Number(current.unreadCount || 0) === 0) return
    const updated = { ...current, unreadCount: 0 }
    this.state.conversations = this.state.conversations.map((item) => item.conversationId === conversationId ? updated : item)
    void this.db.putConversation(updated, this.state.config.actorUserId).catch(() => {})
  }

  bindComposer() {
    this.elements['message-input'].addEventListener('keydown', (event) => {
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault()
        void this.send()
      }
    })
    this.elements['message-input'].addEventListener('input', () => this.ui.resizeComposer())
    this.elements['message-type'].addEventListener('change', () => this.updatePlaceholder())
    this.elements['send-button'].addEventListener('click', () => void this.send())
    this.elements['cancel-reply'].addEventListener('click', () => {
      this.state.replyingTo = null
      this.onChange()
    })
    this.elements['attach-button'].addEventListener('click', () => this.ui.showToast(t('message.attachmentUnavailable')))
    this.elements['message-list'].addEventListener('scroll', () => {
      if (this.elements['message-list'].scrollTop < 90) void this.loadOlderMessages()
    })
    this.bindEmojiPicker()
  }

  bindEmojiPicker() {
    if (this.emojiBound) return
    this.emojiBound = true
    const toolbar = this.elements['message-type'].parentElement
    const composer = toolbar.parentElement
    const button = document.createElement('button')
    button.type = 'button'
    button.className = 'emoji-button'
    button.title = t('message.insertEmoji')
    button.textContent = '😊'
    const picker = document.createElement('div')
    picker.className = 'emoji-picker hidden'
    picker.setAttribute('role', 'dialog')
    for (const value of EMOJI) {
      const item = document.createElement('button')
      item.type = 'button'
      item.className = 'emoji-item'
      item.textContent = value
      item.title = value
      item.addEventListener('click', () => {
        insertAtCaret(this.elements['message-input'], value)
        picker.classList.add('hidden')
        this.elements['message-input'].focus()
      })
      picker.append(item)
    }
    button.addEventListener('click', (event) => {
      event.stopPropagation()
      picker.classList.toggle('hidden')
    })
    picker.addEventListener('click', (event) => event.stopPropagation())
    document.addEventListener('click', () => picker.classList.add('hidden'))
    toolbar.insertBefore(button, toolbar.firstChild)
    composer.append(picker)
  }

  updatePlaceholder() {
    const placeholders = {
      TEXT: t('message.writeText'),
      RICH_TEXT: t('message.writeRichText'),
      IMAGE: t('message.writeImage'),
      VOICE: t('message.writeVoice'),
      VIDEO: t('message.writeVideo'),
      QUOTE: t('message.writeQuote')
    }
    this.elements['message-input'].placeholder = placeholders[this.elements['message-type'].value] || placeholders.TEXT
  }

  prepare(type, body) {
    if (['IMAGE', 'VOICE', 'VIDEO'].includes(type)) {
      if (!/^https?:\/\//i.test(body)) return { error: t('message.mediaUrl') }
      return { body, content: { url: body }, replyToMessageId: '' }
    }
    if (type === 'RICH_TEXT') return { body: '', content: { html: body, text: body }, replyToMessageId: '' }
    if (type === 'QUOTE') {
      if (!this.state.replyingTo) return { error: t('message.selectQuote') }
      return {
        body,
        content: { text: body, quote: { messageId: this.state.replyingTo.messageId, preview: this.state.replyingTo.body || '' } },
        replyToMessageId: this.state.replyingTo.messageId
      }
    }
    return { body, content: { text: body }, replyToMessageId: '' }
  }

  render({ preserveScroll = false, previousHeight = 0, previousTop = 0 } = {}) {
    if (!this.state.currentConversation) return
    if (this.state.loadingMessages && !this.state.messages.length) {
      this.elements['message-list'].textContent = t('message.loading')
      return
    }
    if (!this.state.messages.length) {
      this.elements['message-list'].textContent = t('message.empty')
      return
    }
    const sorted = sortMessages(this.state.messages)
    const fragment = document.createDocumentFragment()
    const separator = document.createElement('div')
    separator.className = 'date-separator'
    separator.textContent = formatDate(sorted[0].createdAt)
    fragment.append(separator)
    for (const message of sorted) fragment.append(this.renderMessage(message))
    this.elements['message-list'].replaceChildren(fragment)
    requestAnimationFrame(() => {
      const list = this.elements['message-list']
      list.scrollTop = preserveScroll ? previousTop + (list.scrollHeight - previousHeight) : list.scrollHeight
    })
  }

  renderMessage(message) {
    const mine = message.senderUserId === this.state.config.actorUserId
    const item = document.createElement('article')
    item.className = 'message' + (mine ? ' mine' : '')
    item.dataset.messageId = message.messageId
    const body = document.createElement('div')
    body.className = 'message-body'
    if (mine) body.style.textAlign = 'right'
    const author = document.createElement('div')
    author.className = 'message-author'
    author.textContent = mine ? this.state.config.displayName || t('message.me') : displayUser(message.senderUserId, this.state)
    const bubble = document.createElement('div')
    bubble.className = 'message-bubble'
    const text = document.createElement('div')
    text.className = 'message-text'
    if (message.status === 'RETRACTED' || message.deleted) {
      text.classList.add('retracted-text')
      text.textContent = t('message.retracted')
    } else {
      text.textContent = message.body
        || message.content?.text
        || message.content?.notification?.body
        || message.content?.notification?.title
        || '[' + (message.type || 'MESSAGE') + ']'
    }
    bubble.append(text)
    const meta = document.createElement('div')
    meta.className = 'message-meta'
    const time = document.createElement('span')
    time.textContent = formatTime(message.createdAt)
    const status = document.createElement('span')
    status.className = 'message-status ' + String(message.status || '').toLowerCase()
    status.textContent = messageStatusLabel(message, mine)
    meta.append(time, status)
    body.append(author, bubble, meta)
    if (message.status !== 'RETRACTED' && !message.deleted) {
      const tools = document.createElement('div')
      tools.className = 'message-tools'
      if (mine && !String(message.messageId).startsWith('local_')) {
        const recall = document.createElement('button')
        recall.textContent = t('message.recall')
        recall.addEventListener('click', () => void this.retract(message))
        tools.append(recall)
      }
      const quote = document.createElement('button')
      quote.textContent = t('message.quote')
      quote.addEventListener('click', () => {
        this.state.replyingTo = message
        this.onChange()
        this.elements['message-input'].focus()
      })
      tools.append(quote)
      body.append(tools)
    }
    item.append(createAvatar(document, mine ? this.state.config.actorUserId : message.senderUserId), body)
    return item
  }
}
