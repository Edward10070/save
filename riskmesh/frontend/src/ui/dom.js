import { applyTranslations } from '../core/i18n.js'

const ELEMENT_IDS = [
  'auth-screen', 'auth-title', 'auth-copy', 'auth-login-mode', 'auth-register-mode', 'auth-form',
  'auth-username', 'auth-display-name-row', 'auth-display-name', 'auth-password', 'auth-error', 'auth-submit',
  'app-topbar', 'app-main', 'nav-im', 'nav-incidents', 'incident-nav-count', 'locale-select', 'auth-locale-select', 'im-page-heading', 'im-shell', 'incident-center',
  'manage-friends', 'logout-button', 'friends-modal', 'close-friends',
  'friend-search-form', 'friend-search-input', 'friend-search-results', 'friends-list',
  'conversation-panel', 'conversation-count', 'conversation-search', 'conversation-list', 'conversation-empty',
	'im-tab-chats', 'im-tab-contacts', 'im-tab-groups', 'conversation-pane-chats', 'contacts-pane', 'contacts-count', 'contacts-search', 'contacts-list', 'groups-pane', 'groups-count', 'groups-search', 'groups-list', 'create-group-button',
  'chat-empty', 'chat-content', 'chat-avatar', 'chat-title', 'chat-subtitle', 'peer-presence', 'message-list',
  'message-type', 'message-input', 'send-button', 'reply-banner', 'connection-status', 'theme-toggle',
  'settings-button', 'settings-modal', 'close-settings', 'cancel-settings', 'logout-button', 'settings-account-name', 'settings-account-id', 'new-conversation',
  'empty-new-conversation', 'empty-start', 'new-conversation-modal', 'new-conversation-form', 'close-new-conversation',
  'cancel-new-conversation', 'refresh-button', 'open-conversations', 'close-conversations', 'mark-read', 'toast',
  'profile-avatar', 'profile-name', 'detail-avatar', 'detail-name', 'detail-id', 'detail-account',
  'detail-presence-dot', 'detail-presence', 'read-count', 'read-progress-bar', 'member-me-avatar', 'member-me',
  'member-peer-avatar', 'member-peer', 'clear-cache', 'attach-button', 'cancel-reply', 'directory-detail', 'directory-detail-eyebrow', 'directory-detail-title', 'directory-detail-content',
  'group-modal', 'close-group-modal', 'cancel-group-modal', 'group-form', 'group-name', 'group-description', 'group-member-options',
  'incident-refresh', 'incident-status-filter', 'incident-active-count', 'incident-p1-count', 'incident-last-synced',
  'incident-list-count', 'incident-loading', 'incident-list', 'incident-list-empty', 'incident-error',
  'incident-detail-empty', 'incident-detail-content', 'incident-detail-title', 'incident-detail-summary',
  'incident-detail-status', 'incident-detail-severity', 'incident-detail-origin', 'incident-detail-class',
  'incident-detail-scope', 'incident-detail-subject', 'incident-detail-impact', 'incident-detail-escalation',
  'incident-detail-ack', 'incident-detail-ack-info', 'incident-detail-signals', 'incident-detail-events'
  , 'group-invite-modal', 'close-group-invite', 'cancel-group-invite', 'group-invite-form', 'group-invite-options'
]

export function cacheElements(documentRef = document) {
  return Object.fromEntries(ELEMENT_IDS.map((id) => [id, documentRef.getElementById(id)]))
}

export function createUI(elements, documentRef = document) {
  let toastTimer
  return {
    openModal(modal) {
      modal.classList.remove('hidden')
      modal.querySelector('input')?.focus()
    },
    closeModal(modal) {
      modal.classList.add('hidden')
    },
    showToast(message, error = false) {
      clearTimeout(toastTimer)
      elements.toast.textContent = message
      elements.toast.classList.toggle('error', error)
      elements.toast.classList.remove('hidden')
      toastTimer = setTimeout(() => elements.toast.classList.add('hidden'), 3200)
    },
    applyTheme(theme) {
      documentRef.documentElement.dataset.theme = theme
      elements['theme-toggle'].textContent = theme === 'dark' ? '☀' : '☾'
    },
    applyLocale() {
      applyTranslations(documentRef)
    },
    resizeComposer() {
      const input = elements['message-input']
      input.style.height = 'auto'
      input.style.height = String(Math.min(input.scrollHeight, 100)) + 'px'
    },
    setAuthError(message) {
      elements['auth-error'].textContent = message
      elements['auth-error'].classList.toggle('hidden', !message)
    }
  }
}
