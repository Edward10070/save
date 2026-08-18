import { messagePreview } from './core/message-preview.js'

const DB_NAME = 'riskmesh-im'
const DB_VERSION = 7
const MESSAGE_PARTITION_SIZE = 32

let databasePromise

function openDatabase() {
  if (databasePromise) return databasePromise
  databasePromise = new Promise((resolve, reject) => {
    let settled = false
    const request = indexedDB.open(DB_NAME, DB_VERSION)
    const fail = (error) => {
      if (settled) return
      settled = true
      reject(error)
    }
    request.onerror = () => fail(request.error || new Error('IndexedDB unavailable'))
    request.onblocked = () => fail(new Error('IndexedDB upgrade is blocked by another RiskMesh window'))
    request.onsuccess = () => {
      const database = request.result
      database.onversionchange = () => database.close()
      if (settled) {
        database.close()
        return
      }
      settled = true
      resolve(database)
    }
    request.onupgradeneeded = () => {
      const database = request.result
      const upgradeTransaction = request.transaction
      const oldVersion = request.oldVersion
      const conversations = database.objectStoreNames.contains('conversations')
        ? upgradeTransaction.objectStore('conversations')
        : database.createObjectStore('conversations', { keyPath: 'key' })
      for (const indexName of Array.from(conversations.indexNames)) {
        if (!['actorUser', 'updatedAt', 'actorUpdatedAt'].includes(indexName)) conversations.deleteIndex(indexName)
      }
      if (!conversations.indexNames.contains('actorUser')) conversations.createIndex('actorUser', 'actorUserId', { unique: false })
      if (!conversations.indexNames.contains('updatedAt')) conversations.createIndex('updatedAt', 'updatedAt', { unique: false })
      if (!conversations.indexNames.contains('actorUpdatedAt')) conversations.createIndex('actorUpdatedAt', ['actorUserId', 'updatedAt', 'conversationId'], { unique: false })

      const messages = database.objectStoreNames.contains('messages')
        ? upgradeTransaction.objectStore('messages')
        : database.createObjectStore('messages', { keyPath: 'key' })
      if (!messages.indexNames.contains('conversationKey')) messages.createIndex('conversationKey', 'conversationKey', { unique: false })
      if (!messages.indexNames.contains('clientMessageId')) messages.createIndex('clientMessageId', 'clientMessageId', { unique: false })
      if (!messages.indexNames.contains('serverSeq')) messages.createIndex('serverSeq', ['conversationKey', 'serverSeq'], { unique: false })

      const messageBuckets = database.objectStoreNames.contains('messageBuckets')
        ? upgradeTransaction.objectStore('messageBuckets')
        : database.createObjectStore('messageBuckets', { keyPath: 'key' })
      if (!messageBuckets.indexNames.contains('conversationKey')) messageBuckets.createIndex('conversationKey', 'conversationKey', { unique: false })
      if (!messageBuckets.indexNames.contains('partition')) messageBuckets.createIndex('partition', ['conversationKey', 'partition'], { unique: false })

      if (!database.objectStoreNames.contains('readCursors')) database.createObjectStore('readCursors', { keyPath: 'key' })
      const outbox = database.objectStoreNames.contains('outbox')
        ? upgradeTransaction.objectStore('outbox')
        : database.createObjectStore('outbox', { keyPath: 'key' })
      if (!outbox.indexNames.contains('actorUser')) outbox.createIndex('actorUser', 'actorUserId', { unique: false })
      if (!database.objectStoreNames.contains('settings')) database.createObjectStore('settings', { keyPath: 'key' })
      const friends = database.objectStoreNames.contains('friends')
        ? upgradeTransaction.objectStore('friends')
        : database.createObjectStore('friends', { keyPath: 'key' })
      for (const indexName of Array.from(friends.indexNames)) {
        if (indexName !== 'actorUser') friends.deleteIndex(indexName)
      }
      if (!friends.indexNames.contains('actorUser')) friends.createIndex('actorUser', 'actorUserId', { unique: false })

      // v5 resets the cache schema so records from the previous identity model
      // cannot be reused.
      if (oldVersion < 5) {
        for (const store of [conversations, messages, messageBuckets, upgradeTransaction.objectStore('readCursors'), outbox, upgradeTransaction.objectStore('settings'), friends]) store.clear()
      }
    }
  })
  return databasePromise
}

function transaction(storeNames, mode, action) {
  return openDatabase().then((database) => new Promise((resolve, reject) => {
    const transactionValue = database.transaction(storeNames, mode)
    const stores = Object.fromEntries(storeNames.map((name) => [name, transactionValue.objectStore(name)]))
    let result
    transactionValue.oncomplete = () => resolve(result)
    transactionValue.onerror = () => reject(transactionValue.error || new Error('IndexedDB transaction failed'))
    transactionValue.onabort = () => reject(transactionValue.error || new Error('IndexedDB transaction aborted'))
    Promise.resolve(action(stores)).then((value) => { result = value }).catch((error) => {
      try { transactionValue.abort() } catch {}
      reject(error)
    })
  }))
}

function requestValue(request) {
  return new Promise((resolve, reject) => {
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error || new Error('IndexedDB request failed'))
  })
}

export function conversationKey(conversationId) {
  return String(conversationId || '')
}

export function messageKey(conversationId, messageId) {
  return `${conversationKey(conversationId)}:${messageId}`
}

export async function putConversation(value, actorUserId) {
  return transaction(['conversations', 'messageBuckets'], 'readwrite', async ({ conversations, messageBuckets }) => {
    const key = conversationKey(value.conversationId)
    const existing = await requestValue(conversations.get(key))
    const legacyMessages = Array.isArray(value.messages) ? value.messages : (existing?.messages || [])
    const record = {
      ...existing,
      ...value,
      key,
      actorUserId: actorUserId || value.actorUserId || existing?.actorUserId,
      updatedAt: value.updatedAt || existing?.updatedAt || new Date().toISOString()
    }
    delete record.messages
    const bucketCache = new Map()
    for (const message of legacyMessages) await putMessageInBucket(messageBuckets, toMessageRecord(message), bucketCache)
    return requestValue(conversations.put(record))
  })
}

export async function getConversation(conversationId) {
  return transaction(['conversations'], 'readonly', ({ conversations }) => requestValue(conversations.get(conversationKey(conversationId))))
}

export async function listConversations(actorUserId, { cursor = null, limit = 50 } = {}) {
  return transaction(['conversations'], 'readonly', ({ conversations }) => new Promise((resolve, reject) => {
    const size = Math.max(1, Math.min(Number(limit) || 50, 100))
    const index = conversations.index('actorUpdatedAt')
    const lower = [actorUserId, '', '']
    const upper = cursor?.updatedAt
      ? [actorUserId, cursor.updatedAt, cursor.conversationId || '\uffff']
      : [actorUserId, '\uffff', '\uffff']
    const range = IDBKeyRange.bound(lower, upper, false, Boolean(cursor?.updatedAt))
    const items = []
    const request = index.openCursor(range, 'prev')
    request.onerror = () => reject(request.error || new Error('IndexedDB cursor failed'))
    request.onsuccess = () => {
      const current = request.result
      if (!current || items.length >= size + 1) {
        const pageItems = items.slice(0, size)
        const last = pageItems[pageItems.length - 1]
        resolve({
          items: pageItems,
          nextCursor: items.length > size && last ? { updatedAt: last.updatedAt, conversationId: last.conversationId } : null
        })
        return
      }
      items.push(current.value)
      current.continue()
    }
  }))
}

export async function putMessage(value) {
  const record = toMessageRecord(value)
  return transaction(['conversations', 'messageBuckets'], 'readwrite', async ({ conversations, messageBuckets }) => {
    const conversation = await requestValue(conversations.get(record.conversationKey)) || {
      key: record.conversationKey,
      conversationId: record.conversationId,
      updatedAt: record.createdAt || record.cachedAt
    }
    if (conversation.messages?.length) {
      const bucketCache = new Map()
      for (const legacyMessage of conversation.messages) await putMessageInBucket(messageBuckets, toMessageRecord(legacyMessage), bucketCache)
      await putMessageInBucket(messageBuckets, record, bucketCache)
      delete conversation.messages
    } else {
      await putMessageInBucket(messageBuckets, record, new Map())
    }
    const isLatest = !conversation.lastMessageSeq || Number(record.serverSeq || 0) >= Number(conversation.lastMessageSeq || 0)
    if (isLatest) conversation.updatedAt = record.createdAt || conversation.updatedAt || record.cachedAt
    if (isLatest && (record.serverSeq > 0 || !conversation.lastMessagePreview)) {
      conversation.lastMessagePreview = messagePreview(record)
      conversation.lastMessageType = record.type || conversation.lastMessageType
      conversation.lastMessageDeleted = Boolean(record.deleted)
      conversation.lastMessageSeq = Math.max(conversation.lastMessageSeq || 0, record.serverSeq || 0)
      conversation.lastMessageAt = record.createdAt || conversation.lastMessageAt
    }
    return requestValue(conversations.put(conversation))
  })
}

export async function putMessages(values) {
  return transaction(['conversations', 'messageBuckets'], 'readwrite', async ({ conversations, messageBuckets }) => {
    const bucketCache = new Map()
    for (const value of values) {
      const record = toMessageRecord(value)
      const conversation = await requestValue(conversations.get(record.conversationKey)) || {
        key: record.conversationKey,
        conversationId: record.conversationId,
        updatedAt: record.createdAt || record.cachedAt
      }
      if (conversation.messages?.length) {
        for (const legacyMessage of conversation.messages) await putMessageInBucket(messageBuckets, toMessageRecord(legacyMessage), bucketCache)
        delete conversation.messages
      }
      await putMessageInBucket(messageBuckets, record, bucketCache)
      const isLatest = !conversation.lastMessageSeq || Number(record.serverSeq || 0) >= Number(conversation.lastMessageSeq || 0)
      if (isLatest) conversation.updatedAt = record.createdAt || conversation.updatedAt || record.cachedAt
      if (isLatest && (record.serverSeq > 0 || !conversation.lastMessagePreview)) {
        conversation.lastMessagePreview = messagePreview(record)
        conversation.lastMessageType = record.type || conversation.lastMessageType
        conversation.lastMessageDeleted = Boolean(record.deleted)
        conversation.lastMessageSeq = Math.max(conversation.lastMessageSeq || 0, record.serverSeq || 0)
        conversation.lastMessageAt = record.createdAt || conversation.lastMessageAt
      }
      await requestValue(conversations.put(conversation))
    }
  })
}

export async function getMessages(conversationId) {
  const key = conversationKey(conversationId)
  const conversation = await transaction(['conversations'], 'readonly', ({ conversations }) => requestValue(conversations.get(key)))
  const partitioned = await transaction(['messageBuckets'], 'readonly', ({ messageBuckets }) => requestValue(messageBuckets.index('conversationKey').getAll(key)))
  if (partitioned.length) return sortStoredMessages(partitioned.flatMap((bucket) => bucket.messages || []))

  if (conversation?.messages?.length) {
    await putMessages(conversation.messages)
    return sortStoredMessages(conversation.messages)
  }

  const legacy = await transaction(['messages'], 'readonly', ({ messages }) => requestValue(messages.index('conversationKey').getAll(key)))
  if (legacy.length) {
    await putMessages(legacy)
    await deleteLegacyMessages(legacy)
  }
  return sortStoredMessages(legacy)
}

// Read only the newest/older buckets needed for the current viewport. This
// keeps a long-lived conversation from turning an IndexedDB read into an
// unbounded array allocation.
export async function getMessagesPage(conversationId, { beforeSeq = 0, limit = 50 } = {}) {
  const key = conversationKey(conversationId)
  const size = Math.max(1, Math.min(Number(limit) || 50, 100))
  const values = await transaction(['messageBuckets'], 'readonly', ({ messageBuckets }) => new Promise((resolve, reject) => {
    const upperPartition = beforeSeq > 0
      ? Math.max(0, Math.floor((Number(beforeSeq) - 2) / MESSAGE_PARTITION_SIZE))
      : Number.MAX_SAFE_INTEGER
    const range = IDBKeyRange.bound([key, 0], [key, upperPartition])
    const items = []
    const request = messageBuckets.index('partition').openCursor(range, 'prev')
    request.onerror = () => reject(request.error || new Error('IndexedDB message cursor failed'))
    request.onsuccess = () => {
      const current = request.result
      if (!current || items.length >= size) {
        resolve(items.slice(0, size))
        return
      }
      for (const message of current.value.messages || []) {
        if (beforeSeq > 0 && Number(message.serverSeq || 0) >= Number(beforeSeq)) continue
        items.push(message)
      }
      current.continue()
    }
  }))
  const sorted = sortStoredMessages(values)
  return sorted.slice(Math.max(0, sorted.length - size))
}

function mergeStoredMessages(values, record) {
  let result = Array.isArray(values) ? [...values] : []
  if (record.clientMessageId) result = result.filter((item) => item.clientMessageId !== record.clientMessageId || item.messageId === record.messageId)
  const index = result.findIndex((item) => item.messageId === record.messageId)
  if (index >= 0) result[index] = { ...result[index], ...record }
  else result.push(record)
  return sortStoredMessages(result)
}

function toMessageRecord(value) {
  const cleanValue = value || {}
  return {
    ...cleanValue,
    key: messageKey(cleanValue.conversationId, cleanValue.messageId),
    conversationKey: conversationKey(cleanValue.conversationId),
    cachedAt: cleanValue.cachedAt || new Date().toISOString()
  }
}

async function putMessageInBucket(messageBuckets, record, bucketCache) {
  const partition = messagePartitionNumber(record.serverSeq)
  const key = `${record.conversationKey}:${partition}`
  let buckets = bucketCache?.get(record.conversationKey)
  if (!buckets) {
    const values = await requestValue(messageBuckets.index('conversationKey').getAll(record.conversationKey))
    buckets = new Map(values.map((value) => [value.key, value]))
    if (bucketCache) bucketCache.set(record.conversationKey, buckets)
  }
  const bucket = buckets.get(key) || {
    key,
    conversationKey: record.conversationKey,
    conversationId: record.conversationId,
    partition,
    messages: []
  }
  for (const [bucketKey, other] of buckets) {
    if (bucketKey === key || !record.clientMessageId) continue
    const filtered = (other.messages || []).filter((item) => item.clientMessageId !== record.clientMessageId)
    if (filtered.length !== (other.messages || []).length) {
      other.messages = filtered
      await requestValue(messageBuckets.put(other))
    }
  }
  bucket.messages = mergeStoredMessages(bucket.messages, record)
  buckets.set(key, bucket)
  return requestValue(messageBuckets.put(bucket))
}

function messagePartitionNumber(serverSeq) {
  const sequence = Number(serverSeq || 0)
  return sequence > 0 ? Math.floor((sequence - 1) / MESSAGE_PARTITION_SIZE) : 0
}

async function deleteLegacyMessages(values) {
  return transaction(['messages'], 'readwrite', ({ messages }) => {
    for (const value of values) messages.delete(value.key)
  })
}

function sortStoredMessages(values) {
  return [...values].sort((a, b) => (a.serverSeq || 0) - (b.serverSeq || 0) || new Date(a.createdAt || 0) - new Date(b.createdAt || 0))
}

export async function putReadCursor(value) {
  const cleanValue = value || {}
  const key = `${cleanValue.conversationId}:${cleanValue.userId}`
  return transaction(['readCursors'], 'readwrite', ({ readCursors }) => readCursors.put({ ...cleanValue, key }))
}

export async function getReadCursor(conversationId, userId) {
  return transaction(['readCursors'], 'readonly', ({ readCursors }) => requestValue(readCursors.get(`${conversationId}:${userId}`)))
}

export async function putOutbox(value, actorUserId) {
  const message = value?.message || value
  const clientMessageId = String(value?.clientMessageId || message?.clientMessageId || '')
  if (!clientMessageId || !actorUserId) throw new Error('outbox identity is required')
  const record = {
    key: `${actorUserId}:${clientMessageId}`,
    actorUserId,
    clientMessageId,
    message,
    type: value?.type || message?.type || 'TEXT',
    payload: value?.payload || {},
    attempts: Number(value?.attempts || 0),
    nextAttemptAt: Number(value?.nextAttemptAt || 0),
    acceptedAt: value?.acceptedAt || 0,
    updatedAt: new Date().toISOString()
  }
  return transaction(['outbox'], 'readwrite', ({ outbox }) => requestValue(outbox.put(record)))
}

export async function listOutbox(actorUserId) {
  return transaction(['outbox'], 'readonly', ({ outbox }) => requestValue(outbox.index('actorUser').getAll(actorUserId)))
}

export async function deleteOutbox(clientMessageId, actorUserId) {
  if (!clientMessageId || !actorUserId) return
  return transaction(['outbox'], 'readwrite', ({ outbox }) => outbox.delete(`${actorUserId}:${clientMessageId}`))
}

export async function saveSettings(value) {
  const settings = {
    key: 'connection',
    accessToken: value?.accessToken || '',
    actorUserId: value?.actorUserId || '',
    displayName: value?.displayName || ''
  }
  return transaction(['settings'], 'readwrite', ({ settings: store }) => store.put(settings))
}

export async function loadSettings() {
  return transaction(['settings'], 'readonly', ({ settings }) => requestValue(settings.get('connection')))
}

export async function clearCache() {
  const database = await openDatabase()
  database.close()
  databasePromise = undefined
  await new Promise((resolve, reject) => {
    const request = indexedDB.deleteDatabase(DB_NAME)
    request.onsuccess = () => resolve()
    request.onerror = () => reject(request.error || new Error('IndexedDB delete failed'))
    request.onblocked = () => resolve()
  })
}

export async function putFriends(values, actorUserId) {
  return transaction(['friends'], 'readwrite', async ({ friends }) => {
    const existing = await requestValue(friends.index('actorUser').getAll(actorUserId))
    for (const value of existing) friends.delete(value.key)
    for (const value of values || []) {
      const friend = value.user || value
      if (!friend?.userId) continue
      const cleanValue = value || {}
      await requestValue(friends.put({
        ...cleanValue,
        key: `${actorUserId}:${friend.userId}`,
        actorUserId,
        user: friend,
        cachedAt: new Date().toISOString()
      }))
    }
  })
}

export async function listFriends(actorUserId) {
  return transaction(['friends'], 'readonly', async ({ friends }) => {
    const values = await requestValue(friends.index('actorUser').getAll(actorUserId))
    return values.sort((a, b) => new Date(b.addedAt || 0) - new Date(a.addedAt || 0))
  })
}
