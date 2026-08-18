const LOCALE_STORAGE_KEY = 'riskmesh-locale'

export const LOCALES = [
  { value: 'zh-CN', label: '中文' },
  { value: 'en', label: 'English' },
  { value: 'th', label: 'ไทย' }
]

const CATALOGS = {
  'zh-CN': {
    'app.title': 'RiskMesh IM', 'brand.subtitle': '安全即时通讯', 'brand.console': '用户控制台', 'language.label': '语言',
    'language.zh': '中文', 'language.en': 'English', 'language.th': 'ไทย',
    'auth.eyebrow': 'RISKMesh 账户', 'auth.loginTitle': '登录 RiskMesh',
    'auth.registerTitle': '创建 RiskMesh 账户',
    'auth.loginCopy': '使用真实账户登录，好友、会话和历史消息会在启动时自动恢复。',
    'auth.registerCopy': '注册普通账户后即可添加好友、建立单聊并保存消息历史。',
    'auth.login': '登录', 'auth.register': '注册账户', 'auth.username': '用户名',
    'auth.displayName': '显示名称', 'auth.password': '密码', 'auth.usernamePlaceholder': '例如 alice',
    'auth.displayNamePlaceholder': '例如 Alice', 'auth.passwordPlaceholder': '至少 8 位',
    'auth.footnote': '服务端连接由当前构建环境注入，登录后即可同步好友、会话与消息历史。',
    'nav.im': 'IM', 'nav.incidents': '事件中心', 'nav.outbound': '外呼通知', 'nav.theme': '切换主题',
    'connection.online': '已连接', 'connection.offline': '未连接', 'connection.error': '连接异常',
    'im.eyebrow': '即时通讯', 'im.title': 'IM / War Room', 'im.copy': '消息列表和会话列表可独立滚动，适合持续协作。',
    'im.directMessageEyebrow': '单聊', 'im.contactsEyebrow': '联系人', 'im.groupEyebrow': '群组', 'im.groupMembersEyebrow': '群组成员', 'im.conversationEyebrow': '会话',
    'common.refresh': '刷新', 'common.friends': '好友', 'common.newConversation': '新建会话',
    'common.close': '关闭', 'common.cancel': '取消', 'common.save': '保存', 'common.search': '搜索',
    'common.loading': '正在加载…', 'common.none': '暂无', 'common.message': '消息', 'common.unknownContact': '未知联系人',
    'im.navigation': 'IM 导航', 'im.messages': '消息', 'im.contacts': '联系人', 'im.groups': '群组',
    'im.conversations': '会话', 'im.searchConversations': '搜索会话', 'im.direct': 'DIRECT',
    'im.noConversations': '还没有会话', 'im.startChat': '新建一个单聊开始沟通', 'im.localCache': '本地缓存已启用',
    'im.clearCache': '清除', 'im.searchContacts': '搜索联系人', 'im.myGroups': '我的群组',
    'im.createGroup': '创建群聊', 'im.createGroupCopy': '邀请成员创建一个新的协作空间', 'im.searchGroups': '搜索群组',
    'im.selectConversation': '选择一个会话', 'im.chatEmptyCopy': '消息会在本地 IndexedDB 中缓存，网络恢复后自动同步。',
    'im.startDirect': '开始单聊', 'im.groupChat': '群聊', 'im.directChat': '单聊', 'im.markRead': '标记已读',
    'im.moreActions': '更多操作', 'im.messageType': '消息类型', 'im.text': '文本', 'im.richText': '富文本',
    'im.image': '图片', 'im.voice': '语音', 'im.video': '视频', 'im.quote': '引用', 'im.attach': '附件',
    'im.send': '发送', 'im.composerHint': 'Enter 发送 · Shift + Enter 换行', 'im.writeMessage': '写下消息…',
    'im.quoteMessage': '引用消息', 'im.conversationDetails': '会话详情', 'im.waitConversation': '等待选择会话',
    'im.normal': '普通用户', 'im.status': '状态', 'im.messageStatus': '消息状态', 'im.readMessages': '条消息已读',
    'im.participants': '参与者', 'im.currentAccount': '当前账号', 'im.contact': '联系人',
    'im.secureFooter': '端到端链路由 RiskMesh 服务保护', 'im.contactDetails': '联系人详情', 'im.groupDetails': '群组详情',
    'im.newConversation': '新建会话', 'im.recipientUserId': '联系人用户 ID', 'im.recipientPlaceholder': '例如 usr_bob',
    'im.openConversation': '打开会话', 'im.contactsTitle': '好友与联系人',
    'im.contactsCopy': '搜索真实账号，添加后即可创建单聊并通过 WebSocket 互发消息。', 'im.searchUserPlaceholder': '搜索用户名或显示名称',
    'im.myFriends': '我的好友', 'im.groupName': '群组名称', 'im.groupNamePlaceholder': '例如 Risk Team',
    'im.groupDescription': '群组描述', 'im.groupDescriptionPlaceholder': '群组用途和说明', 'im.selectContacts': '选择联系人',
    'im.createGroupSubmit': '创建群组', 'im.inviteMembers': '邀请联系人', 'im.addMembers': '添加成员',
    'im.groupMembers': '群组成员', 'im.groupSettings': '群组设置', 'im.leaveGroup': '退出群组',
    'incident.eyebrow': '风险运营', 'incident.title': '事件中心',
    'incident.copy': '查看风险事件、了解影响，并确认正在处理的事件。', 'incident.status': '状态',
    'incident.all': '全部事件', 'incident.triggered': '已触发', 'incident.acknowledged': '已确认',
    'incident.investigating': '调查中', 'incident.mitigating': '缓解中', 'incident.monitoring': '监控中',
    'incident.resolved': '已解决', 'incident.closed': '已关闭', 'incident.refresh': '刷新',
    'incident.active': '活跃事件', 'incident.needsAttention': '需要关注', 'incident.critical': '关键 P1',
    'incident.highestPriority': '最高优先级', 'incident.freshness': '数据新鲜度', 'incident.incidents': '事件',
    'incident.notSynced': '尚未同步', 'incident.updated': '更新于 {time}', 'incident.sorted': '按最近更新时间排序',
    'incident.loading': '加载中…', 'incident.noFound': '没有找到事件', 'incident.newAppear': '新触发的事件会自动显示在这里。',
    'incident.select': '选择一个事件', 'incident.selectCopy': '选择事件查看上下文并执行确认。', 'incident.details': '事件详情', 'incident.acknowledge': '确认处理',
    'incident.acknowledgedButton': '已确认', 'incident.origin': '来源', 'incident.class': '分类',
    'incident.scope': '范围', 'incident.subjectUser': '关联用户', 'incident.notUserSpecific': '非特定用户',
    'incident.impact': '影响', 'incident.escalation': '升级阶段', 'incident.acknowledgement': '确认记录',
    'incident.notAcknowledged': '尚未确认', 'incident.ackBy': '由 {user} 确认 · {time}', 'incident.signals': '关联信号',
    'incident.events': '关联事件', 'incident.none': '无', 'incident.notStarted': '尚未开始',
    'incident.noImpact': '未报告影响指标', 'incident.score': '评分 {value}', 'incident.exposure': '敞口 ${value}',
    'incident.margin': '保证金 {value}', 'incident.system': '系统', 'incident.info': '信息', 'incident.p1': 'P1 · 严重',
    'incident.p2': 'P2 · 高', 'incident.p3': 'P3 · 低', 'incident.unknown': '未知',
    'account.title': '账户信息', 'account.eyebrow': '账户', 'account.copy': '账户、好友和消息缓存保存在当前设备；服务端连接参数属于发布环境配置。',
    'account.displayName': '显示名称', 'account.userId': '用户 ID', 'account.logout': '退出登录',
    'account.close': '关闭', 'account.clearConfirm': '清除本地消息缓存后，仍可从服务端重新加载历史。继续吗？',
    'account.cacheCleared': '本地缓存已清除', 'common.error': '操作失败', 'common.searching': '正在搜索…',
    'common.searchFailed': '搜索失败', 'common.noFriends': '还没有好友，搜索并添加一个账号开始聊天。',
    'common.noContacts': '还没有联系人，先搜索并添加一个账号。', 'common.noGroups': '还没有群组，创建一个开始协作。',
    'common.noGroupDescription': '暂无群组描述', 'common.noAnnouncement': '暂无群公告', 'common.noLatestMessage': '暂无最新消息',
    'common.currentAccount': '当前账号', 'common.addFriend': '添加好友', 'common.added': '已添加', 'common.openChat': '打开聊天',
    'common.viewDetails': '查看详情', 'common.sendMessage': '发送消息', 'common.remark': '备注名', 'common.saveRemark': '保存备注',
    'common.group': '群组', 'common.owner': '群主', 'common.admin': '管理员', 'common.member': '普通成员',
    'message.loading': '正在加载消息…', 'message.empty': '这是新的会话，发送第一条消息吧。', 'message.me': '我',
    'message.retracted': '这条消息已撤回', 'message.recall': '撤回', 'message.quote': '引用', 'message.confirmRecall': '确定撤回这条消息吗？',
    'message.attachmentUnavailable': '附件上传将在对象存储接入后开放', 'message.writeText': '写下消息…',
    'message.writeRichText': '输入富文本内容…', 'message.writeImage': '输入图片 URL…', 'message.writeVoice': '输入语音 URL…',
    'message.writeVideo': '输入视频 URL…', 'message.writeQuote': '先在消息上选择引用，再输入补充内容…',
    'message.mediaUrl': '媒体消息需要填写 http 或 https URL', 'message.selectQuote': '请先点击消息上的“引用”',
    'message.serverRejected': '消息被服务器拒绝', 'message.readFailed': '标记已读失败：{error}', 'message.retractFailed': '撤回失败：{error}',
    'message.newMessage': '{user} 发来新消息', 'message.status.retrying': '等待重试', 'message.status.retracted': '已撤回',
    'message.status.failed': '发送失败', 'message.status.sending': '发送中', 'message.status.read': '已读',
    'message.status.sent': '已送达', 'message.status.received': '已收到', 'message.type.MESSAGE': '消息',
    'toast.refreshing': '正在刷新会话…', 'toast.refreshed': '会话已刷新', 'toast.offline': '暂时无法连接服务：{error}',
    'toast.cacheMode': '当前显示本地缓存，连接恢复后会自动同步', 'toast.moreLoadFailed': '更多会话加载失败：{error}',
    'toast.createConversationFailed': '无法创建会话：{error}', 'toast.friendsLoadFailed': '好友加载失败：{error}',
    'toast.contactsLoadFailed': '更多联系人加载失败：{error}', 'toast.addFriendFailed': '添加好友失败：{error}',
    'toast.remarkSaved': '联系人备注已保存', 'toast.remarkSaveFailed': '备注保存失败：{error}',
    'toast.groupsLoadFailed': '群组加载失败：{error}', 'toast.groupCreated': '群组已创建', 'toast.groupCreateFailed': '创建群组失败：{error}',
    'toast.membersAdded': '成员已添加', 'toast.addMembersFailed': '添加成员失败：{error}', 'toast.groupUpdated': '群组信息已更新',
    'toast.groupUpdateFailed': '群组信息更新失败：{error}', 'toast.groupDetailsFailed': '群组详情加载失败：{error}',
    'toast.openGroupFailed': '无法打开群聊：{error}', 'toast.leftGroup': '已退出群组', 'toast.leaveGroupFailed': '退出群组失败：{error}',
    'toast.incidentAcknowledged': '事件已确认处理', 'toast.incidentLoadFailed': '事件加载失败：{error}',
    'auth.error': '认证失败，请检查服务和账户信息。', 'auth.missingIdentity': '登录响应缺少用户身份',
    'auth.connectionFailed': '实时消息连接失败，将自动重试', 'auth.initFailed': '部分数据初始化失败，可稍后刷新。',
    'api.requestFailed': '请求失败（{status}）', 'api.messageParseFailed': '消息解析失败：{error}', 'api.websocketFailed': 'WebSocket 连接失败',
    'api.imOperationFailed': 'IM 操作失败', 'api.notConnected': 'WebSocket 尚未连接',
    'group.namePrompt': '群组名称', 'group.announcementPrompt': '群公告', 'group.confirmLeave': '确定退出这个群组吗？',
    'group.noInvitees': '没有可邀请的新联系人', 'group.addContactsFirst': '请先添加联系人', 'group.loading': '正在加载群组…'
  },
  en: {},
  th: {}
}

let currentLocale = 'zh-CN'

Object.assign(CATALOGS['zh-CN'], {
  'incident.venue': '场所', 'incident.instrument': '标的', 'incident.portfolio': '投资组合', 'incident.service': '服务',
  'incident.detected': '已检测', 'incident.suppressed': '已抑制', 'incident.cancelled': '已取消',
  'message.previewRetracted': '消息已撤回',
  'message.type.SYSTEM_NOTICE': '系统通知', 'message.type.FRIEND_REQUEST': '好友请求', 'message.type.FRIEND_ACCEPTED': '好友已通过', 'message.type.SYSTEM_NOTIFICATION': '系统通知',
  'toast.incidentAckFailed': '事件确认失败：{error}',
  'message.invalidSkipped': '收到异常消息，已跳过并自动同步',
  'message.transportRecovered': '消息通道收到异常数据，客户端将自动恢复',
  'message.historyFailed': '历史消息加载失败：{error}',
  'message.savedRetrying': '消息已保存，等待重试',
  'message.insertEmoji': '插入表情'
})

// English is the source language for keys that do not need a separate copy.
CATALOGS.en = {
  ...CATALOGS['zh-CN'],
  'app.title': 'RiskMesh IM', 'brand.subtitle': 'Secure direct messaging', 'brand.console': 'User Console', 'language.label': 'Language',
  'language.zh': '中文', 'language.en': 'English', 'language.th': 'ไทย', 'auth.eyebrow': 'RISKMESH ACCOUNT',
  'auth.loginTitle': 'Sign in to RiskMesh', 'auth.registerTitle': 'Create a RiskMesh account',
  'auth.loginCopy': 'Sign in with your account. Friends, conversations, and message history restore automatically.',
  'auth.registerCopy': 'Create an account to add friends, start direct chats, and keep message history.',
  'auth.login': 'Sign in', 'auth.register': 'Create account', 'auth.username': 'Username', 'auth.displayName': 'Display name',
  'auth.password': 'Password', 'auth.usernamePlaceholder': 'e.g. alice', 'auth.displayNamePlaceholder': 'e.g. Alice',
  'auth.passwordPlaceholder': 'At least 8 characters', 'auth.footnote': 'Service endpoints are injected by the current build. Sign in to sync friends, conversations, and history.',
  'nav.incidents': 'Incident Center', 'nav.outbound': 'Voice notifications', 'nav.theme': 'Toggle theme',
  'connection.online': 'Connected', 'connection.offline': 'Offline', 'connection.error': 'Connection error',
  'im.eyebrow': 'DIRECT MESSAGING', 'im.copy': 'Scroll messages and conversations independently for continuous collaboration.',
  'im.directMessageEyebrow': 'DIRECT MESSAGE', 'im.contactsEyebrow': 'CONTACTS', 'im.groupEyebrow': 'GROUP', 'im.groupMembersEyebrow': 'GROUP MEMBERS', 'im.conversationEyebrow': 'CONVERSATION',
  'common.refresh': 'Refresh', 'common.friends': 'Friends', 'common.newConversation': 'New conversation', 'common.close': 'Close',
  'common.cancel': 'Cancel', 'common.save': 'Save', 'common.search': 'Search', 'common.loading': 'Loading…', 'common.none': 'None',
  'common.message': 'message', 'common.unknownContact': 'Unknown contact', 'im.navigation': 'IM navigation', 'im.messages': 'Messages', 'im.contacts': 'Contacts', 'im.groups': 'Groups',
  'im.conversations': 'Conversations', 'im.searchConversations': 'Search conversations', 'im.noConversations': 'No conversations yet',
  'im.startChat': 'Start a direct chat to begin', 'im.localCache': 'Local cache enabled', 'im.clearCache': 'Clear', 'im.searchContacts': 'Search contacts',
  'im.myGroups': 'MY GROUPS', 'im.createGroup': 'Create group chat', 'im.createGroupCopy': 'Invite members to a new collaboration space', 'im.searchGroups': 'Search groups',
  'im.selectConversation': 'Select a conversation', 'im.chatEmptyCopy': 'Messages are cached in IndexedDB and sync automatically after reconnecting.', 'im.startDirect': 'Start direct chat',
  'im.groupChat': 'Group chat', 'im.directChat': 'Direct chat', 'im.markRead': 'Mark as read', 'im.moreActions': 'More actions', 'im.messageType': 'Message type',
  'im.text': 'Text', 'im.richText': 'Rich text', 'im.image': 'Image', 'im.voice': 'Voice', 'im.video': 'Video', 'im.quote': 'Quote', 'im.attach': 'Attachment',
  'im.send': 'Send', 'im.composerHint': 'Enter to send · Shift + Enter for a new line', 'im.writeMessage': 'Write a message…', 'im.quoteMessage': 'Quote message',
  'im.conversationDetails': 'Conversation details', 'im.waitConversation': 'Waiting for a conversation', 'im.normal': 'NORMAL', 'im.status': 'Status', 'im.messageStatus': 'Message status',
  'im.readMessages': 'messages read', 'im.participants': 'Participants', 'im.currentAccount': 'Current account', 'im.contact': 'Contact', 'im.secureFooter': 'End-to-end traffic is protected by RiskMesh',
  'im.contactDetails': 'Contact details', 'im.groupDetails': 'Group details', 'im.newConversation': 'New conversation', 'im.recipientUserId': 'Contact user ID', 'im.recipientPlaceholder': 'e.g. usr_bob',
  'im.openConversation': 'Open conversation', 'im.contactsTitle': 'Friends and contacts', 'im.contactsCopy': 'Search real accounts, then start direct chats over WebSocket.', 'im.searchUserPlaceholder': 'Search username or display name',
  'im.myFriends': 'MY FRIENDS', 'im.groupName': 'Group name', 'im.groupNamePlaceholder': 'e.g. Risk Team', 'im.groupDescription': 'Group description', 'im.groupDescriptionPlaceholder': 'Purpose and description',
  'im.selectContacts': 'Select contacts', 'im.createGroupSubmit': 'Create group', 'im.inviteMembers': 'Invite members', 'im.addMembers': 'Add members', 'im.groupMembers': 'Group members', 'im.groupSettings': 'Group settings', 'im.leaveGroup': 'Leave group',
  'incident.eyebrow': 'RISK OPERATIONS', 'incident.title': 'Incident Center', 'incident.copy': 'Review risk incidents, understand their impact, and acknowledge the ones you are handling.', 'incident.status': 'Status',
  'incident.all': 'All incidents', 'incident.triggered': 'Triggered', 'incident.acknowledged': 'Acknowledged', 'incident.investigating': 'Investigating', 'incident.mitigating': 'Mitigating', 'incident.monitoring': 'Monitoring', 'incident.resolved': 'Resolved', 'incident.closed': 'Closed',
  'incident.refresh': 'Refresh', 'incident.active': 'Active incidents', 'incident.needsAttention': 'Needs attention', 'incident.critical': 'Critical P1', 'incident.highestPriority': 'Highest priority', 'incident.freshness': 'Data freshness', 'incident.incidents': 'incidents', 'incident.notSynced': 'Not synced yet', 'incident.updated': 'Updated {time}', 'incident.sorted': 'Sorted by latest update', 'incident.loading': 'Loading…', 'incident.noFound': 'No incidents found', 'incident.newAppear': 'Newly triggered incidents will appear here automatically.',
  'incident.select': 'Select an incident', 'incident.selectCopy': 'Choose an incident to review its context and acknowledge it.', 'incident.details': 'Incident details', 'incident.acknowledge': 'Acknowledge', 'incident.acknowledgedButton': 'Acknowledged', 'incident.origin': 'Origin', 'incident.class': 'Class', 'incident.scope': 'Scope', 'incident.subjectUser': 'Subject user', 'incident.notUserSpecific': 'Not user-specific', 'incident.impact': 'Impact', 'incident.escalation': 'Escalation', 'incident.acknowledgement': 'Acknowledgement', 'incident.notAcknowledged': 'Not acknowledged yet', 'incident.ackBy': 'Acknowledged by {user} · {time}', 'incident.signals': 'Related signals', 'incident.events': 'Related events', 'incident.none': 'None', 'incident.notStarted': 'Not started', 'incident.noImpact': 'No impact metrics reported', 'incident.score': 'Score {value}', 'incident.exposure': 'Exposure ${value}', 'incident.margin': 'Margin {value}', 'incident.system': 'SYSTEM', 'incident.info': 'Info', 'incident.p1': 'P1 · Critical', 'incident.p2': 'P2 · High', 'incident.p3': 'P3 · Low', 'incident.unknown': 'Unknown',
  'account.title': 'Account information', 'account.eyebrow': 'ACCOUNT', 'account.copy': 'Account, friends, and message cache stay on this device; service endpoints come from the build environment.', 'account.displayName': 'Display name', 'account.userId': 'User ID', 'account.logout': 'Sign out', 'account.close': 'Close', 'account.clearConfirm': 'Your local message cache can be reloaded from the service. Continue?', 'account.cacheCleared': 'Local cache cleared', 'common.error': 'Operation failed', 'common.searching': 'Searching…', 'common.searchFailed': 'Search failed', 'common.noFriends': 'No friends yet. Search for an account to start chatting.', 'common.noContacts': 'No contacts yet. Search for an account first.', 'common.noGroups': 'No groups yet. Create one to collaborate.', 'common.noGroupDescription': 'No group description', 'common.noAnnouncement': 'No announcement', 'common.noLatestMessage': 'No latest message', 'common.currentAccount': 'Current account', 'common.addFriend': 'Add friend', 'common.added': 'Added', 'common.openChat': 'Open chat', 'common.viewDetails': 'View details', 'common.sendMessage': 'Send message', 'common.remark': 'Remark', 'common.saveRemark': 'Save remark', 'common.group': 'GROUP', 'common.owner': 'Owner', 'common.admin': 'Admin', 'common.member': 'Member',
  'message.loading': 'Loading messages…', 'message.empty': 'This is a new conversation. Send the first message.', 'message.me': 'Me', 'message.retracted': 'This message was retracted', 'message.recall': 'Recall', 'message.quote': 'Quote', 'message.confirmRecall': 'Recall this message?', 'message.attachmentUnavailable': 'Attachments will be available after object storage is connected', 'message.writeText': 'Write a message…', 'message.writeRichText': 'Enter rich text…', 'message.writeImage': 'Enter image URL…', 'message.writeVoice': 'Enter voice URL…', 'message.writeVideo': 'Enter video URL…', 'message.writeQuote': 'Select a message to quote, then add context…', 'message.mediaUrl': 'Media messages require an http or https URL', 'message.selectQuote': 'Select Quote on a message first', 'message.serverRejected': 'Message rejected by server', 'message.readFailed': 'Mark as read failed: {error}', 'message.retractFailed': 'Recall failed: {error}', 'message.newMessage': '{user} sent a new message', 'message.status.retrying': 'Retrying', 'message.status.retracted': 'Retracted', 'message.status.failed': 'Failed', 'message.status.sending': 'Sending', 'message.status.read': 'Read', 'message.status.sent': 'Delivered', 'message.status.received': 'Received', 'message.type.MESSAGE': 'Message',
  'toast.refreshing': 'Refreshing conversations…', 'toast.refreshed': 'Conversations refreshed', 'toast.offline': 'Unable to connect to service: {error}', 'toast.cacheMode': 'Showing local cache; it will sync after reconnecting', 'toast.moreLoadFailed': 'Unable to load more conversations: {error}', 'toast.createConversationFailed': 'Unable to create conversation: {error}', 'toast.friendsLoadFailed': 'Unable to load friends: {error}', 'toast.contactsLoadFailed': 'Unable to load more contacts: {error}', 'toast.addFriendFailed': 'Unable to add friend: {error}', 'toast.remarkSaved': 'Contact remark saved', 'toast.remarkSaveFailed': 'Unable to save remark: {error}', 'toast.groupsLoadFailed': 'Unable to load groups: {error}', 'toast.groupCreated': 'Group created', 'toast.groupCreateFailed': 'Unable to create group: {error}', 'toast.membersAdded': 'Members added', 'toast.addMembersFailed': 'Unable to add members: {error}', 'toast.groupUpdated': 'Group updated', 'toast.groupUpdateFailed': 'Unable to update group: {error}', 'toast.groupDetailsFailed': 'Unable to load group details: {error}', 'toast.openGroupFailed': 'Unable to open group chat: {error}', 'toast.leftGroup': 'Left group', 'toast.leaveGroupFailed': 'Unable to leave group: {error}', 'toast.incidentAcknowledged': 'Incident acknowledged', 'toast.incidentLoadFailed': 'Unable to load incidents: {error}', 'auth.error': 'Authentication failed. Check the service and account details.', 'auth.missingIdentity': 'Login response is missing user identity', 'auth.connectionFailed': 'Realtime messaging failed; retrying automatically', 'auth.initFailed': 'Some data failed to initialize; refresh later.', 'api.requestFailed': 'Request failed ({status})', 'api.messageParseFailed': 'Message parsing failed: {error}', 'api.websocketFailed': 'WebSocket connection failed', 'api.imOperationFailed': 'IM operation failed', 'api.notConnected': 'WebSocket is not connected', 'group.namePrompt': 'Group name', 'group.announcementPrompt': 'Announcement', 'group.confirmLeave': 'Leave this group?', 'group.noInvitees': 'No new contacts to invite', 'group.addContactsFirst': 'Add contacts first', 'group.loading': 'Loading groups…'
}

Object.assign(CATALOGS.en, {
  'incident.venue': 'Venue', 'incident.instrument': 'Instrument', 'incident.portfolio': 'Portfolio', 'incident.service': 'Service',
  'incident.detected': 'Detected', 'incident.suppressed': 'Suppressed', 'incident.cancelled': 'Cancelled',
  'message.previewRetracted': 'Message retracted',
  'message.type.SYSTEM_NOTICE': 'System notice', 'message.type.FRIEND_REQUEST': 'Friend request', 'message.type.FRIEND_ACCEPTED': 'Friend accepted', 'message.type.SYSTEM_NOTIFICATION': 'System notification',
  'toast.incidentAckFailed': 'Unable to acknowledge incident: {error}',
  'message.invalidSkipped': 'Invalid message skipped; syncing automatically',
  'message.transportRecovered': 'The message channel returned invalid data; recovering automatically',
  'message.historyFailed': 'Unable to load message history: {error}',
  'message.savedRetrying': 'Message saved; waiting to retry',
  'message.insertEmoji': 'Insert emoji'
})

CATALOGS.th = {
  ...CATALOGS.en,
  'app.title': 'RiskMesh IM', 'brand.subtitle': 'แชตโดยตรงอย่างปลอดภัย', 'brand.console': 'คอนโซลผู้ใช้', 'language.label': 'ภาษา',
  'auth.loginTitle': 'เข้าสู่ระบบ RiskMesh', 'auth.registerTitle': 'สร้างบัญชี RiskMesh', 'auth.loginCopy': 'เข้าสู่ระบบเพื่อกู้คืนเพื่อน ห้องสนทนา และประวัติข้อความโดยอัตโนมัติ', 'auth.registerCopy': 'สร้างบัญชีเพื่อเพิ่มเพื่อน เริ่มแชตส่วนตัว และเก็บประวัติข้อความ', 'auth.login': 'เข้าสู่ระบบ', 'auth.register': 'สร้างบัญชี', 'auth.username': 'ชื่อผู้ใช้', 'auth.displayName': 'ชื่อที่แสดง', 'auth.password': 'รหัสผ่าน', 'auth.usernamePlaceholder': 'เช่น alice', 'auth.displayNamePlaceholder': 'เช่น Alice', 'auth.passwordPlaceholder': 'อย่างน้อย 8 ตัวอักษร', 'auth.footnote': 'จุดเชื่อมต่อบริการกำหนดโดยสภาพแวดล้อมการ build ปัจจุบัน เข้าสู่ระบบเพื่อซิงค์เพื่อน ห้องสนทนา และประวัติ',
  'nav.incidents': 'ศูนย์เหตุการณ์', 'nav.outbound': 'การแจ้งเตือนเสียง', 'nav.theme': 'สลับธีม', 'connection.online': 'เชื่อมต่อแล้ว', 'connection.offline': 'ออฟไลน์', 'connection.error': 'การเชื่อมต่อผิดพลาด',
  'im.eyebrow': 'การส่งข้อความโดยตรง', 'im.title': 'IM / War Room', 'im.copy': 'เลื่อนดูข้อความและห้องสนทนาแยกกันเพื่อการทำงานร่วมกันต่อเนื่อง', 'im.directMessageEyebrow': 'ข้อความส่วนตัว', 'im.contactsEyebrow': 'ผู้ติดต่อ', 'im.groupEyebrow': 'กลุ่ม', 'im.groupMembersEyebrow': 'สมาชิกกลุ่ม', 'im.conversationEyebrow': 'ห้องสนทนา', 'common.refresh': 'รีเฟรช', 'common.friends': 'เพื่อน', 'common.newConversation': 'สร้างห้องสนทนา', 'common.close': 'ปิด', 'common.cancel': 'ยกเลิก', 'common.save': 'บันทึก', 'common.search': 'ค้นหา', 'common.loading': 'กำลังโหลด…', 'common.none': 'ไม่มี', 'common.unknownContact': 'ผู้ติดต่อที่ไม่รู้จัก',
  'im.messages': 'ข้อความ', 'im.contacts': 'ผู้ติดต่อ', 'im.groups': 'กลุ่ม', 'im.conversations': 'ห้องสนทนา', 'im.searchConversations': 'ค้นหาห้องสนทนา', 'im.noConversations': 'ยังไม่มีห้องสนทนา', 'im.startChat': 'สร้างแชตส่วนตัวเพื่อเริ่มต้น', 'im.localCache': 'เปิดใช้แคชในเครื่อง', 'im.clearCache': 'ล้าง', 'im.searchContacts': 'ค้นหาผู้ติดต่อ', 'im.myGroups': 'กลุ่มของฉัน', 'im.createGroup': 'สร้างแชตกลุ่ม', 'im.createGroupCopy': 'เชิญสมาชิกเข้าสู่พื้นที่ทำงานใหม่', 'im.searchGroups': 'ค้นหากลุ่ม', 'im.selectConversation': 'เลือกห้องสนทนา', 'im.chatEmptyCopy': 'ข้อความถูกแคชใน IndexedDB และจะซิงค์อัตโนมัติเมื่อเชื่อมต่ออีกครั้ง', 'im.startDirect': 'เริ่มแชตส่วนตัว', 'im.groupChat': 'แชตกลุ่ม', 'im.directChat': 'แชตส่วนตัว', 'im.markRead': 'ทำเครื่องหมายว่าอ่านแล้ว', 'im.moreActions': 'การทำงานเพิ่มเติม', 'im.text': 'ข้อความ', 'im.richText': 'ข้อความรูปแบบ', 'im.image': 'รูปภาพ', 'im.voice': 'เสียง', 'im.video': 'วิดีโอ', 'im.quote': 'อ้างอิง', 'im.attach': 'ไฟล์แนบ', 'im.send': 'ส่ง', 'im.composerHint': 'กด Enter เพื่อส่ง · Shift + Enter เพื่อขึ้นบรรทัดใหม่', 'im.writeMessage': 'เขียนข้อความ…', 'im.conversationDetails': 'รายละเอียดห้องสนทนา', 'im.waitConversation': 'รอการเลือกห้องสนทนา', 'im.status': 'สถานะ', 'im.messageStatus': 'สถานะข้อความ', 'im.readMessages': 'ข้อความที่อ่านแล้ว', 'im.participants': 'ผู้เข้าร่วม', 'im.currentAccount': 'บัญชีปัจจุบัน', 'im.contact': 'ผู้ติดต่อ', 'im.secureFooter': 'RiskMesh ปกป้องการสื่อสารแบบ end-to-end', 'im.contactDetails': 'รายละเอียดผู้ติดต่อ', 'im.groupDetails': 'รายละเอียดกลุ่ม', 'im.contactsTitle': 'เพื่อนและผู้ติดต่อ', 'im.contactsCopy': 'ค้นหาบัญชีจริง แล้วเริ่มแชตส่วนตัวผ่าน WebSocket', 'im.searchUserPlaceholder': 'ค้นหาชื่อผู้ใช้หรือชื่อที่แสดง', 'im.myFriends': 'เพื่อนของฉัน', 'im.groupName': 'ชื่อกลุ่ม', 'im.groupNamePlaceholder': 'เช่น Risk Team', 'im.groupDescription': 'คำอธิบายกลุ่ม', 'im.groupDescriptionPlaceholder': 'วัตถุประสงค์และคำอธิบาย', 'im.selectContacts': 'เลือกผู้ติดต่อ', 'im.createGroupSubmit': 'สร้างกลุ่ม', 'im.inviteMembers': 'เชิญสมาชิก', 'im.addMembers': 'เพิ่มสมาชิก', 'im.groupMembers': 'สมาชิกกลุ่ม', 'im.groupSettings': 'ตั้งค่ากลุ่ม', 'im.leaveGroup': 'ออกจากกลุ่ม',
  'incident.eyebrow': 'การปฏิบัติการความเสี่ยง', 'incident.title': 'ศูนย์เหตุการณ์', 'incident.copy': 'ตรวจสอบเหตุการณ์ความเสี่ยง ดูผลกระทบ และยืนยันเหตุการณ์ที่คุณกำลังจัดการ', 'incident.status': 'สถานะ', 'incident.all': 'เหตุการณ์ทั้งหมด', 'incident.triggered': 'ทริกเกอร์แล้ว', 'incident.acknowledged': 'ยืนยันแล้ว', 'incident.investigating': 'กำลังตรวจสอบ', 'incident.mitigating': 'กำลังบรรเทา', 'incident.monitoring': 'กำลังติดตาม', 'incident.resolved': 'แก้ไขแล้ว', 'incident.closed': 'ปิดแล้ว', 'incident.refresh': 'รีเฟรช', 'incident.active': 'เหตุการณ์ที่ใช้งานอยู่', 'incident.needsAttention': 'ต้องให้ความสนใจ', 'incident.critical': 'P1 วิกฤต', 'incident.highestPriority': 'ความสำคัญสูงสุด', 'incident.freshness': 'ความใหม่ของข้อมูล', 'incident.incidents': 'เหตุการณ์', 'incident.notSynced': 'ยังไม่ซิงค์', 'incident.updated': 'อัปเดต {time}', 'incident.sorted': 'เรียงตามการอัปเดตล่าสุด', 'incident.loading': 'กำลังโหลด…', 'incident.noFound': 'ไม่พบเหตุการณ์', 'incident.newAppear': 'เหตุการณ์ใหม่จะแสดงที่นี่โดยอัตโนมัติ', 'incident.select': 'เลือกเหตุการณ์', 'incident.selectCopy': 'เลือกเหตุการณ์เพื่อดูบริบทและยืนยันการรับทราบ', 'incident.details': 'รายละเอียดเหตุการณ์', 'incident.acknowledge': 'ยืนยันการรับทราบ', 'incident.acknowledgedButton': 'ยืนยันแล้ว', 'incident.origin': 'ต้นทาง', 'incident.class': 'ประเภท', 'incident.scope': 'ขอบเขต', 'incident.subjectUser': 'ผู้ใช้ที่เกี่ยวข้อง', 'incident.notUserSpecific': 'ไม่เจาะจงผู้ใช้', 'incident.impact': 'ผลกระทบ', 'incident.escalation': 'ขั้นการยกระดับ', 'incident.acknowledgement': 'การรับทราบ', 'incident.notAcknowledged': 'ยังไม่ได้รับทราบ', 'incident.ackBy': 'รับทราบโดย {user} · {time}', 'incident.signals': 'สัญญาณที่เกี่ยวข้อง', 'incident.events': 'เหตุการณ์ที่เกี่ยวข้อง', 'incident.none': 'ไม่มี', 'incident.notStarted': 'ยังไม่เริ่ม', 'incident.noImpact': 'ไม่มีตัวชี้วัดผลกระทบ', 'incident.score': 'คะแนน {value}', 'incident.exposure': 'มูลค่าความเสี่ยง ${value}', 'incident.margin': 'มาร์จิน {value}', 'incident.system': 'ระบบ', 'incident.info': 'ข้อมูล', 'incident.p1': 'P1 · วิกฤต', 'incident.p2': 'P2 · สูง', 'incident.p3': 'P3 · ต่ำ', 'incident.unknown': 'ไม่ทราบ',
  'account.title': 'ข้อมูลบัญชี', 'account.eyebrow': 'บัญชี', 'account.copy': 'บัญชี เพื่อน และแคชข้อความจะเก็บไว้ในอุปกรณ์นี้ จุดเชื่อมต่อบริการมาจากสภาพแวดล้อมการ build', 'account.displayName': 'ชื่อที่แสดง', 'account.userId': 'รหัสผู้ใช้', 'account.logout': 'ออกจากระบบ', 'account.close': 'ปิด', 'account.clearConfirm': 'แคชข้อความในเครื่องจะโหลดใหม่จากบริการได้ ต้องการดำเนินการต่อหรือไม่', 'account.cacheCleared': 'ล้างแคชในเครื่องแล้ว', 'common.error': 'การทำงานล้มเหลว', 'common.searching': 'กำลังค้นหา…', 'common.searchFailed': 'ค้นหาไม่สำเร็จ', 'common.noFriends': 'ยังไม่มีเพื่อน ค้นหาและเพิ่มบัญชีเพื่อเริ่มแชต', 'common.noContacts': 'ยังไม่มีผู้ติดต่อ ค้นหาบัญชีก่อน', 'common.noGroups': 'ยังไม่มีกลุ่ม สร้างกลุ่มเพื่อเริ่มทำงานร่วมกัน', 'common.noGroupDescription': 'ไม่มีคำอธิบายกลุ่ม', 'common.noAnnouncement': 'ไม่มีประกาศ', 'common.noLatestMessage': 'ไม่มีข้อความล่าสุด', 'common.currentAccount': 'บัญชีปัจจุบัน', 'common.addFriend': 'เพิ่มเพื่อน', 'common.added': 'เพิ่มแล้ว', 'common.openChat': 'เปิดแชต', 'common.viewDetails': 'ดูรายละเอียด', 'common.sendMessage': 'ส่งข้อความ', 'common.remark': 'หมายเหตุ', 'common.saveRemark': 'บันทึกหมายเหตุ', 'common.group': 'กลุ่ม', 'common.owner': 'เจ้าของ', 'common.admin': 'ผู้ดูแล', 'common.member': 'สมาชิก',
  'message.loading': 'กำลังโหลดข้อความ…', 'message.empty': 'นี่คือห้องสนทนาใหม่ ส่งข้อความแรกได้เลย', 'message.me': 'ฉัน', 'message.retracted': 'ข้อความนี้ถูกเรียกคืนแล้ว', 'message.recall': 'เรียกคืน', 'message.quote': 'อ้างอิง', 'message.confirmRecall': 'ต้องการเรียกคืนข้อความนี้หรือไม่', 'message.attachmentUnavailable': 'ไฟล์แนบจะเปิดใช้หลังเชื่อมต่อ object storage', 'message.writeText': 'เขียนข้อความ…', 'message.writeRichText': 'ใส่ข้อความรูปแบบ…', 'message.writeImage': 'ใส่ URL รูปภาพ…', 'message.writeVoice': 'ใส่ URL เสียง…', 'message.writeVideo': 'ใส่ URL วิดีโอ…', 'message.writeQuote': 'เลือกข้อความเพื่ออ้างอิง แล้วเพิ่มบริบท…', 'message.mediaUrl': 'ข้อความสื่อต้องใช้ URL http หรือ https', 'message.selectQuote': 'เลือกอ้างอิงจากข้อความก่อน', 'message.serverRejected': 'เซิร์ฟเวอร์ปฏิเสธข้อความ', 'message.readFailed': 'ทำเครื่องหมายว่าอ่านแล้วไม่สำเร็จ: {error}', 'message.retractFailed': 'เรียกคืนไม่สำเร็จ: {error}', 'message.newMessage': '{user} ส่งข้อความใหม่', 'message.status.retrying': 'กำลังลองใหม่', 'message.status.retracted': 'เรียกคืนแล้ว', 'message.status.failed': 'ส่งไม่สำเร็จ', 'message.status.sending': 'กำลังส่ง', 'message.status.read': 'อ่านแล้ว', 'message.status.sent': 'ส่งถึงแล้ว', 'message.type.MESSAGE': 'ข้อความ',
  'toast.refreshing': 'กำลังรีเฟรชห้องสนทนา…', 'toast.refreshed': 'รีเฟรชห้องสนทนาแล้ว', 'toast.offline': 'เชื่อมต่อบริการไม่ได้: {error}', 'toast.cacheMode': 'กำลังแสดงแคชในเครื่อง จะซิงค์เมื่อเชื่อมต่ออีกครั้ง', 'toast.moreLoadFailed': 'โหลดห้องสนทนาเพิ่มเติมไม่สำเร็จ: {error}', 'toast.createConversationFailed': 'สร้างห้องสนทนาไม่สำเร็จ: {error}', 'toast.friendsLoadFailed': 'โหลดเพื่อนไม่สำเร็จ: {error}', 'toast.contactsLoadFailed': 'โหลดผู้ติดต่อเพิ่มเติมไม่สำเร็จ: {error}', 'toast.addFriendFailed': 'เพิ่มเพื่อนไม่สำเร็จ: {error}', 'toast.remarkSaved': 'บันทึกหมายเหตุผู้ติดต่อแล้ว', 'toast.remarkSaveFailed': 'บันทึกหมายเหตุไม่สำเร็จ: {error}', 'toast.groupsLoadFailed': 'โหลดกลุ่มไม่สำเร็จ: {error}', 'toast.groupCreated': 'สร้างกลุ่มแล้ว', 'toast.groupCreateFailed': 'สร้างกลุ่มไม่สำเร็จ: {error}', 'toast.membersAdded': 'เพิ่มสมาชิกแล้ว', 'toast.addMembersFailed': 'เพิ่มสมาชิกไม่สำเร็จ: {error}', 'toast.groupUpdated': 'อัปเดตกลุ่มแล้ว', 'toast.groupUpdateFailed': 'อัปเดตกลุ่มไม่สำเร็จ: {error}', 'toast.groupDetailsFailed': 'โหลดรายละเอียดกลุ่มไม่สำเร็จ: {error}', 'toast.openGroupFailed': 'เปิดแชตกลุ่มไม่สำเร็จ: {error}', 'toast.leftGroup': 'ออกจากกลุ่มแล้ว', 'toast.leaveGroupFailed': 'ออกจากกลุ่มไม่สำเร็จ: {error}', 'toast.incidentAcknowledged': 'ยืนยันเหตุการณ์แล้ว', 'toast.incidentLoadFailed': 'โหลดเหตุการณ์ไม่สำเร็จ: {error}', 'auth.error': 'การยืนยันตัวตนล้มเหลว โปรดตรวจสอบบริการและข้อมูลบัญชี', 'auth.missingIdentity': 'การตอบกลับการเข้าสู่ระบบไม่มีข้อมูลผู้ใช้', 'auth.connectionFailed': 'การเชื่อมต่อข้อความแบบเรียลไทม์ล้มเหลว ระบบจะลองใหม่อัตโนมัติ', 'auth.initFailed': 'เริ่มต้นข้อมูลบางส่วนไม่สำเร็จ โปรดลองรีเฟรชภายหลัง', 'group.namePrompt': 'ชื่อกลุ่ม', 'group.announcementPrompt': 'ประกาศ', 'group.confirmLeave': 'ต้องการออกจากกลุ่มนี้หรือไม่', 'group.noInvitees': 'ไม่มีผู้ติดต่อใหม่ให้เชิญ', 'group.addContactsFirst': 'เพิ่มผู้ติดต่อก่อน', 'group.loading': 'กำลังโหลดกลุ่ม…'
}

Object.assign(CATALOGS.th, {
  'incident.venue': 'สถานที่', 'incident.instrument': 'ตราสาร', 'incident.portfolio': 'พอร์ตการลงทุน', 'incident.service': 'บริการ',
  'incident.detected': 'ตรวจพบแล้ว', 'incident.suppressed': 'ระงับแล้ว', 'incident.cancelled': 'ยกเลิกแล้ว',
  'message.previewRetracted': 'เรียกคืนข้อความแล้ว',
  'message.type.SYSTEM_NOTICE': 'ประกาศระบบ', 'message.type.FRIEND_REQUEST': 'คำขอเป็นเพื่อน', 'message.type.FRIEND_ACCEPTED': 'รับคำขอเป็นเพื่อนแล้ว', 'message.type.SYSTEM_NOTIFICATION': 'การแจ้งเตือนระบบ',
  'toast.incidentAckFailed': 'ยืนยันเหตุการณ์ไม่สำเร็จ: {error}',
  'message.invalidSkipped': 'ข้ามข้อความที่ไม่ถูกต้องและกำลังซิงค์อัตโนมัติ',
  'message.transportRecovered': 'ช่องข้อความได้รับข้อมูลผิดรูปแบบ ระบบกำลังกู้คืนอัตโนมัติ',
  'message.historyFailed': 'โหลดประวัติข้อความไม่สำเร็จ: {error}',
  'message.savedRetrying': 'บันทึกข้อความแล้ว กำลังรอลองใหม่', 'message.status.received': 'ได้รับแล้ว',
  'api.requestFailed': 'คำขอล้มเหลว ({status})', 'api.messageParseFailed': 'แยกวิเคราะห์ข้อความไม่สำเร็จ: {error}', 'api.websocketFailed': 'การเชื่อมต่อ WebSocket ล้มเหลว', 'api.imOperationFailed': 'การทำงานของ IM ล้มเหลว', 'api.notConnected': 'ยังไม่ได้เชื่อมต่อ WebSocket',
  'message.insertEmoji': 'แทรกอีโมจิ'
})

const storedLocale = typeof localStorage === 'undefined' ? '' : localStorage.getItem(LOCALE_STORAGE_KEY)
if (CATALOGS[storedLocale]) currentLocale = storedLocale

export function getLocale() {
  return currentLocale
}

export function setLocale(value) {
  const next = CATALOGS[value] ? value : 'zh-CN'
  currentLocale = next
  if (typeof localStorage !== 'undefined') localStorage.setItem(LOCALE_STORAGE_KEY, next)
  return next
}

export function t(key, variables = {}) {
  const locale = getLocale()
  const value = CATALOGS[locale][key] || CATALOGS.en[key] || key
  return String(value).replace(/\{(\w+)\}/g, (_, name) => variables[name] === undefined ? `{${name}}` : String(variables[name]))
}

export function localeDate(value, options = {}) {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return new Intl.DateTimeFormat(getLocale(), options).format(date)
}

export function localeNumber(value, options = {}) {
  return new Intl.NumberFormat(getLocale(), options).format(value)
}

function setTextPreservingChildren(element, value) {
  const textNode = [...element.childNodes].find((node) => node.nodeType === 3 && node.nodeValue.trim())
  if (textNode) textNode.nodeValue = value
  else element.textContent = value
}

const TEXT_TARGETS = {
  '#auth-screen .auth-brand span': 'brand.subtitle', '#auth-screen .eyebrow': 'auth.eyebrow', '#auth-title': 'auth.loginTitle', '#auth-copy': 'auth.loginCopy',
  '#auth-login-mode': 'auth.login', '#auth-register-mode': 'auth.register', '#auth-form label:nth-of-type(1)': 'auth.username', '#auth-display-name-row': 'auth.displayName', '#auth-form label:nth-of-type(3)': 'auth.password', '#auth-submit': 'auth.login', '#auth-screen .auth-footnote': 'auth.footnote',
  '#app-topbar .brand span': 'brand.console', '#nav-im': 'nav.im', '#nav-incidents': 'nav.incidents', '#app-topbar .nav button:nth-child(3)': 'nav.outbound',
  '#im-page-heading .eyebrow': 'im.eyebrow', '#im-page-heading h1': 'im.title', '#im-page-heading .heading-copy': 'im.copy', '#refresh-button': 'common.refresh', '#manage-friends': 'common.friends', '#new-conversation': 'common.newConversation',
  '#im-tab-chats': 'im.messages', '#im-tab-contacts': 'im.contacts', '#im-tab-groups': 'im.groups', '#conversation-pane-chats .panel-top strong': 'im.conversations', '#conversation-search': 'im.searchConversations', '#conversation-pane-chats .section-label': 'im.direct', '#conversation-empty strong': 'im.noConversations', '#conversation-empty span': 'im.startChat', '#empty-new-conversation': 'common.newConversation', '#clear-cache': 'im.clearCache',
  '#contacts-pane .panel-top strong': 'im.contacts', '#groups-pane .panel-top strong': 'im.groups', '#create-group-button b': 'im.createGroup', '#create-group-button small': 'im.createGroupCopy', '#groups-pane .section-label': 'im.myGroups',
  '#chat-empty h2': 'im.selectConversation', '#chat-empty p': 'im.chatEmptyCopy', '#empty-start': 'im.startDirect', '#directory-detail-eyebrow': 'im.contact', '#directory-detail-title': 'im.contactDetails', '.detail-panel > .detail-heading .eyebrow': 'im.conversationEyebrow', '.detail-panel > .detail-heading strong': 'im.conversationDetails', '#detail-id': 'im.waitConversation', '#detail-account': 'im.normal', '#detail-presence': 'connection.offline', '#member-me': 'message.me',
  '#incident-center > .incident-heading .eyebrow': 'incident.eyebrow', '#incident-center-title': 'incident.title', '#incident-center > .incident-heading .heading-copy': 'incident.copy', '#incident-center .incident-filter': 'incident.status', '#incident-refresh': 'incident.refresh',
  '#incident-detail-empty strong': 'incident.select', '#incident-detail-empty span': 'incident.selectCopy', '#incident-detail-ack': 'incident.acknowledge',
  '#settings-title': 'account.title', '#settings-modal .eyebrow': 'account.eyebrow', '#settings-modal .modal-copy': 'account.copy', '#settings-modal .account-summary div:nth-child(1) span': 'account.displayName', '#settings-modal .account-summary div:nth-child(2) span': 'account.userId', '#logout-button': 'account.logout', '#cancel-settings': 'account.close',
  '#new-conversation-modal .eyebrow': 'im.directMessageEyebrow', '#new-conversation-form label': 'im.recipientUserId', '#friends-modal .eyebrow': 'im.contactsEyebrow', '#group-modal .eyebrow': 'im.groupEyebrow', '#group-form label:nth-of-type(1)': 'im.groupName', '#group-form label:nth-of-type(2)': 'im.groupDescription', '#group-invite-modal .eyebrow': 'im.groupMembersEyebrow',
  '#new-title': 'im.newConversation', '#cancel-new-conversation': 'common.cancel', '#new-conversation-form button[type="submit"]': 'im.openConversation', '#friends-title': 'im.contactsTitle', '#friends-modal .modal-copy': 'im.contactsCopy', '#friend-search-form button': 'common.search', '#friends-modal .section-label': 'im.myFriends',
  '#group-modal-title': 'im.createGroup', '#group-form .section-label': 'im.selectContacts', '#cancel-group-modal': 'common.cancel', '#group-form button[type="submit"]': 'im.createGroupSubmit', '#group-invite-title': 'im.inviteMembers', '#cancel-group-invite': 'common.cancel', '#group-invite-form button[type="submit"]': 'im.addMembers',
  '#connection-status span:last-child': 'connection.offline', '#conversation-pane-chats .storage-note > span:nth-child(2)': 'im.localCache', '#chat-subtitle': 'im.directChat', '#peer-presence': 'connection.online', '#reply-banner > span': 'im.quoteMessage', '.composer-hint': 'im.composerHint',
  '.detail-profile + .detail-block .detail-label': 'im.status', '.detail-profile + .detail-block + .detail-block .detail-label': 'im.messageStatus', '.detail-profile + .detail-block + .detail-block + .detail-block .detail-label': 'im.participants', '.detail-profile + .detail-block + .detail-block .read-summary span': 'im.readMessages', '.detail-profile + .detail-block + .detail-block + .detail-block .member-row:nth-child(2) .member-role': 'im.currentAccount', '.detail-profile + .detail-block + .detail-block + .detail-block .member-row:nth-child(3) .member-role': 'im.contact', '.detail-footer span:last-child': 'im.secureFooter',
  '.incident-summary-card:nth-child(1) > span': 'incident.active', '.incident-summary-card:nth-child(1) > small': 'incident.needsAttention', '.incident-summary-card:nth-child(2) > span': 'incident.critical', '.incident-summary-card:nth-child(2) > small': 'incident.highestPriority', '.incident-summary-card:nth-child(3) > span': 'incident.freshness', '.incident-panel-heading strong': 'incident.incidents', '.incident-panel-heading > div > span': 'incident.sorted', '#incident-loading': 'incident.loading', '#incident-list-empty strong': 'incident.noFound', '#incident-list-empty span': 'incident.newAppear', '#incident-detail-content .incident-detail-header .eyebrow': 'incident.eyebrow', '#incident-detail-content > .incident-detail-block:nth-child(5) .incident-detail-label': 'incident.acknowledgement', '#incident-detail-content > .incident-detail-block:nth-child(6) .incident-detail-label': 'incident.signals', '#incident-detail-content > .incident-detail-block:nth-child(7) .incident-detail-label': 'incident.events', '#incident-detail-content > .incident-detail-block:nth-child(5) > p': 'incident.notAcknowledged', '#incident-detail-content > .incident-detail-block:nth-child(6) > p': 'incident.none', '#incident-detail-content > .incident-detail-block:nth-child(7) > p': 'incident.none',
  '.incident-detail-grid > div:nth-child(1) > span': 'incident.origin', '.incident-detail-grid > div:nth-child(2) > span': 'incident.class', '.incident-detail-grid > div:nth-child(3) > span': 'incident.scope', '.incident-detail-grid > div:nth-child(4) > span': 'incident.subjectUser', '.incident-detail-grid > div:nth-child(5) > span': 'incident.impact', '.incident-detail-grid > div:nth-child(6) > span': 'incident.escalation'
}

const ATTRIBUTE_TARGETS = {
  '#auth-username': ['placeholder', 'auth.usernamePlaceholder'], '#auth-display-name': ['placeholder', 'auth.displayNamePlaceholder'], '#auth-password': ['placeholder', 'auth.passwordPlaceholder'],
  '#conversation-search': ['placeholder', 'im.searchConversations'], '#contacts-search': ['placeholder', 'im.searchContacts'], '#groups-search': ['placeholder', 'im.searchGroups'], '#message-input': ['placeholder', 'im.writeMessage'], '#friend-search-input': ['placeholder', 'im.searchUserPlaceholder'], '#group-name': ['placeholder', 'im.groupNamePlaceholder'], '#group-description': ['placeholder', 'im.groupDescriptionPlaceholder'], '#new-conversation-form input': ['placeholder', 'im.recipientPlaceholder'],
  '#theme-toggle': ['title', 'nav.theme'], '#mark-read': ['title', 'im.markRead'], '#attach-button': ['title', 'im.attach'], '#send-button': ['title', 'im.send'], '#clear-cache': ['title', 'im.clearCache'], '#locale-select': ['aria-label', 'language.label'], '#auth-locale-select': ['aria-label', 'language.label'], '.im-tabs': ['aria-label', 'im.navigation'], '#conversation-search': ['aria-label', 'im.searchConversations'], '#contacts-pane': ['aria-label', 'im.contacts'], '#groups-pane': ['aria-label', 'im.groups'], '.incident-list-panel': ['aria-label', 'incident.incidents'], '.incident-detail-panel': ['aria-label', 'incident.details'],
  '#message-type': ['aria-label', 'im.messageType']
}

const OPTION_TARGETS = {
  '#message-type option[value="TEXT"]': 'im.text', '#message-type option[value="RICH_TEXT"]': 'im.richText', '#message-type option[value="IMAGE"]': 'im.image', '#message-type option[value="VOICE"]': 'im.voice', '#message-type option[value="VIDEO"]': 'im.video', '#message-type option[value="QUOTE"]': 'im.quote',
  '#incident-status-filter option[value=""]': 'incident.all', '#incident-status-filter option[value="TRIGGERED"]': 'incident.triggered', '#incident-status-filter option[value="ACKNOWLEDGED"]': 'incident.acknowledged', '#incident-status-filter option[value="INVESTIGATING"]': 'incident.investigating', '#incident-status-filter option[value="MITIGATING"]': 'incident.mitigating', '#incident-status-filter option[value="MONITORING"]': 'incident.monitoring', '#incident-status-filter option[value="RESOLVED"]': 'incident.resolved', '#incident-status-filter option[value="CLOSED"]': 'incident.closed'
}

export function applyTranslations(documentRef = document) {
  for (const [selector, key] of Object.entries(TEXT_TARGETS)) {
    for (const element of documentRef.querySelectorAll(selector)) setTextPreservingChildren(element, t(key))
  }
  for (const [selector, [attribute, key]] of Object.entries(ATTRIBUTE_TARGETS)) {
    for (const element of documentRef.querySelectorAll(selector)) element.setAttribute(attribute, t(key))
  }
  for (const [selector, key] of Object.entries(OPTION_TARGETS)) {
    for (const element of documentRef.querySelectorAll(selector)) element.textContent = t(key)
  }
  const status = documentRef.querySelector('#connection-status span:last-child')
  if (status) status.textContent = t('connection.offline')
  const language = documentRef.documentElement
  if (language) language.lang = getLocale() === 'zh-CN' ? 'zh-CN' : getLocale() === 'th' ? 'th' : 'en'
  if (documentRef.title !== undefined) documentRef.title = t('app.title')
  const select = documentRef.getElementById('locale-select')
  if (select) select.value = getLocale()
}
