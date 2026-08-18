import { conversationPreview, conversationTitle, createAvatar, formatTime, getRecipient, sortConversations } from '../core/helpers.js'
import { messagePreview } from '../core/message-preview.js'
import { t } from '../core/i18n.js'

const PAGE_SIZE = 50
const ROW_HEIGHT = 60
const OVERSCAN = 8

export class ConversationsModule {
  constructor({ state, elements, client, db, ui, onOpenConversation }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.db = db
    this.ui = ui
    this.onOpenConversation = onOpenConversation
    this.renderFrame = 0
    this.elements['conversation-list']?.addEventListener('scroll', () => this.onScroll())
  }

  async sync(force = false) {
    if (!this.state.authenticated || this.state.conversationsLoading) return
    if (force) this.ui.showToast(t('toast.refreshing'))
    this.state.conversations = []
    this.state.conversationCursor = ''
    this.state.conversationsHasMore = true
    try {
      await this.loadPage()
      this.elements['conversation-list'].scrollTop = 0
      if (!this.state.currentConversation && this.state.conversations.length) {
        await this.onOpenConversation(this.state.conversations[0])
      }
      if (force) this.ui.showToast(t('toast.refreshed'))
    } catch (error) {
      const page = await this.db.listConversations(this.state.config.actorUserId, { limit: PAGE_SIZE }).catch(() => ({ items: [] }))
      this.state.conversations = page.items || []
      this.state.conversationCursor = page.nextCursor || ''
      this.state.conversationsHasMore = false
      this.render()
      if (!this.state.conversations.length) this.ui.showToast(t('toast.offline', { error: error.message }), true)
      else this.ui.showToast(t('toast.cacheMode'))
    }
  }

  async loadPage() {
    if (!this.state.authenticated || this.state.conversationsLoading || !this.state.conversationsHasMore) return
    this.state.conversationsLoading = true
    try {
      const page = await this.client.listConversations({ cursor: this.state.conversationCursor, limit: PAGE_SIZE })
      const known = new Map(this.state.conversations.map((item) => [item.conversationId, item]))
      for (const conversation of page.items || []) {
        known.set(conversation.conversationId, { ...known.get(conversation.conversationId), ...conversation })
        await this.db.putConversation(conversation, this.state.config.actorUserId)
      }
      this.state.conversations = sortConversations([...known.values()])
      this.state.conversationCursor = page.nextCursor || ''
      this.state.conversationsHasMore = Boolean(page.nextCursor)
      void this.hydrateMissingPreviews(page.items || [])
    } finally {
      this.state.conversationsLoading = false
      this.render()
    }
  }

  // Only legacy conversations without server-side summary metadata need this
  // fallback. New conversations do not issue any extra history requests.
  async hydrateMissingPreviews(items) {
    const missing = items.filter((item) => Number(item.lastMessageSeq || 0) > 0 && !item.lastMessagePreview)
    for (let offset = 0; offset < missing.length; offset += 6) {
      const batch = missing.slice(offset, offset + 6)
      const results = await Promise.all(batch.map(async (conversation) => {
        try {
          const page = await this.client.getMessages(conversation.conversationId, { limit: 1 })
          const latest = (page.items || []).reduce((current, value) =>
            !current || Number(value.serverSeq || 0) > Number(current.serverSeq || 0) ? value : current, null)
          return latest ? { conversation, latest } : null
        } catch {
          return null
        }
      }))
      for (const result of results.filter(Boolean)) {
        const current = this.state.conversations.find((item) => item.conversationId === result.conversation.conversationId)
        if (!current) continue
        const updated = {
          ...current,
          lastMessageSeq: Math.max(current.lastMessageSeq || 0, result.latest.serverSeq || 0),
          lastMessageAt: result.latest.createdAt || current.lastMessageAt,
          lastMessagePreview: messagePreview(result.latest),
          lastMessageType: result.latest.type || current.lastMessageType,
          lastMessageDeleted: Boolean(result.latest.deleted || result.latest.status === 'RETRACTED')
        }
        this.state.conversations = sortConversations(this.state.conversations.map((item) =>
          item.conversationId === updated.conversationId ? updated : item))
        await this.db.putConversation(updated, this.state.config.actorUserId).catch(() => {})
      }
      if (results.some(Boolean)) this.render()
    }
  }

  async loadMore() {
    if (this.state.conversationsLoading || !this.state.conversationsHasMore) return
    try {
      await this.loadPage()
    } catch (error) {
      this.state.conversationsHasMore = false
      this.ui.showToast(t('toast.moreLoadFailed', { error: error.message }), true)
    }
  }

  onScroll() {
    const list = this.elements['conversation-list']
    if (!list) return
    if (list.scrollTop + list.clientHeight >= list.scrollHeight - 240) void this.loadMore()
    if (this.renderFrame) return
    this.renderFrame = requestAnimationFrame(() => {
      this.renderFrame = 0
      this.render()
    })
  }

  async create(event) {
    event.preventDefault()
    const recipientUserId = new FormData(this.elements['new-conversation-form']).get('recipientUserId')?.toString().trim()
    if (!recipientUserId) return
    try {
      const conversation = await this.client.getOrCreateConversation(recipientUserId)
      await this.putConversation(conversation)
      this.ui.closeModal(this.elements['new-conversation-modal'])
      this.elements['new-conversation-form'].reset()
      await this.onOpenConversation(conversation)
    } catch (error) {
      this.ui.showToast(t('toast.createConversationFailed', { error: error.message }), true)
    }
  }

  async openUser(user) {
    const conversation = await this.client.getOrCreateConversation(user.userId)
    await this.putConversation(conversation)
    this.ui.closeModal(this.elements['friends-modal'])
    await this.onOpenConversation(conversation)
  }

  async putConversation(conversation) {
    const current = this.state.conversations.find((item) => item.conversationId === conversation.conversationId)
    const merged = { ...current, ...conversation }
    if (current && !conversation.lastMessageAt) merged.lastMessageAt = current.lastMessageAt
    if (current && conversation.unreadCount == null) merged.unreadCount = current.unreadCount || 0
    await this.db.putConversation(merged, this.state.config.actorUserId)
    this.state.conversations = sortConversations([
      merged,
      ...this.state.conversations.filter((item) => item.conversationId !== conversation.conversationId)
    ])
    this.render()
  }

  render() {
    const list = this.elements['conversation-list']
    if (!list) return
    this.state.conversations = sortConversations(this.state.conversations)
    const filtered = this.state.conversations.filter((conversation) => {
      if (!this.state.search) return true
      const recipient = getRecipient(conversation, this.state.config.actorUserId)
      return (conversationTitle(conversation, this.state) + ' ' + (recipient || '') + ' ' + conversation.conversationId).toLowerCase().includes(this.state.search)
    })
    const viewportHeight = list.clientHeight || 480
    const start = Math.max(0, Math.floor(list.scrollTop / ROW_HEIGHT) - OVERSCAN)
    const end = Math.min(filtered.length, start + Math.ceil(viewportHeight / ROW_HEIGHT) + OVERSCAN * 2)
    list.style.paddingTop = `${start * ROW_HEIGHT}px`
    list.style.paddingBottom = `${Math.max(0, filtered.length - end) * ROW_HEIGHT}px`
    list.replaceChildren(...filtered.slice(start, end).map((conversation) => this.renderItem(conversation)))
    this.elements['conversation-count'].textContent = `${this.state.conversations.length} ${t('im.conversations')}`
    this.elements['conversation-empty'].classList.toggle('hidden', Boolean(filtered.length) || this.state.conversationsLoading)
  }

  renderItem(conversation) {
    const button = document.createElement('button')
    button.className = 'conversation-item' + (this.state.currentConversation?.conversationId === conversation.conversationId ? ' active' : '')
    button.addEventListener('click', () => void this.onOpenConversation(conversation))
    const recipient = getRecipient(conversation, this.state.config.actorUserId)
    const title = conversationTitle(conversation, this.state)
    button.append(createAvatar(document, conversation.groupId || recipient, title), this.copy(recipient, conversation))
    return button
  }

  copy(recipient, conversation) {
    const copy = document.createElement('span')
    copy.className = 'conversation-copy'
    const title = document.createElement('span')
    title.className = 'conversation-title'
    const name = document.createElement('span')
    name.className = 'conversation-name'
    name.textContent = conversationTitle(conversation, this.state)
    const time = document.createElement('small')
    time.className = 'conversation-time'
    time.textContent = formatTime(conversation.lastMessageAt || conversation.updatedAt)
    title.append(name, time)
    const unreadCount = Number(conversation.unreadCount || 0)
    if (unreadCount > 0) {
      const unread = document.createElement('b')
      unread.className = 'conversation-unread'
      unread.textContent = unreadCount > 99 ? '99+' : String(unreadCount)
      unread.setAttribute('aria-label', `${unreadCount} ${t('common.message')}`)
      title.append(unread)
    }
    const preview = document.createElement('span')
    preview.className = 'conversation-preview'
    preview.textContent = conversationPreview(conversation)
    copy.append(title, preview)
    return copy
  }
}
