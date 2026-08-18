import { t } from '../core/i18n.js'

export class SettingsModule {
  constructor({ state, elements, db, ui, onChanged, onLogout }) {
    this.state = state
    this.elements = elements
    this.db = db
    this.ui = ui
    this.onChanged = onChanged
    this.onLogout = onLogout
  }

  bind() {
    this.elements['settings-button'].addEventListener('click', () => this.open())
    this.elements['close-settings'].addEventListener('click', () => this.ui.closeModal(this.elements['settings-modal']))
    this.elements['cancel-settings'].addEventListener('click', () => this.ui.closeModal(this.elements['settings-modal']))
    this.elements['settings-modal'].addEventListener('click', (event) => {
      if (event.target === this.elements['settings-modal']) this.ui.closeModal(this.elements['settings-modal'])
    })
    this.elements['logout-button'].addEventListener('click', () => void this.onLogout())
    this.elements['clear-cache'].addEventListener('click', () => void this.clearCache())
  }

  open() {
    this.elements['settings-account-name'].textContent = this.state.config.displayName || this.state.config.actorUserId
    this.elements['settings-account-id'].textContent = this.state.config.actorUserId
    this.ui.openModal(this.elements['settings-modal'])
  }

  async clearCache() {
    if (!window.confirm(t('account.clearConfirm'))) return
    await this.db.clearCache()
    this.state.conversations = []
    this.state.messages = []
    this.state.currentConversation = null
    this.onChanged()
    this.ui.showToast(t('account.cacheCleared'))
  }
}
