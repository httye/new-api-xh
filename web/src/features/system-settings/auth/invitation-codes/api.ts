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

import type {
  CreateInvitationCodesPayload,
  InvitationCodeList,
  InvitationRequestList,
  InvitationRewardCheckResult,
  InvitationRewardList,
  UpdateInvitationCodePayload,
} from './types'

interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export type InvitationCodeQuery = {
  p?: number
  page_size?: number
  keyword?: string
  status?: string
}

export async function getInvitationCodes(
  query: InvitationCodeQuery
): Promise<ApiResponse<InvitationCodeList>> {
  const res = await api.get('/api/invitation_code/search', { params: query })
  return res.data
}

export async function createInvitationCodes(
  payload: CreateInvitationCodesPayload
): Promise<ApiResponse<{ codes: string[] }>> {
  const res = await api.post('/api/invitation_code/', payload)
  return res.data
}

export async function updateInvitationCode(
  payload: UpdateInvitationCodePayload
): Promise<ApiResponse> {
  const res = await api.put('/api/invitation_code/', payload)
  return res.data
}

export async function deleteInvitationCode(id: number): Promise<ApiResponse> {
  const res = await api.delete(`/api/invitation_code/${id}`)
  return res.data
}

export async function getInvitationRewards(query: {
  p?: number
  page_size?: number
  keyword?: string
  filter?: string
}): Promise<ApiResponse<InvitationRewardList>> {
  const res = await api.get('/api/invitation_reward/list', { params: query })
  return res.data
}

export async function checkInvitationRewards(
  userIds?: number[]
): Promise<ApiResponse<InvitationRewardCheckResult>> {
  const res = await api.post('/api/invitation_reward/check', {
    user_ids: userIds ?? [],
  })
  return res.data
}

export async function getInvitationRequests(query: {
  p?: number
  page_size?: number
  keyword?: string
  status?: string
}): Promise<ApiResponse<InvitationRequestList>> {
  const res = await api.get('/api/invitation_reward/requests', {
    params: query,
  })
  return res.data
}

export async function reviewInvitationRequest(payload: {
  id: number
  approve: boolean
  note?: string
}): Promise<ApiResponse<{ code?: string }>> {
  const res = await api.post('/api/invitation_reward/requests/review', payload)
  return res.data
}
