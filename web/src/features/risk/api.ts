/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { api } from '@/lib/api'

import type { RiskBoard, RiskControl, RiskEvent } from './types'

export async function getRiskBoard() {
  return (await api.get('/api/risk/board')).data as {
    success: boolean
    data: RiskBoard
  }
}

export async function getMyRiskStatus() {
  return (await api.get('/api/risk/self')).data as {
    success: boolean
    data: { control: RiskControl | null }
  }
}

export async function submitRiskAppeal(reason: string) {
  return (await api.post('/api/risk/appeal', { reason })).data
}

export async function getRiskEvents(query: { p?: number; page_size?: number }) {
  return (await api.get('/api/risk/events', { params: query })).data as {
    success: boolean
    data: { total: number; items: RiskEvent[] }
  }
}

export async function getRiskControls(query: {
  p?: number
  page_size?: number
  status?: string
}) {
  return (await api.get('/api/risk/controls', { params: query })).data as {
    success: boolean
    data: { total: number; items: RiskControl[] }
  }
}

export async function controlRiskUser(payload: {
  user_id: number
  reason: string
}) {
  return (await api.post('/api/risk/control', payload)).data
}

export async function releaseRiskUser(payload: { id: number; note?: string }) {
  return (await api.post('/api/risk/release', payload)).data
}

export async function reviewRiskAppeal(payload: {
  id: number
  approve: boolean
  note?: string
}) {
  return (await api.post('/api/risk/appeal/review', payload)).data
}

export async function triggerRiskScan() {
  return (await api.post('/api/risk/scan')).data as {
    success: boolean
    data: { events: number; controlled: number }
  }
}

export async function getRiskSettings() {
  return (await api.get('/api/risk/settings')).data as {
    success: boolean
    data: {
      scan_enabled: boolean
      user_per_minute: number
      ip_per_minute: number
      auto_control: boolean
      scan_interval: number
    }
  }
}

export async function updateRiskOption(key: string, value: string) {
  return (await api.put('/api/option/', { key, value })).data
}
