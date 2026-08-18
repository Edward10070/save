import { t } from '../core/i18n.js'

export class AuthModule {
  constructor({ state, elements, client, db, ui, onAuthenticated, onLoggedOut }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.db = db
    this.ui = ui
    this.onAuthenticated = onAuthenticated
    this.onLoggedOut = onLoggedOut
  }

  bind() {
    this.elements['auth-login-mode'].addEventListener('click', () => this.setMode('login'))
    this.elements['auth-register-mode'].addEventListener('click', () => this.setMode('register'))
    this.elements['auth-form'].addEventListener('submit', (event) => void this.submit(event))
  }

  async restore() {
    if (!this.state.config.accessToken) {
      this.showAuth()
      return
    }
    try {
      const user = await this.client.me()
      await this.activate(user, false)
    } catch {
      this.state.config.accessToken = ''
      await this.db.saveSettings(this.state.config).catch(() => null)
      this.showAuth()
    }
  }

  setMode(mode) {
    this.state.authMode = mode
    const registering = mode === 'register'
    this.elements['auth-login-mode'].classList.toggle('active', !registering)
    this.elements['auth-register-mode'].classList.toggle('active', registering)
    this.elements['auth-title'].textContent = registering ? t('auth.registerTitle') : t('auth.loginTitle')
    this.elements['auth-copy'].textContent = registering
      ? t('auth.registerCopy')
      : t('auth.loginCopy')
    this.elements['auth-display-name-row'].classList.toggle('hidden', !registering)
    this.elements['auth-password'].autocomplete = registering ? 'new-password' : 'current-password'
    this.elements['auth-submit'].textContent = registering ? t('auth.register') : t('auth.login')
    this.ui.setAuthError('')
  }

  async submit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(this.elements['auth-form']).entries())
    const registering = this.state.authMode === 'register'
    this.elements['auth-submit'].disabled = true
    this.ui.setAuthError('')
    try {
      const result = registering
        ? await this.client.register({ username: form.username, password: form.password, displayName: form.displayName })
        : await this.client.login({ username: form.username, password: form.password })
      await this.activate(result, true)
    } catch (error) {
      this.ui.setAuthError(error.message || t('auth.error'))
    } finally {
      this.elements['auth-submit'].disabled = false
    }
  }

  async activate(result, persist) {
    const user = result?.user || result
    if (!user?.userId) throw new Error(t('auth.missingIdentity'))
    this.state.config = {
      ...this.state.config,
      actorUserId: user.userId,
      username: user.username || this.state.config.username || '',
      displayName: user.displayName || user.username,
      accessToken: result?.accessToken || this.state.config.accessToken || ''
    }
    this.client.configure(this.state.config)
    // Local cache persistence must never block a successful server login.
    // The next launch can still restore the session from the access token
    // returned by the current login response.
    if (persist) await this.db.saveSettings(this.state.config).catch(() => null)
    this.state.authenticated = true
    this.showApp()
    try {
      this.client.connect()
    } catch (error) {
      this.ui.showToast(error.message || t('auth.connectionFailed'), true)
    }
    try {
      await this.onAuthenticated()
    } catch (error) {
      // Authentication succeeded. A failed optional initialization should
      // leave the main shell usable; individual modules retry on demand.
      this.ui.showToast(error.message || t('auth.initFailed'), true)
    }
  }

  async logout() {
    this.client.disconnect()
    this.state.config.accessToken = ''
    await this.db.saveSettings(this.state.config).catch(() => null)
    this.state.authenticated = false
    this.onLoggedOut()
    this.showAuth()
  }

  showAuth() {
    this.elements['auth-screen'].classList.remove('hidden')
    this.elements['app-topbar'].classList.add('hidden')
    this.elements['app-main'].classList.add('hidden')
    this.setMode(this.state.authMode)
  }

  showApp() {
    this.elements['auth-screen'].classList.add('hidden')
    this.elements['app-topbar'].classList.remove('hidden')
    this.elements['app-main'].classList.remove('hidden')
  }
}
