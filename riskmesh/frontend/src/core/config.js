import { BUILD_CONFIG } from '../env.js'

export { BUILD_CONFIG }

export const CONVERSATION_SYNC_INTERVAL_MS = 3000
// History is paged from the newest sequence backward. Keep the first render
// bounded for normal and notification messages alike.
export const MESSAGE_PAGE_SIZE = 20

export const DEFAULT_CONFIG = {
  ...BUILD_CONFIG,
  actorUserId: '',
  username: '',
  displayName: '',
  accessToken: ''
}

export function mergeConfig(...values) {
  const result = { ...DEFAULT_CONFIG }
  for (const value of values) {
    if (!value) continue
    for (const key of ['actorUserId', 'username', 'displayName', 'accessToken']) {
      if (key in value) result[key] = value[key] || ''
    }
  }
  return result
}
