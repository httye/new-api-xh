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
export type InvitationRewardCode = {
  id: number
  code: string
  status: number
  created_time: number
  used_time: number
  expired_time: number
  used_by_user_id: number
  used_by_username: string
  used_by_created_at: number
}

export type InvitationRewardRules = {
  enabled: boolean
  min_linuxdo_trust_level: number
  min_register_days: number
  active_window_days: number
  active_min_days: number
  code_expire_days: number
  cooldown_days: number
  max_unused: number
  require_approval: boolean
  min_token_calls: number
  token_window_days: number
}

export type RewardCondition = {
  key: string
  params?: Record<string, unknown>
}

export type InvitationRequest = {
  id: number
  user_id: number
  status: number
  reason: string
  review_note: string
  reviewed_at: number
  code: string
  created_at: number
}

export type InvitationRewardOverview = {
  success?: boolean
  message?: string
  user_id: number
  username: string
  linux_do_id: string
  linux_do_trust_level: number
  register_days: number
  checkin_days: number
  activity_days: number
  active_days: number
  eligible: boolean
  missing: string
  reward_code: string
  reward_code_status: number
  reward_granted_at: number
  rules: InvitationRewardRules
  codes: InvitationRewardCode[]
  can_claim: boolean
  claim_block_reason: string
  next_available_at: number
  unused_count: number
  token_calls: number
  token_window_days: number
  missing_conditions?: RewardCondition[]
  claim_block_key?: string
  claim_block_params?: Record<string, unknown>
  pending_request?: InvitationRequest | null
  requests: InvitationRequest[]
}
