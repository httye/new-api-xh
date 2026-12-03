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
export type RiskStats = {
  today_events: number
  active_controls: number
  pending_appeals: number
  released_total: number
  scanned_minutes: number
}

export type RiskNotice = {
  id: number
  username: string
  reason: string
  status: number
  created_at: number
  released_at: number
}

export type RiskEvent = {
  id: number
  user_id?: number
  type: string
  ip?: string
  detail: string
  count: number
  created_at: number
}

export type RiskControl = {
  id: number
  user_id: number
  username: string
  source: string
  reason: string
  status: number
  ip: string
  created_at: number
  released_at: number
  appeal_reason: string
  appealed_at: number
  review_note: string
}

export type RiskBoard = {
  stats: RiskStats
  notices: RiskNotice[]
  events: RiskEvent[]
  rules: {
    user_per_minute: number
    ip_per_minute: number
    auto_control: boolean
    scan_enabled: boolean
    scan_interval: number
  }
}
