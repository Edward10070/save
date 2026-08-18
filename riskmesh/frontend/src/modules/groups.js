import { createAvatar } from '../core/helpers.js'
import { t } from '../core/i18n.js'

const GROUP_ROLE_ORDER = { OWNER: 0, ADMIN: 1, MEMBER: 2 }
const GROUP_ROLE_KEYS = { OWNER: 'common.owner', ADMIN: 'common.admin', MEMBER: 'common.member' }

export function sortGroupMembers(members, friends = [], config = {}) {
  const users = new Map(friends.map((item) => item?.user || item).filter(Boolean).map((user) => [user.userId, user]))
  const usernameOf = (member) => users.get(member.userId)?.username || (member.userId === config.actorUserId ? config.username : '') || member.userId
  return [...(members || [])].sort((left, right) => {
    const leftRole = String(left.role || 'MEMBER').toUpperCase()
    const rightRole = String(right.role || 'MEMBER').toUpperCase()
    const roleOrder = (GROUP_ROLE_ORDER[leftRole] ?? 2) - (GROUP_ROLE_ORDER[rightRole] ?? 2)
    if (roleOrder !== 0) return roleOrder
    return usernameOf(left).localeCompare(usernameOf(right), undefined, { sensitivity: 'base' }) || left.userId.localeCompare(right.userId)
  })
}

export class GroupsModule {
  constructor({ state, elements, client, ui, onOpenConversation }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.ui = ui
    this.onOpenConversation = onOpenConversation
  }

  async sync() {
    if (!this.state.authenticated) return
    this.state.groupsLoading = true
    try {
      const page = await this.client.listGroups({ limit: 50 })
      this.state.groups = page.items || []
      this.render()
    } catch (error) {
      this.state.groups = []
      this.render()
      this.ui.showToast(t('toast.groupsLoadFailed', { error: error.message }), true)
    } finally {
      this.state.groupsLoading = false
    }
  }

  render() {
    const query = this.elements['groups-search']?.value.trim().toLowerCase() || ''
    const groups = this.state.groups.filter((group) => !query || `${group.name} ${group.description || ''}`.toLowerCase().includes(query))
    this.elements['groups-count'].textContent = `${this.state.groups.length} ${t('im.groups')}`
    this.elements['groups-list'].replaceChildren(...(groups.length
      ? groups.map((group) => this.createItem(group))
      : [this.empty(this.state.groupsLoading ? t('group.loading') : t('common.noGroups'))]))
  }

  createItem(group) {
    const item = document.createElement('button')
    item.type = 'button'
    item.className = 'group-card'
    item.addEventListener('click', () => void this.open(group.groupId))
    const top = document.createElement('span')
    top.className = 'group-card-top'
    const avatar = createAvatar(document, group.groupId, group.name)
    avatar.classList.add('group-avatar')
    const main = document.createElement('span')
    main.className = 'group-main'
    const titleLine = document.createElement('span')
    titleLine.className = 'group-titleline'
    const title = document.createElement('strong')
    title.className = 'group-title'
    title.textContent = group.name
    const tag = document.createElement('span')
    tag.className = 'group-tag'
    tag.textContent = t('common.group')
    titleLine.append(title, tag)
    const description = document.createElement('span')
    description.className = 'group-desc'
    description.textContent = group.description || `${group.memberCount || 0} ${t('im.participants')}`
    main.append(titleLine, description)
    top.append(avatar, main)

    const meta = document.createElement('span')
    meta.className = 'group-meta'
    const members = document.createElement('span')
    members.textContent = `${group.memberCount || 0} ${t('common.member')}`
    const online = document.createElement('span')
    online.className = 'online'
    online.textContent = `${group.onlineCount || 0} ${t('connection.online')}`
    meta.append(members, online)

    const last = document.createElement('span')
    last.className = 'group-last'
    last.textContent = group.lastMessagePreview || t('common.noLatestMessage')
    item.append(top, meta, last)
    return item
  }

  empty(message) {
    const node = document.createElement('div'); node.className = 'friend-empty'; node.textContent = message; return node
  }

  prepareCreateModal() {
    const options = this.elements['group-member-options']
    options.replaceChildren()
    const friends = this.state.friends.map((item) => item.user || item).filter(Boolean)
    if (!friends.length) { options.append(this.empty(t('group.addContactsFirst'))); return }
    for (const friend of friends) {
      const label = document.createElement('label'); label.className = 'group-member-option'
      const checkbox = document.createElement('input'); checkbox.type = 'checkbox'; checkbox.name = 'memberIds'; checkbox.value = friend.userId
      const name = document.createElement('span'); name.textContent = friend.displayName || friend.username || friend.userId
      name.className = 'group-member-name'
      checkbox.addEventListener('change', () => label.classList.toggle('selected', checkbox.checked))
      label.append(createAvatar(document, friend.userId, name.textContent), name, checkbox)
      options.append(label)
    }
  }

  async create(event) {
    event.preventDefault()
    const form = new FormData(this.elements['group-form'])
    const name = form.get('name')?.toString().trim()
    if (!name) return
    const memberIds = form.getAll('memberIds').map((value) => value.toString())
    try {
      const detail = await this.client.createGroup({ name, description: form.get('description')?.toString() || '', memberIds })
      this.state.groups = [detail.group, ...this.state.groups.filter((group) => group.groupId !== detail.group.groupId)]
      this.elements['group-form'].reset()
      this.ui.closeModal(this.elements['group-modal'])
      this.render()
      this.select(detail)
      this.ui.showToast(t('toast.groupCreated'))
    } catch (error) { this.ui.showToast(t('toast.groupCreateFailed', { error: error.message }), true) }
  }

  prepareInvite(detail) {
    this.inviteGroupID = detail.group.groupId
    const existing = new Set((detail.members || []).map((member) => member.userId))
    const options = this.elements['group-invite-options']
    options.replaceChildren()
    const friends = this.state.friends.map((item) => item.user || item).filter((friend) => !existing.has(friend.userId))
    if (!friends.length) { options.append(this.empty(t('group.noInvitees'))); return }
    for (const friend of friends) {
      const label = document.createElement('label'); label.className = 'group-member-option'
      const checkbox = document.createElement('input'); checkbox.type = 'checkbox'; checkbox.name = 'memberIds'; checkbox.value = friend.userId
      const name = document.createElement('span')
      name.textContent = friend.displayName || friend.username || friend.userId
      name.className = 'group-member-name'
      checkbox.addEventListener('change', () => label.classList.toggle('selected', checkbox.checked))
      label.append(createAvatar(document, friend.userId, name.textContent), name, checkbox)
      options.append(label)
    }
  }

  async invite(event) {
    event.preventDefault()
    const userIds = new FormData(this.elements['group-invite-form']).getAll('memberIds').map((value) => value.toString())
    if (!this.inviteGroupID || !userIds.length) return
    try {
      const detail = await this.client.addGroupMembers(this.inviteGroupID, userIds)
      this.state.groups = this.state.groups.map((group) => group.groupId === detail.group.groupId ? detail.group : group)
      this.ui.closeModal(this.elements['group-invite-modal'])
      this.select(detail)
      this.render()
      this.ui.showToast(t('toast.membersAdded'))
    } catch (error) { this.ui.showToast(t('toast.addMembersFailed', { error: error.message }), true) }
  }

  async edit(group) {
    const name = window.prompt(t('group.namePrompt'), group.name)
    if (name === null) return
    const announcement = window.prompt(t('group.announcementPrompt'), group.announcement || '')
    if (announcement === null) return
    try {
      const updated = await this.client.updateGroup(group.groupId, { name: name.trim(), announcement })
      this.state.groups = this.state.groups.map((value) => value.groupId === updated.groupId ? updated : value)
      this.state.directorySelection.detail.group = updated
      this.renderDetail()
      this.render()
      this.ui.showToast(t('toast.groupUpdated'))
    } catch (error) { this.ui.showToast(t('toast.groupUpdateFailed', { error: error.message }), true) }
  }

  async open(groupId) {
    try {
      const detail = await this.client.getGroup(groupId)
      const index = this.state.groups.findIndex((group) => group.groupId === groupId)
      if (index >= 0) this.state.groups[index] = { ...this.state.groups[index], ...detail.group }
      this.select(detail)
    } catch (error) { this.ui.showToast(t('toast.groupDetailsFailed', { error: error.message }), true) }
  }

  select(detail) {
    this.state.directorySelection = { kind: 'GROUP', detail }
    this.renderDetail()
  }

  async openConversation(detail) {
    try {
      const conversation = await this.client.getGroupConversation(detail.group.groupId)
      await this.onOpenConversation(conversation)
    } catch (error) { this.ui.showToast(t('toast.openGroupFailed', { error: error.message }), true) }
  }

  renderDetail() {
    const selection = this.state.directorySelection
    const panel = this.elements['directory-detail']
    const content = this.elements['directory-detail-content']
    if (!panel || !content || selection?.kind !== 'GROUP') return false
    const { group, members } = selection.detail
    panel.classList.remove('hidden')
    this.elements['directory-detail-eyebrow'].textContent = t('common.group')
    this.elements['directory-detail-title'].textContent = t('im.groupDetails')
    content.replaceChildren()
    const hero = document.createElement('div'); hero.className = 'group-detail-hero'
    hero.append(createAvatar(document, group.groupId, group.name))
    const name = document.createElement('h3'); name.textContent = group.name
    const desc = document.createElement('p'); desc.textContent = group.description || t('common.noGroupDescription')
    hero.append(name, desc)
    const announcement = document.createElement('p'); announcement.className = 'group-announcement'; announcement.textContent = group.announcement || t('common.noAnnouncement')
    const memberList = document.createElement('div'); memberList.className = 'directory-member-list'
    const friends = this.state.friends.map((item) => item?.user || item).filter(Boolean)
    const users = new Map(friends.map((user) => [user.userId, user]))
    for (const member of sortGroupMembers(members, friends, this.state.config)) {
      const user = users.get(member.userId)
      const username = user?.username || (member.userId === this.state.config.actorUserId ? this.state.config.username : '') || member.userId
      const roleKey = String(member.role || 'MEMBER').toUpperCase()
      const row = document.createElement('div'); row.className = 'member-row'
      row.append(createAvatar(document, member.userId, username))
      const label = document.createElement('span'); label.textContent = username
      const role = document.createElement('small'); role.textContent = GROUP_ROLE_KEYS[roleKey] ? t(GROUP_ROLE_KEYS[roleKey]) : roleKey
      row.append(label, role); memberList.append(row)
    }
    const actions = document.createElement('div'); actions.className = 'directory-actions'
    const chat = document.createElement('button'); chat.className = 'button primary'; chat.type = 'button'; chat.textContent = t('im.openConversation'); chat.addEventListener('click', () => void this.openConversation(selection.detail))
    actions.append(chat)
    if (group.ownerUserId === this.state.config.actorUserId) {
      const invite = document.createElement('button'); invite.className = 'button secondary'; invite.type = 'button'; invite.textContent = t('im.inviteMembers'); invite.addEventListener('click', () => { this.prepareInvite(selection.detail); this.ui.openModal(this.elements['group-invite-modal']) })
      actions.append(invite)
      const settings = document.createElement('button'); settings.className = 'button secondary'; settings.type = 'button'; settings.textContent = t('im.groupSettings'); settings.addEventListener('click', () => void this.edit(group))
      actions.append(settings)
    }
    if (group.ownerUserId !== this.state.config.actorUserId) {
      const leave = document.createElement('button'); leave.className = 'button danger'; leave.type = 'button'; leave.textContent = t('im.leaveGroup'); leave.addEventListener('click', () => void this.leave(group.groupId))
      actions.append(leave)
    }
    content.append(hero, announcement, memberList, actions)
    return true
  }

  async leave(groupId) {
    if (!window.confirm(t('group.confirmLeave'))) return
    try {
      await this.client.leaveGroup(groupId)
      this.state.groups = this.state.groups.filter((group) => group.groupId !== groupId)
      this.state.directorySelection = null
      this.render()
      this.ui.showToast(t('toast.leftGroup'))
    } catch (error) { this.ui.showToast(t('toast.leaveGroupFailed', { error: error.message }), true) }
  }
}
