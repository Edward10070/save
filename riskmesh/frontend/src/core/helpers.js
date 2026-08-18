export function mergeMessages(existing, incoming) {
  const values = [...existing]
  for (const item of incoming || []) {
    const index = values.findIndex((value) => value.messageId === item.messageId || (item.clientMessageId && value.clientMessageId === item.clientMessageId))
    if (index >= 0) values[index] = { ...values[index], ...item }
    else values.push(item)
  }
  return values
}

export function sortMessages(messages) {
  return [...(messages || [])].sort((a, b) => {
    const aTime = Date.parse(a.createdAt || '') || 0
    const bTime = Date.parse(b.createdAt || '') || 0
    if (aTime !== bTime) return aTime - bTime
    return (a.serverSeq || 0) - (b.serverSeq || 0)
  })
}

export function getRecipient(conversation, actorUserId) {
	if (conversation?.kind === 'GROUP' || conversation?.groupId) return ''
  return conversation?.participantA === actorUserId ? conversation.participantB : conversation?.participantA
}

export function isGroupConversation(conversation) {
  return conversation?.kind === 'GROUP' || Boolean(conversation?.groupId)
}

export function conversationTitle(conversation, state) {
  if (isGroupConversation(conversation)) return conversation.groupName || conversation.groupId || t('common.group')
  return displayUser(getRecipient(conversation, state.config.actorUserId), state)
}

export function conversationLastMessageTime(conversation) {
  const value = Date.parse(conversation?.lastMessageAt || '')
  return Number.isFinite(value) ? value : 0
}

export function sortConversations(conversations) {
  return [...(conversations || [])].sort((left, right) => {
    const timeDifference = conversationLastMessageTime(right) - conversationLastMessageTime(left)
    if (timeDifference !== 0) return timeDifference
    const leftCreated = Date.parse(left?.createdAt || left?.updatedAt || '') || 0
    const rightCreated = Date.parse(right?.createdAt || right?.updatedAt || '') || 0
    if (rightCreated !== leftCreated) return rightCreated - leftCreated
    return String(right?.conversationId || '').localeCompare(String(left?.conversationId || ''))
  })
}

export { conversationPreview } from './message-preview.js'

export function displayUser(value, state) {
  if (!value) return t('common.unknownContact')
  if (value === state.config.actorUserId) return state.config.displayName || t('message.me')
  const friend = state.friends.map((item) => item.user || item).find((item) => item?.userId === value)
  return friend?.displayName || friend?.username || value
}

export function createAvatar(documentRef, value, label = '') {
  const avatar = documentRef.createElement('span')
  avatar.className = 'avatar'
  replaceAvatar(avatar, value, label)
  return avatar
}

export function replaceAvatar(element, value, label = '') {
  const text = label || value || 'U'
  element.textContent = text.replace(/[^a-zA-Z0-9\u4e00-\u9fff]/g, '').slice(-2).toUpperCase() || 'U'
}

export function messageStatusLabel(message, mine) {
  if (message.status === 'RETRYING') return t('message.status.retrying')
  if (message.status === 'RETRACTED' || message.deleted) return t('message.status.retracted')
  if (message.status === 'FAILED') return t('message.status.failed')
  if (message.status === 'SENDING') return t('message.status.sending')
  if (message.status === 'READ' || message.read) return t('message.status.read')
  return mine ? t('message.status.sent') : t('message.status.received')
}

export function formatTime(value) {
  if (!value) return ''
  return localeDate(value, { hour: '2-digit', minute: '2-digit' })
}

export function formatDate(value) {
  if (!value) return t('common.message')
  return localeDate(value, { month: 'long', day: 'numeric' })
}

export function randomID() {
  return globalThis.crypto?.randomUUID?.() || Date.now() + '_' + Math.random().toString(16).slice(2)
}
import { localeDate, t } from './i18n.js'
