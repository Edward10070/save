export function createState(config) {
  return {
    config: { ...config },
    locale: config.locale || 'zh-CN',
    authenticated: false,
    authMode: 'login',
    friends: [],
    friendSearchResults: [],
    contactsCursor: '',
    contactsHasMore: false,
    contactsLoading: false,
    groups: [],
    groupsLoading: false,
    appTab: 'im',
    imTab: 'chats',
    directorySelection: null,
    conversations: [],
    conversationCursor: '',
    conversationsLoading: false,
    conversationsHasMore: false,
    currentConversation: null,
    messages: [],
    messagesLoadingOlder: false,
    messagesHasOlder: true,
    search: '',
    connected: false,
    presence: {},
    theme: localStorage.getItem('riskmesh-theme') || 'light',
    loadingMessages: false,
    replyingTo: null,
    incidents: [],
    incidentsLoading: false,
    incidentsError: '',
    incidentSelection: null,
    incidentStatusFilter: '',
    incidentLastSyncedAt: ''
  }
}

export function resetSessionState(state) {
  state.authenticated = false
  state.friends = []
  state.friendSearchResults = []
  state.contactsCursor = ''
  state.contactsHasMore = false
  state.contactsLoading = false
  state.groups = []
  state.groupsLoading = false
  state.appTab = 'im'
  state.imTab = 'chats'
  state.directorySelection = null
  state.conversations = []
  state.conversationCursor = ''
  state.conversationsLoading = false
  state.conversationsHasMore = false
  state.currentConversation = null
  state.messages = []
  state.messagesLoadingOlder = false
  state.messagesHasOlder = true
  state.connected = false
  state.presence = {}
  state.loadingMessages = false
  state.replyingTo = null
  state.incidents = []
  state.incidentsLoading = false
  state.incidentsError = ''
  state.incidentSelection = null
  state.incidentStatusFilter = ''
  state.incidentLastSyncedAt = ''
}
