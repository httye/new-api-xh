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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import i18next from 'i18next'
import { toast } from 'sonner'

import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import {
  checkInvitationRewards,
  createInvitationCodes,
  deleteInvitationCode,
  getInvitationCodes,
  getInvitationRequests,
  getInvitationRewards,
  reviewInvitationRequest,
  updateInvitationCode,
  type InvitationCodeQuery,
} from './api'
import type {
  CreateInvitationCodesPayload,
  UpdateInvitationCodePayload,
} from './types'

const INVITATION_CODES_QUERY_KEY = 'invitation-codes'
const INVITATION_REWARDS_QUERY_KEY = 'invitation-rewards'

export function useInvitationCodes(query: InvitationCodeQuery) {
  return useQuery({
    queryKey: [INVITATION_CODES_QUERY_KEY, query],
    queryFn: async () => {
      const res = requireServerSuccess(await getInvitationCodes(query))
      return res.data
    },
    placeholderData: (previous) => previous,
  })
}

export function useCreateInvitationCodes() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (payload: CreateInvitationCodesPayload) =>
      requireServerSuccess(await createInvitationCodes(payload)),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [INVITATION_CODES_QUERY_KEY] })
      toast.success(i18next.t('Invitation codes generated'))
    },
    onError: (error: Error) =>
      handleServerError(error, i18next.t('Failed to generate invitation codes')),
  })
}

export function useUpdateInvitationCode() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (payload: UpdateInvitationCodePayload) =>
      requireServerSuccess(await updateInvitationCode(payload)),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [INVITATION_CODES_QUERY_KEY] })
      toast.success(i18next.t('Invitation code updated'))
    },
    onError: (error: Error) =>
      handleServerError(error, i18next.t('Failed to update invitation code')),
  })
}

export function useDeleteInvitationCode() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (id: number) =>
      requireServerSuccess(await deleteInvitationCode(id)),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [INVITATION_CODES_QUERY_KEY] })
      toast.success(i18next.t('Invitation code deleted'))
    },
    onError: (error: Error) =>
      handleServerError(error, i18next.t('Failed to delete invitation code')),
  })
}

export function useInvitationRewards(query: {
  p?: number
  page_size?: number
  keyword?: string
  filter?: string
}) {
  return useQuery({
    queryKey: [INVITATION_REWARDS_QUERY_KEY, query],
    queryFn: async () => {
      const res = requireServerSuccess(await getInvitationRewards(query))
      return res.data
    },
    placeholderData: (previous) => previous,
  })
}

export function useCheckInvitationRewards() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (userIds?: number[]) =>
      requireServerSuccess(await checkInvitationRewards(userIds)),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: [INVITATION_REWARDS_QUERY_KEY] })
      queryClient.invalidateQueries({ queryKey: [INVITATION_CODES_QUERY_KEY] })
      const granted = res.data?.granted?.length ?? 0
      toast.success(
        i18next.t('Checked {{checked}} users, granted {{granted}} codes', {
          checked: res.data?.checked ?? 0,
          granted,
        })
      )
    },
    onError: (error: Error) =>
      handleServerError(error, i18next.t('Failed to check invitation rewards')),
  })
}

export function useInvitationRequests(query: {
  p?: number
  page_size?: number
  keyword?: string
  status?: string
}) {
  return useQuery({
    queryKey: ['invitation-requests', query],
    queryFn: async () => {
      const res = requireServerSuccess(await getInvitationRequests(query))
      return res.data
    },
    placeholderData: (previous) => previous,
  })
}

export function useReviewInvitationRequest() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (payload: {
      id: number
      approve: boolean
      note?: string
    }) => requireServerSuccess(await reviewInvitationRequest(payload)),
    onSuccess: (_res, variables) => {
      queryClient.invalidateQueries({ queryKey: ['invitation-requests'] })
      queryClient.invalidateQueries({ queryKey: [INVITATION_REWARDS_QUERY_KEY] })
      queryClient.invalidateQueries({ queryKey: [INVITATION_CODES_QUERY_KEY] })
      toast.success(
        variables.approve
          ? i18next.t('Request approved and invitation code issued')
          : i18next.t('Request rejected')
      )
    },
    onError: (error: Error) =>
      handleServerError(error, i18next.t('Failed to review request')),
  })
}
