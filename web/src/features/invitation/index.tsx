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
import { Copy, Loader2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Main } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { InvitationRewardOverview } from './types'

const REWARD_QUERY_KEY = ['my-invitation-reward']

async function fetchOverview(): Promise<InvitationRewardOverview> {
  const { data } = await import('@/lib/api').then(({ api }) =>
    api.get('/api/invitation_reward/self')
  )
  return requireServerSuccess(data).data as InvitationRewardOverview
}

async function claimCode(): Promise<InvitationRewardOverview> {
  const { data } = await import('@/lib/api').then(({ api }) =>
    api.post('/api/invitation_reward/claim', undefined, {
      skipBusinessError: true,
      skipErrorHandler: true,
    })
  )
  return data as InvitationRewardOverview
}

/**
 * 邀请码申请页：进度 → 领取 → 领取记录（含被邀请人、是否已用）。
 */
export function Invitation() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()

  const { data, isLoading } = useQuery({
    queryKey: REWARD_QUERY_KEY,
    queryFn: fetchOverview,
  })

  const claim = useMutation({
    mutationFn: claimCode,
    onSuccess: (res) => {
      if (res.success) {
        if (res.rules?.require_approval) {
          toast.success(t('Request submitted. An administrator will review it soon.'))
        } else {
          toast.success(t('Invitation code claimed'))
        }
        void queryClient.invalidateQueries({ queryKey: REWARD_QUERY_KEY })
        return
      }
      handleServerError(res)
    },
    onError: (error: Error) =>
      handleServerError(error, t('Failed to claim invitation code')),
  })

  const requireApproval = data?.rules?.require_approval === true
  const pendingRequest = data?.pending_request ?? null
  const requests = data?.requests ?? []

  const rules = data?.rules
  const codes = data?.codes ?? []
  const progressRows = [
    {
      label: t('LinuxDO level'),
      current: data?.linux_do_id ? `L${data?.linux_do_trust_level}` : t('Not bound'),
      required:
        (rules?.min_linuxdo_trust_level ?? 0) > 0
          ? `≥ L${rules?.min_linuxdo_trust_level}`
          : t('No requirement'),
    },
    {
      label: t('Registered days'),
      current: data?.register_days ?? 0,
      required:
        (rules?.min_register_days ?? 0) > 0
          ? `≥ ${rules?.min_register_days}`
          : t('No requirement'),
    },
    {
      label: t('Active days'),
      current: data?.active_days ?? 0,
      required:
        (rules?.active_min_days ?? 0) > 0
          ? `≥ ${rules?.active_min_days} / ${rules?.active_window_days} ${t('days')}`
          : t('No requirement'),
    },
    {
      label: t('Token calls ({{days}} days)', {
        days: rules?.token_window_days ?? 30,
      }),
      current: data?.token_calls ?? 0,
      required:
        (rules?.min_token_calls ?? 0) > 0
          ? `≥ ${rules?.min_token_calls}`
          : t('No requirement'),
    },
  ]

  const missingText = (data?.missing_conditions ?? [])
    .map((condition) => t(condition.key, condition.params as Record<string, string>))
    .join('；')
  const claimBlockText = data?.claim_block_key
    ? t(data.claim_block_key, data.claim_block_params as Record<string, string>)
    : data?.claim_block_reason ?? ''

  return (
    <Main>
      <div className='min-h-0 flex-1 overflow-y-auto px-3 py-3 sm:px-4 sm:py-6'>
        <div className='mx-auto w-full max-w-5xl space-y-6'>
      <div>
        <h1 className='text-2xl font-semibold'>{t('Invitation Codes')}</h1>
        <p className='text-muted-foreground mt-1 text-sm'>
          {t(
            'Meet the requirements, claim an invitation code, and track who joined with it.'
          )}
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{t('Claim eligibility')}</CardTitle>
          <CardDescription>
            {rules
              ? t(
                  'Current rules: LinuxDO level ≥ {{level}}, registered ≥ {{days}} days, active ≥ {{active}} days within {{window}} days, cooldown {{cooldown}} days.',
                  {
                    level: rules.min_linuxdo_trust_level,
                    days: rules.min_register_days,
                    active: rules.active_min_days,
                    window: rules.active_window_days,
                    cooldown: rules.cooldown_days,
                  }
                )
              : null}
          </CardDescription>
        </CardHeader>
        <CardContent className='space-y-4'>
          {isLoading ? (
            <div className='text-muted-foreground flex items-center gap-2 text-sm'>
              <Loader2 className='h-4 w-4 animate-spin' />
              {t('Loading...')}
            </div>
          ) : (
            <>
              <div className='grid gap-2 sm:grid-cols-3'>
                {progressRows.map((row) => (
                  <div key={row.label} className='border-border rounded-lg border p-3'>
                    <div className='text-muted-foreground text-xs'>{row.label}</div>
                    <div className='mt-1 text-sm font-medium tabular-nums'>
                      {row.current}
                      <span className='text-muted-foreground'> / {row.required}</span>
                    </div>
                  </div>
                ))}
              </div>

              <div className='flex flex-wrap items-center gap-3'>
                <Button
                  disabled={!data?.can_claim || claim.isPending || !!pendingRequest}
                  onClick={() => claim.mutate()}
                >
                  {claim.isPending ? (
                    <Loader2 className='mr-2 h-4 w-4 animate-spin' />
                  ) : null}
                  {requireApproval
                    ? t('Apply for an invitation code')
                    : t('Claim invitation code')}
                </Button>
                {pendingRequest ? (
                  <Badge variant='secondary'>{t('Awaiting review')}</Badge>
                ) : null}
                {data?.eligible ? (
                  <Badge>{t('Eligible')}</Badge>
                ) : (
                  <span className='text-muted-foreground text-sm'>
                    {t('Not eligible yet')}
                    {missingText ? `：${missingText}` : ''}
                  </span>
                )}
                {data?.claim_block_reason ? (
                  <span className='text-sm text-amber-600 dark:text-amber-400'>
                    {claimBlockText}
                  </span>
                ) : null}
                {data?.next_available_at ? (
                  <span className='text-muted-foreground text-sm'>
                    {t('Next claim available at {{time}}', {
                      time: new Date(data.next_available_at * 1000).toLocaleString(),
                    })}
                  </span>
                ) : null}
              </div>
            </>
          )}
        </CardContent>
      </Card>

      {requireApproval && (
        <Card>
          <CardHeader>
            <CardTitle>{t('My requests')}</CardTitle>
            <CardDescription>
              {t('Applications you submitted and their review results.')}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {requests.length === 0 ? (
              <p className='text-muted-foreground text-sm'>{t('No requests yet')}</p>
            ) : (
              <div className='overflow-x-auto'>
                <table className='w-full text-sm'>
                  <thead>
                    <tr className='text-muted-foreground border-b text-left text-xs uppercase'>
                      <th className='py-2 pr-3'>{t('Applied at')}</th>
                      <th className='py-2 pr-3'>{t('Status')}</th>
                      <th className='py-2 pr-3'>{t('Review note')}</th>
                      <th className='py-2'>{t('Granted code')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {requests.map((request) => {
                      const label =
                        request.status === 1
                          ? t('Awaiting review')
                          : request.status === 2
                            ? t('Approved')
                            : t('Rejected')
                      return (
                        <tr key={request.id} className='border-b last:border-0'>
                          <td className='py-2 pr-3 tabular-nums'>
                            {new Date(request.created_at * 1000).toLocaleString()}
                          </td>
                          <td className='py-2 pr-3'>
                            <Badge
                              variant={
                                request.status === 2
                                  ? 'default'
                                  : request.status === 3
                                    ? 'outline'
                                    : 'secondary'
                              }
                            >
                              {label}
                            </Badge>
                          </td>
                          <td className='text-muted-foreground py-2 pr-3'>
                            {request.review_note || '--'}
                          </td>
                          <td className='py-2 font-mono'>
                            {request.code || '--'}
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle>{t('Claim history')}</CardTitle>
          <CardDescription>
            {t('Every code you claimed, whether it has been used, and who joined with it.')}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {codes.length === 0 ? (
            <p className='text-muted-foreground text-sm'>{t('No invitation codes yet')}</p>
          ) : (
            <div className='overflow-x-auto'>
              <table className='w-full text-sm'>
                <thead>
                  <tr className='text-muted-foreground border-b text-left text-xs uppercase'>
                    <th className='py-2 pr-3'>{t('Code')}</th>
                    <th className='py-2 pr-3'>{t('Status')}</th>
                    <th className='py-2 pr-3'>{t('Invited user')}</th>
                    <th className='py-2 pr-3'>{t('Claimed at')}</th>
                    <th className='py-2 pr-3'>{t('Used at')}</th>
                    <th className='py-2'>{t('Valid until')}</th>
                  </tr>
                </thead>
                <tbody>
                  {codes.map((code) => {
                    const used = code.status === 2
                    const disabled = code.status === 3
                    const expired =
                      code.status === 1 &&
                      code.expired_time > 0 &&
                      code.expired_time * 1000 < Date.now()
                    const statusLabel = used
                      ? t('Used')
                      : disabled
                        ? t('Disabled')
                        : expired
                          ? t('Expired')
                          : t('Available')
                    return (
                      <tr key={code.id} className='border-b last:border-0'>
                        <td className='py-2 pr-3 font-mono'>
                          <span className='inline-flex items-center gap-2'>
                            {code.code}
                            <Button
                              variant='ghost'
                              size='icon-sm'
                              aria-label={t('Copy invitation code')}
                              onClick={() => {
                                void navigator.clipboard.writeText(code.code)
                                toast.success(t('Copied'))
                              }}
                            >
                              <Copy className='h-4 w-4' />
                            </Button>
                          </span>
                        </td>
                        <td className='py-2 pr-3'>
                          <Badge variant={used ? 'secondary' : disabled || expired ? 'outline' : 'default'}>
                            {statusLabel}
                          </Badge>
                        </td>
                        <td className='py-2 pr-3'>
                          {code.used_by_username
                            ? `${code.used_by_username}${code.used_by_created_at > 0 ? ' · ' + new Date(code.used_by_created_at * 1000).toLocaleDateString() : ''}`
                            : '--'}
                        </td>
                        <td className='py-2 pr-3 tabular-nums'>
                          {new Date(code.created_time * 1000).toLocaleString()}
                        </td>
                        <td className='py-2 pr-3 tabular-nums'>
                          {code.used_time > 0 ? new Date(code.used_time * 1000).toLocaleString() : '--'}
                        </td>
                        <td className='py-2 tabular-nums'>
                          {code.expired_time > 0
                            ? new Date(code.expired_time * 1000).toLocaleDateString()
                            : t('Never expires')}
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
        </div>
      </div>
    </Main>
  )
}
