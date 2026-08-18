import { renderIncidentCenter } from '../ui/render.js'
import { t } from '../core/i18n.js'

const INCIDENT_POLL_INTERVAL_MS = 10000

function createAckToken() {
  if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID()
  return `web-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

export class IncidentsModule {
  constructor({ state, elements, client, ui, onChange }) {
    this.state = state
    this.elements = elements
    this.client = client
    this.ui = ui
    this.onChange = onChange
    this.pollTimer = null
    this.syncPromise = null
    this.syncGeneration = 0
    this.sessionId = `web-${Date.now()}-${Math.random().toString(36).slice(2)}`
  }

  bind() {
    this.elements['incident-refresh'].addEventListener('click', () => void this.sync())
    this.elements['incident-status-filter'].addEventListener('change', (event) => {
      this.state.incidentStatusFilter = event.target.value
      void this.sync()
    })
    this.elements['incident-list'].addEventListener('click', (event) => {
      const item = event.target.closest('[data-incident-id]')
      if (!item) return
      this.select(item.dataset.incidentId)
    })
    this.elements['incident-detail-ack'].addEventListener('click', () => void this.acknowledge())
  }

  render() {
    renderIncidentCenter(this.state, this.elements)
  }

  select(incidentId) {
    if (!this.state.incidents.some((item) => item.incidentId === incidentId)) return
    this.state.incidentSelection = incidentId
    this.render()
  }

  async sync({ silent = false } = {}) {
    if (!this.state.authenticated) return
    if (this.syncPromise) return this.syncPromise
    this.state.incidentsLoading = true
    this.state.incidentsError = ''
    this.onChange()
    const generation = this.syncGeneration
    const request = (async () => {
      try {
        const page = await this.client.listIncidents({ status: this.state.incidentStatusFilter })
        if (generation !== this.syncGeneration || !this.state.authenticated) return
        const items = Array.isArray(page?.items) ? page.items : []
        this.state.incidents = items
        this.state.incidentLastSyncedAt = new Date().toISOString()
        if (!items.some((item) => item.incidentId === this.state.incidentSelection)) {
          this.state.incidentSelection = items[0]?.incidentId || null
        }
      } catch (error) {
        if (generation !== this.syncGeneration || !this.state.authenticated) return
        this.state.incidentsError = error.message || 'Unable to load incidents.'
        if (!silent) this.ui.showToast(t('toast.incidentLoadFailed', { error: this.state.incidentsError }), true)
      } finally {
        if (this.syncPromise === request) this.syncPromise = null
        if (generation !== this.syncGeneration) return
        this.state.incidentsLoading = false
        this.onChange()
      }
    })()
    this.syncPromise = request
    return request
  }

  startPolling() {
    this.stopPolling()
    this.pollTimer = setInterval(() => void this.sync({ silent: true }), INCIDENT_POLL_INTERVAL_MS)
  }

  stopPolling() {
    if (this.pollTimer) clearInterval(this.pollTimer)
    this.pollTimer = null
  }

  async acknowledge() {
    const incident = this.state.incidents.find((item) => item.incidentId === this.state.incidentSelection)
    if (!incident || !this.state.authenticated) return
    const button = this.elements['incident-detail-ack']
    button.disabled = true
    try {
      const updated = await this.client.acknowledgeIncident(incident.incidentId, {
        userId: this.state.config.actorUserId,
        channel: 'WEB',
        device: 'browser',
        sessionId: this.sessionId,
        ackToken: createAckToken()
      })
      const value = updated?.incident || updated
      if (value?.incidentId) {
        this.state.incidents = this.state.incidents.map((item) => item.incidentId === value.incidentId ? value : item)
      }
      this.ui.showToast(t('toast.incidentAcknowledged'))
      this.onChange()
    } catch (error) {
      button.disabled = false
      this.ui.showToast(t('toast.incidentAckFailed', { error: error.message || t('common.error') }), true)
    }
  }

  reset() {
    this.syncGeneration += 1
    this.syncPromise = null
    this.stopPolling()
    this.state.incidents = []
    this.state.incidentsLoading = false
    this.state.incidentsError = ''
    this.state.incidentSelection = null
    this.state.incidentStatusFilter = ''
    this.state.incidentLastSyncedAt = ''
    this.onChange()
  }
}
