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
export const INVITATION_CODE_STATUS_ENABLED = 1
export const INVITATION_CODE_STATUS_USED = 2
export const INVITATION_CODE_STATUS_DISABLED = 3

export const INVITATION_CODE_MAX_BATCH_SIZE = 100

export type InvitationCodeStatus = 1 | 2 | 3

export type InvitationCode = {
  id: number
  code: string
  status: InvitationCodeStatus
  note: string
  created_by: number
  used_by_user_id: number
  created_time: number
  used_time: number
  expired_time: number
  source?: string
  granted_to_user_id?: number
}

// 达标自动发放规则（对应 InvitationReward* 选项）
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

// 单个用户的达标状态（管理端列表行）
export type InvitationRewardRow = {
  user_id: number
  username: string
  email: string
  role: number
  status: number
  linux_do_id: string
  linux_do_trust_level: number
  register_time: number
  register_days: number
  checkin_days: number
  activity_days: number
  active_days: number
  token_calls: number
  token_window_days: number
  missing_conditions?: { key: string; params?: Record<string, unknown> }[]
  eligible: boolean
  missing: string
  reward_code: string
  reward_code_status: number
  reward_granted_at: number
}

export type InvitationRewardList = {
  page: number
  page_size: number
  total: number
  items: InvitationRewardRow[]
  rules: InvitationRewardRules
}

export type InvitationRewardCheckResult = {
  checked: number
  granted: { user_id: number; username: string; code: string }[]
}

// 用户提交的邀请码申请单（管理员审批）
export type InvitationRequestRow = {
  id: number
  user_id: number
  status: number
  reason: string
  review_note: string
  reviewed_by: number
  reviewed_at: number
  code_id: number
  code: string
  created_at: number
  username: string
  email: string
  linux_do_id: string
  linux_do_trust_level: number
  register_days: number
  active_days: number
  token_calls: number
  token_window_days: number
  missing_conditions?: { key: string; params?: Record<string, unknown> }[]
}

export type InvitationRequestList = {
  page: number
  page_size: number
  total: number
  pending: number
  items: InvitationRequestRow[]
}

// 申请单状态：1 待审 2 已通过 3 已拒绝
export const INVITATION_REQUEST_STATUS_LABELS: Record<number, string> = {
  1: 'Awaiting review',
  2: 'Approved',
  3: 'Rejected',
}

export type InvitationCodeList = {
  page: number
  page_size: number
  total: number
  items: InvitationCode[]
}

export type CreateInvitationCodesPayload = {
  count: number
  note?: string
  expired_time?: number
}

export type UpdateInvitationCodePayload = {
  id: number
  status?: InvitationCodeStatus
  note?: string
  expired_time?: number
}
