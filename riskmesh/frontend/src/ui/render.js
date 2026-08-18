import { conversationTitle, displayUser, getRecipient, isGroupConversation, replaceAvatar } from '../core/helpers.js'
import { localeDate, t } from '../core/i18n.js'

const ONLINE = () => t('connection.online')
const OFFLINE = () => t('connection.offline')

export function renderChat(state, elements) {
  const hasConversation = Boolean(state.currentConversation)
  elements['chat-empty'].classList.toggle('hidden', hasConversation)
  elements['chat-content'].classList.toggle('hidden', !hasConversation)
  if (!hasConversation) return
  if (isGroupConversation(state.currentConversation)) {
    const group = state.currentConversation
    elements['chat-title'].textContent = conversationTitle(group, state)
    elements['chat-subtitle'].textContent = `${group.memberCount || 0} ${t('im.participants')} · ${t('im.groupChat')}`
    replaceAvatar(elements['chat-avatar'], group.groupId, group.groupName)
    const presence = elements['peer-presence']
    presence.classList.remove('online', 'offline')
    presence.lastChild.textContent = t('common.group')
    return
  }
  const recipient = getRecipient(state.currentConversation, state.config.actorUserId)
  const peerOnline = state.presence[recipient] === true
  elements['chat-title'].textContent = displayUser(recipient, state)
  elements['chat-subtitle'].textContent = `${t('auth.username')} ${recipient} · ${t('im.directChat')}`
  replaceAvatar(elements['chat-avatar'], recipient, displayUser(recipient, state))
  const presence = elements['peer-presence']
  presence.classList.toggle('online', peerOnline)
  presence.classList.toggle('offline', !peerOnline)
  presence.lastChild.textContent = peerOnline ? ONLINE() : OFFLINE()
}

export function renderProfile(state, elements) {
  const name = state.config.displayName || displayUser(state.config.actorUserId, state)
  elements['profile-name'].textContent = name
  replaceAvatar(elements['profile-avatar'], state.config.actorUserId, name)
  replaceAvatar(elements['member-me-avatar'], state.config.actorUserId, name)
  elements['member-me'].textContent = name
}

export function renderConnection(state, elements, errorState = '') {
  const status = elements['connection-status']
  status.classList.toggle('online', state.connected)
  status.classList.toggle('offline', !state.connected && !errorState)
  status.classList.toggle('error', errorState === 'error')
  status.querySelector('span:last-child').textContent = state.connected
    ? t('connection.online')
    : errorState === 'error' ? t('connection.error') : t('connection.offline')
}

export function renderDetail(state, elements) {
  const conversation = state.currentConversation
  if (!conversation) {
    elements['detail-name'].textContent = '\u2014'
    elements['detail-id'].textContent = t('im.waitConversation')
    elements['detail-presence'].textContent = OFFLINE()
    elements['detail-presence-dot'].classList.remove('online')
    return
  }
  if (isGroupConversation(conversation)) {
    elements['detail-name'].textContent = conversation.groupName || conversation.groupId || t('common.group')
    elements['detail-id'].textContent = conversation.groupId || conversation.conversationId
    elements['detail-presence'].textContent = `${conversation.memberCount || 0} ${t('im.participants')}`
    elements['detail-presence-dot'].classList.remove('online')
    replaceAvatar(elements['detail-avatar'], conversation.groupId, conversation.groupName)
    elements['member-peer'].textContent = `${conversation.memberCount || 0} ${t('im.participants')}`
    replaceAvatar(elements['member-peer-avatar'], conversation.groupId, conversation.groupName)
    const readable = state.messages.filter((message) => message.status === 'READ' || message.read).length
    elements['read-count'].textContent = readable
    elements['read-progress-bar'].style.width = state.messages.length ? String(Math.round(readable / state.messages.length * 100)) + '%' : '0%'
    return
  }
  const peer = getRecipient(conversation, state.config.actorUserId)
  const peerOnline = state.presence[peer] === true
  elements['detail-name'].textContent = displayUser(peer, state)
  elements['detail-id'].textContent = peer
  elements['member-peer'].textContent = displayUser(peer, state)
  replaceAvatar(elements['detail-avatar'], peer, displayUser(peer, state))
  replaceAvatar(elements['member-peer-avatar'], peer, displayUser(peer, state))
  elements['detail-presence'].textContent = peerOnline ? ONLINE() : OFFLINE()
  elements['detail-presence-dot'].classList.toggle('online', peerOnline)
  const readable = state.messages.filter((message) => message.status === 'READ' || message.read).length
  elements['read-count'].textContent = readable
  elements['read-progress-bar'].style.width = state.messages.length ? String(Math.round(readable / state.messages.length * 100)) + '%' : '0%'
}

export function renderReply(state, elements) {
  const value = state.replyingTo
  elements['reply-banner'].classList.toggle('hidden', !value)
  if (value) elements['reply-banner'].firstElementChild.textContent = `${t('im.quoteMessage')}: ${value.body || t('common.message')}`
}

const INCIDENT_STATUS_KEYS = {
  DETECTED: 'incident.detected', TRIGGERED: 'incident.triggered', ACKNOWLEDGED: 'incident.acknowledged', INVESTIGATING: 'incident.investigating',
  MITIGATING: 'incident.mitigating', MONITORING: 'incident.monitoring', RESOLVED: 'incident.resolved', CLOSED: 'incident.closed', SUPPRESSED: 'incident.suppressed', CANCELLED: 'incident.cancelled'
}

const INCIDENT_SEVERITY_KEYS = {
  INFO: 'incident.info', P3: 'incident.p3', P2: 'incident.p2', P1: 'incident.p1'
}

const TERMINAL_INCIDENT_STATUSES = new Set(['RESOLVED', 'CLOSED', 'CANCELLED', 'SUPPRESSED'])

export function isActiveIncident(incident) {
  return Boolean(incident) && !TERMINAL_INCIDENT_STATUSES.has(String(incident.status || '').toUpperCase())
}

export function incidentStatusLabel(status) {
  const normalized = String(status || '').toUpperCase()
  return t(INCIDENT_STATUS_KEYS[normalized] || 'incident.unknown')
}

export function incidentSeverityLabel(severity) {
  const normalized = String(severity || '').toUpperCase()
  return t(INCIDENT_SEVERITY_KEYS[normalized] || 'incident.unknown')
}

function incidentDate(value) {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return localeDate(date, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function incidentValue(value, fallback = '—') {
  if (value === undefined || value === null || value === '') return fallback
  if (Array.isArray(value)) return value.length ? value.join(', ') : fallback
  return String(value)
}

function clearElement(element) {
  while (element?.firstChild) element.removeChild(element.firstChild)
}

function addText(documentRef, parent, tag, className, value) {
  const node = documentRef.createElement(tag)
  if (className) node.className = className
  node.textContent = incidentValue(value)
  parent.appendChild(node)
  return node
}

function incidentScope(incident) {
  const scope = incident.scope || {}
  const parts = []
  for (const [values, key] of [[scope.venues, 'incident.venue'], [scope.instruments, 'incident.instrument'], [scope.portfolioIds, 'incident.portfolio'], [scope.services, 'incident.service']]) {
    for (const value of values || []) parts.push(`${t(key)}: ${value}`)
  }
  if (incident.scopeId) parts.push(incident.scopeId)
  return parts.length ? parts.join(' · ') : incident.scopeType || t('incident.system')
}

function incidentImpact(incident) {
  const parts = []
  if (incident.impactScore !== undefined && incident.impactScore !== null) parts.push(t('incident.score', { value: incident.impactScore }))
  if (incident.impact?.netExposureUsd !== undefined) parts.push(t('incident.exposure', { value: incident.impact.netExposureUsd }))
  if (incident.impact?.marginUtilization !== undefined) parts.push(t('incident.margin', { value: incident.impact.marginUtilization }))
  return parts.join(' · ') || t('incident.noImpact')
}

export function renderIncidentCenter(state, elements) {
  const items = Array.isArray(state.incidents) ? state.incidents : []
  const activeItems = items.filter(isActiveIncident)
  const p1Items = activeItems.filter((item) => String(item.severity || '').toUpperCase() === 'P1')
  const selected = items.find((item) => item.incidentId === state.incidentSelection) || null
  const documentRef = elements['incident-list']?.ownerDocument || document

  elements['incident-active-count'].textContent = String(activeItems.length)
  elements['incident-p1-count'].textContent = String(p1Items.length)
  elements['incident-nav-count'].textContent = String(activeItems.length)
  elements['incident-nav-count'].classList.toggle('hidden', activeItems.length === 0)
  elements['incident-list-count'].textContent = `${items.length} ${t('incident.incidents')}`
  elements['incident-last-synced'].textContent = state.incidentLastSyncedAt ? t('incident.updated', { time: incidentDate(state.incidentLastSyncedAt) }) : t('incident.notSynced')
  elements['incident-loading'].classList.toggle('hidden', !state.incidentsLoading)
  elements['incident-error'].classList.toggle('hidden', !state.incidentsError)
  elements['incident-error'].textContent = state.incidentsError || ''
  elements['incident-list-empty'].classList.toggle('hidden', state.incidentsLoading || items.length > 0)

  clearElement(elements['incident-list'])
  for (const incident of items) {
    const item = documentRef.createElement('button')
    item.type = 'button'
    item.className = `incident-list-item${selected?.incidentId === incident.incidentId ? ' active' : ''}`
    item.dataset.incidentId = incident.incidentId || ''
    const top = documentRef.createElement('span')
    top.className = 'incident-list-top'
    addText(documentRef, top, 'span', `incident-severity severity-${String(incident.severity || '').toLowerCase()}`, incidentSeverityLabel(incident.severity))
    addText(documentRef, top, 'time', 'incident-list-time', incidentDate(incident.updatedAt || incident.createdAt))
    item.appendChild(top)
    addText(documentRef, item, 'strong', 'incident-list-title', incident.title || incident.summary || incident.type)
    addText(documentRef, item, 'span', 'incident-list-summary', incident.summary || incident.description || incident.type)
    const meta = documentRef.createElement('span')
    meta.className = 'incident-list-meta'
    addText(documentRef, meta, 'span', 'incident-status-text', incidentStatusLabel(incident.status))
    addText(documentRef, meta, 'span', '', incidentScope(incident))
    item.appendChild(meta)
    elements['incident-list'].appendChild(item)
  }

  const hasSelected = Boolean(selected)
  elements['incident-detail-empty'].classList.toggle('hidden', hasSelected)
  elements['incident-detail-content'].classList.toggle('hidden', !hasSelected)
  if (!hasSelected) {
    elements['incident-detail-ack'].disabled = true
    elements['incident-detail-ack'].textContent = t('incident.acknowledge')
    return
  }

  elements['incident-detail-title'].textContent = selected.title || selected.summary || selected.type || selected.incidentId
  elements['incident-detail-summary'].textContent = selected.summary || selected.description || t('incident.noImpact')
  elements['incident-detail-status'].textContent = incidentStatusLabel(selected.status)
  elements['incident-detail-status'].className = `badge incident-status status-${String(selected.status || '').toLowerCase()}`
  elements['incident-detail-severity'].textContent = incidentSeverityLabel(selected.severity)
  elements['incident-detail-severity'].className = `badge incident-severity severity-${String(selected.severity || '').toLowerCase()}`
  elements['incident-detail-origin'].textContent = incidentValue(selected.origin)
  elements['incident-detail-class'].textContent = incidentValue(selected.incidentClassDerived)
  elements['incident-detail-scope'].textContent = incidentScope(selected)
  elements['incident-detail-subject'].textContent = incidentValue(selected.subjectUserId, t('incident.notUserSpecific'))
  elements['incident-detail-impact'].textContent = incidentImpact(selected)
  elements['incident-detail-escalation'].textContent = incidentValue(selected.currentEscalationStage, t('incident.notStarted'))
  elements['incident-detail-signals'].textContent = incidentValue(selected.relatedSignalIds, t('incident.none'))
  elements['incident-detail-events'].textContent = incidentValue(selected.relatedEventIds, t('incident.none'))
  const responder = (selected.responders || []).find((value) => value.userId === state.config.actorUserId) || selected.responders?.[0]
  const acknowledgedAt = selected.acknowledgedAt || responder?.ackAt
  elements['incident-detail-ack-info'].textContent = acknowledgedAt
    ? t('incident.ackBy', { user: selected.acknowledgedBy || responder?.userId || t('common.member'), time: incidentDate(acknowledgedAt) })
    : t('incident.notAcknowledged')
  const acknowledged = (selected.responders || []).some((value) => value.userId === state.config.actorUserId)
    || Boolean(selected.acknowledgedBy === state.config.actorUserId)
  const closed = TERMINAL_INCIDENT_STATUSES.has(String(selected.status || '').toUpperCase())
  elements['incident-detail-ack'].disabled = acknowledged || closed
  elements['incident-detail-ack'].textContent = acknowledged ? t('incident.acknowledgedButton') : closed ? t('incident.closed') : t('incident.acknowledge')
}
