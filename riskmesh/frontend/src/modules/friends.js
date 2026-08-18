import { createAvatar } from '../core/helpers.js'
import { t } from '../core/i18n.js'

export class FriendsModule {
  constructor({ state, elements, client, db, ui, onOpenConversation }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.db = db
    this.ui = ui
    this.onOpenConversation = onOpenConversation
  }

  async sync() {
    if (!this.state.authenticated) return
    this.state.contactsLoading = true
    try {
      const page = await this.client.listContacts({ limit: 100 })
      this.state.friends = page.items || []
      this.state.contactsCursor = page.nextCursor || ''
      this.state.contactsHasMore = Boolean(page.nextCursor)
      await this.db.putFriends(this.state.friends, this.state.config.actorUserId)
      this.render()
    } catch (error) {
      this.state.friends = await this.db.listFriends(this.state.config.actorUserId).catch(() => [])
      this.render()
      if (!this.state.friends.length) this.ui.showToast(t('toast.friendsLoadFailed', { error: error.message }), true)
    } finally {
      this.state.contactsLoading = false
    }
  }

  async loadMore() {
    if (!this.state.authenticated || this.state.contactsLoading || !this.state.contactsHasMore) return
    this.state.contactsLoading = true
    try {
      const page = await this.client.listContacts({ cursor: this.state.contactsCursor, limit: 100 })
      const known = new Map(this.state.friends.map((item) => [(item.user || item)?.userId, item]))
      for (const item of page.items || []) known.set((item.user || item)?.userId, item)
      this.state.friends = [...known.values()]
      this.state.contactsCursor = page.nextCursor || ''
      this.state.contactsHasMore = Boolean(page.nextCursor)
      await this.db.putFriends(page.items || [], this.state.config.actorUserId)
      this.renderContacts()
    } catch (error) {
      this.ui.showToast(t('toast.contactsLoadFailed', { error: error.message }), true)
    } finally {
      this.state.contactsLoading = false
    }
  }

  onContactsScroll() {
    const list = this.elements['contacts-list']
    if (list && list.scrollTop + list.clientHeight >= list.scrollHeight - 120) void this.loadMore()
  }

  async search(event) {
    event.preventDefault()
    const query = this.elements['friend-search-input'].value.trim()
    if (!query) return
    this.elements['friend-search-results'].textContent = t('common.searching')
    try {
      const page = await this.client.searchUsers(query)
      this.state.friendSearchResults = page.items || []
      this.renderSearchResults()
    } catch (error) {
      this.elements['friend-search-results'].textContent = error.message || t('common.searchFailed')
    }
  }

  async add(user) {
    try {
      await this.client.addFriend(user.userId)
      await this.sync()
      this.ui.showToast(`${t('common.added')} ${user.displayName || user.username}`)
      await this.onOpenConversation(user)
    } catch (error) {
      this.ui.showToast(t('toast.addFriendFailed', { error: error.message }), true)
    }
  }

  render() {
    const friends = this.state.friends.map((item) => item.user || item).filter(Boolean)
    this.elements['friends-list'].replaceChildren(
      ...(friends.length
        ? friends.map((user) => this.createItem(user, t('common.openChat')))
        : [this.empty(t('common.noFriends'))])
    )
    this.renderSearchResults()
  }

  renderContacts() {
    const query = this.elements['contacts-search']?.value.trim().toLowerCase() || ''
    const contacts = this.state.friends.map((item) => item.user || item).filter(Boolean).filter((user) => {
      if (!query) return true
      return `${user.displayName || ''} ${user.username || ''} ${user.email || ''}`.toLowerCase().includes(query)
    })
    this.elements['contacts-count'].textContent = `${this.state.friends.length} ${t('im.contacts')}${this.state.contactsHasMore ? ' · ' + t('common.loading') : ''}`
    this.elements['contacts-list'].replaceChildren(...(contacts.length
      ? contacts.map((user) => this.createContactItem(user))
      : [this.empty(t('common.noContacts'))]))
  }

  createContactItem(user) {
    const item = this.createItem(user, t('common.viewDetails'), () => this.selectContact(user))
    item.classList.add('contact-item')
    item.addEventListener('click', () => this.selectContact(user))
    const contact = this.state.friends.find((value) => (value.user || value)?.userId === user.userId)
    const identity = item.querySelector('.friend-item-copy span')
    if (identity && contact?.remark) identity.textContent = contact.remark
    return item
  }

  selectContact(user) {
    const item = this.state.friends.find((value) => (value.user || value)?.userId === user.userId)
    this.state.directorySelection = { kind: 'CONTACT', user, remark: item?.remark || '' }
    this.renderDirectoryDetail()
  }

  renderDirectoryDetail() {
    const selection = this.state.directorySelection
    const panel = this.elements['directory-detail']
    const content = this.elements['directory-detail-content']
    if (!panel || !content || selection?.kind !== 'CONTACT') return false
    const user = selection.user
    panel.classList.remove('hidden')
    this.elements['directory-detail-eyebrow'].textContent = t('im.contact')
    this.elements['directory-detail-title'].textContent = t('im.contactDetails')
    content.replaceChildren()
    const profile = document.createElement('div')
    profile.className = 'directory-profile'
    profile.append(createAvatar(document, user.userId, user.displayName || user.username))
    const name = document.createElement('h3'); name.textContent = user.displayName || user.username || user.userId
    const identity = document.createElement('p'); identity.textContent = '@' + (user.username || user.userId)
    profile.append(name, identity)
    const remarkLabel = document.createElement('label'); remarkLabel.className = 'directory-field'; remarkLabel.textContent = t('common.remark')
    const remark = document.createElement('input'); remark.value = selection.remark || ''; remark.maxLength = 80
    remarkLabel.append(remark)
    const actions = document.createElement('div'); actions.className = 'directory-actions'
    const save = document.createElement('button'); save.className = 'button secondary'; save.type = 'button'; save.textContent = t('common.saveRemark')
    save.addEventListener('click', async () => {
      save.disabled = true
      try {
        await this.client.updateContactRemark(user.userId, remark.value)
        selection.remark = remark.value.trim()
        const friend = this.state.friends.find((value) => (value.user || value)?.userId === user.userId)
        if (friend) friend.remark = selection.remark
        this.renderContacts()
        this.ui.showToast(t('toast.remarkSaved'))
      } catch (error) { this.ui.showToast(t('toast.remarkSaveFailed', { error: error.message }), true) } finally { save.disabled = false }
    })
    const chat = document.createElement('button'); chat.className = 'button primary'; chat.type = 'button'; chat.textContent = t('common.sendMessage')
    chat.addEventListener('click', () => void this.onOpenConversation(user))
    actions.append(save, chat)
    const meta = document.createElement('div'); meta.className = 'directory-meta'; meta.textContent = `${user.accountType || 'NORMAL'} · ${user.status || 'ACTIVE'}`
    content.append(profile, meta, remarkLabel, actions)
    return true
  }

  renderSearchResults() {
    const results = this.state.friendSearchResults || []
    if (!results.length) {
      this.elements['friend-search-results'].replaceChildren()
      return
    }
    this.elements['friend-search-results'].replaceChildren(...results.map((user) => {
      const known = this.isFriend(user.userId)
      const self = user.userId === this.state.config.actorUserId
      const action = known ? t('common.added') : self ? t('common.currentAccount') : t('common.addFriend')
      const handler = action === t('common.addFriend') ? () => void this.add(user) : undefined
      const item = this.createItem(user, action, handler)
      if (known || self) item.querySelector('button').disabled = true
      return item
    }))
  }

  createItem(user, action, handler) {
    const item = document.createElement('div')
    item.className = 'friend-item'
    const copy = document.createElement('div')
    copy.className = 'friend-item-copy'
    const name = document.createElement('strong')
    name.textContent = user.displayName || user.username || user.userId
    const identity = document.createElement('span')
    identity.textContent = '@' + (user.username || user.userId)
    copy.append(name, identity)
    const button = document.createElement('button')
    button.className = 'button secondary'
    button.type = 'button'
    button.textContent = action
    button.addEventListener('click', handler || (() => void this.onOpenConversation(user)))
    item.append(createAvatar(document, user.userId, user.displayName || user.username), copy, button)
    return item
  }

  empty(message) {
    const node = document.createElement('div')
    node.className = 'friend-empty'
    node.textContent = message
    return node
  }

  isFriend(userID) {
    return this.state.friends.some((item) => (item.user || item)?.userId === userID)
  }
}
