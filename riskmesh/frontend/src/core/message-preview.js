import { t } from './i18n.js'

export const MAX_CONVERSATION_PREVIEW_LENGTH = 16

const TYPE_KEYS = {
  IMAGE: 'im.image', VOICE: 'im.voice', VIDEO: 'im.video', QUOTE: 'im.quote', SYSTEM_NOTICE: 'message.type.SYSTEM_NOTICE',
  FRIEND_REQUEST: 'message.type.FRIEND_REQUEST', FRIEND_ACCEPTED: 'message.type.FRIEND_ACCEPTED', SYSTEM_NOTIFICATION: 'message.type.SYSTEM_NOTIFICATION'
}

export function compactPreview(value, maxLength = MAX_CONVERSATION_PREVIEW_LENGTH) {
  let text = String(value || '')
    .replace(/<[^>]*>/g, ' ')
    .replace(/\s+/gu, ' ')
    .trim()
  const characters = Array.from(text)
  if (characters.length > maxLength) text = characters.slice(0, maxLength).join('') + '…'
  return text
}

export function messagePreview(message) {
  if (message?.lastMessageDeleted || message?.deleted || message?.status === 'RETRACTED') return t('message.previewRetracted')
  const type = String(message?.type || message?.lastMessageType || '').toUpperCase()
  const content = message?.content || {}
  const value = message?.body || content.text || content.notification?.body || content.quote?.preview || content.html
  return compactPreview(value || `[${t(TYPE_KEYS[type] || 'message.type.MESSAGE')}]`)
}

export function conversationPreview(conversation) {
  if (conversation?.lastMessageDeleted) return t('message.previewRetracted')
  const type = String(conversation?.lastMessageType || '').toUpperCase()
  return compactPreview(conversation?.lastMessagePreview) || (TYPE_KEYS[type] ? `[${t(TYPE_KEYS[type])}]` : t('common.noLatestMessage'))
}
