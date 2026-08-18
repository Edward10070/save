import { IMClient } from './api.js'
import * as db from './db.js'
import { DEFAULT_CONFIG, mergeConfig } from './core/config.js'
import { createState, resetSessionState } from './core/state.js'
import { applyTranslations, getLocale, setLocale } from './core/i18n.js'
import { cacheElements, createUI } from './ui/dom.js'
import { renderChat, renderConnection, renderDetail, renderIncidentCenter, renderProfile, renderReply } from './ui/render.js'
import { AuthModule } from './modules/auth.js'
import { FriendsModule } from './modules/friends.js'
import { ConversationsModule } from './modules/conversations.js'
import { MessagesModule } from './modules/messages.js'
import { SettingsModule } from './modules/settings.js'
import { GroupsModule } from './modules/groups.js'
import { IncidentsModule } from './modules/incidents.js'

let state
let elements
let ui
let client
let auth
let friends
let conversations
let messages
let settings
let groups
let incidents

document.addEventListener('DOMContentLoaded', () => void boot())

async function boot() {
  elements = cacheElements()
  ui = createUI(elements)
  state = createState({ ...DEFAULT_CONFIG, locale: getLocale() })
  ui.applyTheme(state.theme)
  ui.applyLocale()

  const localConfig = await db.loadSettings().catch(() => null)
  state.config = mergeConfig(localConfig)
  client = new IMClient(state.config)

  messages = new MessagesModule({
    state,
    elements,
    client,
    db,
    ui,
    onChange: renderAll,
    onDirectoryChanged: () => friends?.sync()
  })
  conversations = new ConversationsModule({
    state,
    elements,
    client,
    db,
    ui,
    onOpenConversation: (conversation) => {
      setSidebarTab('chats')
      state.directorySelection = null
      return messages.open(conversation)
    }
  })
  friends = new FriendsModule({
    state,
    elements,
    client,
    db,
    ui,
    onOpenConversation: (user) => {
      setSidebarTab('chats')
      state.directorySelection = null
      return conversations.openUser(user)
    }
  })
  groups = new GroupsModule({
    state,
    elements,
    client,
    ui,
    onOpenConversation: (conversation) => {
      setSidebarTab('chats')
      state.directorySelection = null
      return messages.open(conversation)
    }
  })
  incidents = new IncidentsModule({
    state,
    elements,
    client,
    ui,
    onChange: renderAll
  })
  auth = new AuthModule({
    state,
    elements,
    client,
    db,
    ui,
    onAuthenticated: async () => {
      renderAll()
      incidents.startPolling()
      await incidents.sync({ silent: true })
      await messages.bootstrapConversationSync()
      await friends.sync()
      await groups.sync()
      await conversations.sync()
      await messages.restoreOutbox()
      messages.startConversationSync()
    },
    onLoggedOut: () => {
      messages.stopConversationSync({ clearOutbox: true })
      incidents.reset()
      resetSessionState(state)
      renderAll()
    }
  })
  settings = new SettingsModule({
    state,
    elements,
    db,
    ui,
    onChanged: () => {
      renderAll()
      void conversations.sync(true)
    },
    onLogout: () => auth.logout()
  })

  bindEvents()
  messages.bindClientEvents()
  messages.bindComposer()
  auth.bind()
  settings.bind()
  incidents.bind()
  renderAll()
  await auth.restore()
}

function bindEvents() {
  elements['nav-im'].addEventListener('click', () => setAppTab('im'))
  elements['nav-incidents'].addEventListener('click', () => setAppTab('incidents'))
  elements['theme-toggle'].addEventListener('click', () => {
    state.theme = state.theme === 'dark' ? 'light' : 'dark'
    localStorage.setItem('riskmesh-theme', state.theme)
    ui.applyTheme(state.theme)
  })
  for (const localeSelector of ['locale-select', 'auth-locale-select']) {
    elements[localeSelector]?.addEventListener('change', (event) => {
      state.locale = setLocale(event.target.value)
      applyTranslations()
      auth?.setMode(state.authMode)
      friends?.render()
      groups?.render()
      messages?.updatePlaceholder()
      renderAll()
    })
  }
  elements['manage-friends'].addEventListener('click', () => {
    friends.render()
    ui.openModal(elements['friends-modal'])
  })
  elements['close-friends'].addEventListener('click', () => ui.closeModal(elements['friends-modal']))
  elements['friends-modal'].addEventListener('click', (event) => {
    if (event.target === elements['friends-modal']) ui.closeModal(elements['friends-modal'])
  })
  elements['friend-search-form'].addEventListener('submit', (event) => void friends.search(event))
  elements['new-conversation'].addEventListener('click', () => ui.openModal(elements['new-conversation-modal']))
  elements['empty-new-conversation'].addEventListener('click', () => ui.openModal(elements['new-conversation-modal']))
  elements['empty-start'].addEventListener('click', () => ui.openModal(elements['new-conversation-modal']))
  elements['close-new-conversation'].addEventListener('click', () => ui.closeModal(elements['new-conversation-modal']))
  elements['cancel-new-conversation'].addEventListener('click', () => ui.closeModal(elements['new-conversation-modal']))
  elements['new-conversation-modal'].addEventListener('click', (event) => {
    if (event.target === elements['new-conversation-modal']) ui.closeModal(elements['new-conversation-modal'])
  })
  elements['new-conversation-form'].addEventListener('submit', (event) => void conversations.create(event))
  elements['refresh-button'].addEventListener('click', () => void conversations.sync(true))
  elements['conversation-search'].addEventListener('input', (event) => {
    state.search = event.target.value.trim().toLowerCase()
    conversations.render()
  })
  elements['open-conversations'].addEventListener('click', () => elements['conversation-panel'].classList.add('open'))
  elements['close-conversations'].addEventListener('click', () => elements['conversation-panel'].classList.remove('open'))
  for (const tab of ['chats', 'contacts', 'groups']) {
    elements[`im-tab-${tab}`].addEventListener('click', () => setSidebarTab(tab))
  }
  elements['contacts-search'].addEventListener('input', () => friends.renderContacts())
  elements['contacts-list'].addEventListener('scroll', () => friends.onContactsScroll())
  elements['groups-search'].addEventListener('input', () => groups.render())
  elements['create-group-button'].addEventListener('click', () => {
    groups.prepareCreateModal()
    ui.openModal(elements['group-modal'])
  })
  elements['close-group-modal'].addEventListener('click', () => ui.closeModal(elements['group-modal']))
  elements['cancel-group-modal'].addEventListener('click', () => ui.closeModal(elements['group-modal']))
  elements['group-modal'].addEventListener('click', (event) => {
    if (event.target === elements['group-modal']) ui.closeModal(elements['group-modal'])
  })
  elements['group-form'].addEventListener('submit', (event) => void groups.create(event))
  elements['close-group-invite'].addEventListener('click', () => ui.closeModal(elements['group-invite-modal']))
  elements['cancel-group-invite'].addEventListener('click', () => ui.closeModal(elements['group-invite-modal']))
  elements['group-invite-modal'].addEventListener('click', (event) => {
    if (event.target === elements['group-invite-modal']) ui.closeModal(elements['group-invite-modal'])
  })
  elements['group-invite-form'].addEventListener('submit', (event) => void groups.invite(event))
}

function setAppTab(tab) {
  if (!state || !elements) return
  state.appTab = tab === 'incidents' ? 'incidents' : 'im'
  const incidentsVisible = state.appTab === 'incidents'
  elements['nav-im'].classList.toggle('active', !incidentsVisible)
  elements['nav-im'].classList.toggle('muted', incidentsVisible)
  elements['nav-incidents'].classList.toggle('active', incidentsVisible)
  elements['nav-incidents'].classList.toggle('muted', !incidentsVisible)
  elements['im-page-heading'].classList.toggle('hidden', incidentsVisible)
  elements['im-shell'].classList.toggle('hidden', incidentsVisible)
  elements['incident-center'].classList.toggle('hidden', !incidentsVisible)
  if (incidentsVisible) incidents?.render()
}

function setSidebarTab(tab) {
  if (!state || !elements) return
  state.imTab = tab
  for (const name of ['chats', 'contacts', 'groups']) {
    elements[`im-tab-${name}`].classList.toggle('active', tab === name)
  }
  elements['conversation-pane-chats'].classList.toggle('hidden', tab !== 'chats')
  elements['contacts-pane'].classList.toggle('hidden', tab !== 'contacts')
  elements['groups-pane'].classList.toggle('hidden', tab !== 'groups')
  if (tab === 'contacts') friends?.renderContacts()
  if (tab === 'groups') groups?.render()
}

function renderAll(errorState = '') {
  if (!elements) return
  conversations?.render()
  setAppTab(state?.appTab || 'im')
  setSidebarTab(state?.imTab || 'chats')
  friends?.renderDirectoryDetail()
  groups?.renderDetail()
  if (!state.directorySelection) elements['directory-detail']?.classList.add('hidden')
  renderChat(state, elements, state.connected)
  messages?.render()
  renderProfile(state, elements)
  renderConnection(state, elements, errorState)
  renderDetail(state, elements)
  renderReply(state, elements)
  renderIncidentCenter(state, elements)
}
