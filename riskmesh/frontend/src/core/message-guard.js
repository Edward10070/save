const MESSAGE_TYPES = new Set([
  'TEXT', 'VOICE', 'IMAGE', 'VIDEO', 'RICH_TEXT', 'QUOTE',
  'SYSTEM_NOTICE', 'FRIEND_REQUEST', 'FRIEND_ACCEPTED', 'SYSTEM_NOTIFICATION'
])
const MESSAGE_STATUSES = new Set(['SENT', 'READ', 'RETRACTED', 'SENDING', 'FAILED', 'RETRYING'])
const MAX_BODY_LENGTH = 65536
const MAX_HTML_LENGTH = 262144
const MAX_MESSAGE_JSON_LENGTH = 1048576

export function validateMessage(value, { allowLocal = false } = {}) {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return { ok: false, reason: 'message_not_object' }
  if (typeof value.conversationId !== 'string' || !value.conversationId.trim()) return { ok: false, reason: 'conversation_missing' }
  if (typeof value.messageId !== 'string' || !value.messageId.trim()) return { ok: false, reason: 'message_id_missing' }
  if (typeof value.senderUserId !== 'string' || !value.senderUserId.trim()) return { ok: false, reason: 'sender_missing' }
  if (!allowLocal && (!Number.isSafeInteger(Number(value.serverSeq)) || Number(value.serverSeq) <= 0)) return { ok: false, reason: 'sequence_invalid' }
  if (allowLocal && (!Number.isSafeInteger(Number(value.serverSeq)) || Number(value.serverSeq) < 0)) return { ok: false, reason: 'local_sequence_invalid' }
  if (typeof value.type !== 'string' || !value.type.trim()) return { ok: false, reason: 'type_missing' }
  if (value.status != null && !MESSAGE_STATUSES.has(String(value.status).toUpperCase())) return { ok: false, reason: 'status_invalid' }
  if (value.body != null && typeof value.body !== 'string') return { ok: false, reason: 'body_invalid' }
  if (value.body && value.body.length > MAX_BODY_LENGTH) return { ok: false, reason: 'body_too_large' }
  if (value.content != null && (typeof value.content !== 'object' || Array.isArray(value.content))) return { ok: false, reason: 'content_invalid' }
  if (value.content?.html && typeof value.content.html === 'string' && value.content.html.length > MAX_HTML_LENGTH) return { ok: false, reason: 'html_too_large' }
  if (value.mentions != null && (!Array.isArray(value.mentions) || value.mentions.length > 100)) return { ok: false, reason: 'mentions_invalid' }
  if (value.createdAt != null && Number.isNaN(Date.parse(value.createdAt))) return { ok: false, reason: 'created_at_invalid' }
  try {
    if (JSON.stringify(value).length > MAX_MESSAGE_JSON_LENGTH) return { ok: false, reason: 'message_too_large' }
  } catch {
    return { ok: false, reason: 'message_not_serializable' }
  }
  return { ok: true, value }
}

export function isSupportedMessageType(type) {
  return MESSAGE_TYPES.has(String(type || '').toUpperCase())
}
