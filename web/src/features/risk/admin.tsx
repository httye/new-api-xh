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
import { Loader2, RefreshCw, ShieldBan } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Main } from '@/components/layout'
import { StaticDataTable } from '@/components/data-table'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { formatTimestamp } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import {
  controlRiskUser,
  getRiskControls,
  getRiskEvents,
  getRiskSettings,
  releaseRiskUser,
  reviewRiskAppeal,
  triggerRiskScan,
  updateRiskOption,
} from './api'

const CONTROLS_KEY = ['risk-controls']
const EVENTS_KEY = ['risk-events']

const STATUS_LABELS: Record<number, string> = {
  1: 'Restricted',
  2: 'Released',
  3: 'Appeal pending',
  4: 'Appeal rejected',
}

/** 风控管理台：仅管理员可见。 */
export function RiskAdminPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [userId, setUserId] = useState('')
  const [reason, setReason] = useState('')
  const [riskForm, setRiskForm] = useState({
    scanEnabled: true,
    autoControl: true,
    userPerMinute: '',
    ipPerMinute: '',
    scanInterval: '',
  })

  const settings = useQuery({
    queryKey: ['risk-settings'],
    queryFn: async () => requireServerSuccess(await getRiskSettings()).data,
  })

  useEffect(() => {
    if (!settings.data) return
    setRiskForm({
      scanEnabled: settings.data.scan_enabled,
      autoControl: settings.data.auto_control,
      userPerMinute: String(settings.data.user_per_minute),
      ipPerMinute: String(settings.data.ip_per_minute),
      scanInterval: String(settings.data.scan_interval),
    })
  }, [settings.data])

  const saveSettings = useMutation({
    mutationFn: async () => {
      await updateRiskOption('RiskScanEnabled', String(riskForm.scanEnabled))
      await updateRiskOption(
        'RiskAutoControlEnabled',
        String(riskForm.autoControl)
      )
      await updateRiskOption('RiskUserPerMinuteLimit', riskForm.userPerMinute)
      await updateRiskOption('RiskIpPerMinuteLimit', riskForm.ipPerMinute)
      await updateRiskOption('RiskScanIntervalSeconds', riskForm.scanInterval)
    },
    onSuccess: () => {
      toast.success(t('Risk settings saved'))
      void queryClient.invalidateQueries({ queryKey: ['risk-settings'] })
      void queryClient.invalidateQueries({ queryKey: ['risk-board'] })
    },
    onError: (error: Error) =>
      handleServerError(error, t('Failed to save risk settings')),
  })

  const controls = useQuery({
    queryKey: [...CONTROLS_KEY, 'all'],
    queryFn: async () =>
      requireServerSuccess(
        await getRiskControls({ p: 1, page_size: 50 })
      ).data.items,
  })
  const appeals = useQuery({
    queryKey: [...CONTROLS_KEY, 'appeal'],
    queryFn: async () =>
      requireServerSuccess(
        await getRiskControls({ p: 1, page_size: 50, status: 'appeal' })
      ).data.items,
  })
  const events = useQuery({
    queryKey: EVENTS_KEY,
    queryFn: async () =>
      requireServerSuccess(await getRiskEvents({ p: 1, page_size: 30 })).data
        .items,
  })

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: CONTROLS_KEY })
    void queryClient.invalidateQueries({ queryKey: EVENTS_KEY })
    void queryClient.invalidateQueries({ queryKey: ['risk-board'] })
  }

  const control = useMutation({
    mutationFn: async () =>
      requireServerSuccess(
        await controlRiskUser({
          user_id: Number.parseInt(userId, 10) || 0,
          reason,
        })
      ),
    onSuccess: () => {
      toast.success(t('User restricted'))
      setUserId('')
      setReason('')
      invalidate()
    },
    onError: (error: Error) =>
      handleServerError(error, t('Failed to restrict user')),
  })

  const release = useMutation({
    mutationFn: async (id: number) =>
      requireServerSuccess(await releaseRiskUser({ id })),
    onSuccess: () => {
      toast.success(t('Restriction released'))
      invalidate()
    },
    onError: (error: Error) => handleServerError(error, t('Failed to release')),
  })

  const review = useMutation({
    mutationFn: async (payload: { id: number; approve: boolean }) =>
      requireServerSuccess(
        await reviewRiskAppeal({
          id: payload.id,
          approve: payload.approve,
          note: payload.approve ? '' : 'rejected',
        })
      ),
    onSuccess: () => {
      toast.success(t('Appeal reviewed'))
      invalidate()
    },
    onError: (error: Error) =>
      handleServerError(error, t('Failed to review appeal')),
  })

  const scan = useMutation({
    mutationFn: async () => requireServerSuccess(await triggerRiskScan()).data,
    onSuccess: (data) => {
      toast.success(
        t('Inspection finished: {{events}} events, {{controlled}} users restricted', {
          events: data.events,
          controlled: data.controlled,
        })
      )
      invalidate()
    },
    onError: (error: Error) =>
      handleServerError(error, t('Inspection failed')),
  })

  return (
    <Main>
      <div className='min-h-0 flex-1 overflow-y-auto px-3 py-3 sm:px-4 sm:py-6'>
        <div className='mx-auto w-full max-w-6xl space-y-6'>
          <div className='flex flex-wrap items-end justify-between gap-3'>
            <div>
              <h1 className='flex items-center gap-2 text-2xl font-semibold'>
                <ShieldBan className='h-6 w-6' />
                {t('Risk control console')}
              </h1>
              <p className='text-muted-foreground mt-1 text-sm'>
                {t('Admin only: inspect users, restrict accounts and review appeals.')}
              </p>
            </div>
            <Button
              variant='outline'
              disabled={scan.isPending}
              onClick={() => scan.mutate()}
            >
              {scan.isPending ? (
                <Loader2 className='mr-2 h-4 w-4 animate-spin' />
              ) : (
                <RefreshCw className='mr-2 h-4 w-4' />
              )}
              {t('Run inspection now')}
            </Button>
          </div>

          <Card>
            <CardHeader>
              <CardTitle>{t('Risk settings')}</CardTitle>
              <CardDescription>
                {t(
                  'Inspection thresholds. Changes take effect on the next inspection round.'
                )}
              </CardDescription>
            </CardHeader>
            <CardContent className='space-y-4'>
              <div className='grid gap-4 sm:grid-cols-2'>
                <div className='space-y-1.5'>
                  <Label htmlFor='risk-user-per-minute'>
                    {t('Calls per user per minute')}
                  </Label>
                  <Input
                    id='risk-user-per-minute'
                    type='number'
                    min={1}
                    value={riskForm.userPerMinute}
                    onChange={(event) =>
                      setRiskForm({
                        ...riskForm,
                        userPerMinute: event.target.value,
                      })
                    }
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label htmlFor='risk-ip-per-minute'>
                    {t('Calls per IP per minute')}
                  </Label>
                  <Input
                    id='risk-ip-per-minute'
                    type='number'
                    min={1}
                    value={riskForm.ipPerMinute}
                    onChange={(event) =>
                      setRiskForm({
                        ...riskForm,
                        ipPerMinute: event.target.value,
                      })
                    }
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label htmlFor='risk-interval'>
                    {t('Inspection interval (seconds)')}
                  </Label>
                  <Input
                    id='risk-interval'
                    type='number'
                    min={10}
                    value={riskForm.scanInterval}
                    onChange={(event) =>
                      setRiskForm({
                        ...riskForm,
                        scanInterval: event.target.value,
                      })
                    }
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label>{t('Options')}</Label>
                  <div className='flex flex-wrap gap-4 text-sm'>
                    <label className='flex items-center gap-2'>
                      <input
                        type='checkbox'
                        checked={riskForm.scanEnabled}
                        onChange={(event) =>
                          setRiskForm({
                            ...riskForm,
                            scanEnabled: event.target.checked,
                          })
                        }
                      />
                      {t('Enable inspection')}
                    </label>
                    <label className='flex items-center gap-2'>
                      <input
                        type='checkbox'
                        checked={riskForm.autoControl}
                        onChange={(event) =>
                          setRiskForm({
                            ...riskForm,
                            autoControl: event.target.checked,
                          })
                        }
                      />
                      {t('Automatically restrict users over the limit')}
                    </label>
                  </div>
                </div>
              </div>
              <Button
                disabled={saveSettings.isPending}
                onClick={() => saveSettings.mutate()}
              >
                {saveSettings.isPending ? (
                  <Loader2 className='mr-2 h-4 w-4 animate-spin' />
                ) : null}
                {t('Save risk settings')}
              </Button>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>{t('Restrict a user')}</CardTitle>
              <CardDescription>
                {t('The account is disabled until the restriction is released.')}
              </CardDescription>
            </CardHeader>
            <CardContent className='space-y-3'>
              <div className='grid gap-3 sm:grid-cols-[180px_1fr]'>
                <div className='space-y-1.5'>
                  <Label htmlFor='risk-user-id'>{t('User ID')}</Label>
                  <Input
                    id='risk-user-id'
                    value={userId}
                    onChange={(event) => setUserId(event.target.value)}
                    placeholder='1'
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label htmlFor='risk-reason'>{t('Reason')}</Label>
                  <Textarea
                    id='risk-reason'
                    rows={2}
                    value={reason}
                    onChange={(event) => setReason(event.target.value)}
                  />
                </div>
              </div>
              <Button
                disabled={control.isPending || !userId || !reason.trim()}
                onClick={() => control.mutate()}
              >
                {control.isPending ? (
                  <Loader2 className='mr-2 h-4 w-4 animate-spin' />
                ) : null}
                {t('Restrict user')}
              </Button>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>{t('Appeals awaiting review')}</CardTitle>
            </CardHeader>
            <CardContent>
              <StaticDataTable
                data={appeals.data ?? []}
                getRowKey={(item) => item.id}
                emptyClassName='text-sm'
                emptyContent={t('No appeals')}
                columns={[
                  { id: 'user', header: t('User'), cell: (item) => item.username },
                  {
                    id: 'appeal',
                    header: t('Appeal reason'),
                    cellClassName: 'text-xs',
                    cell: (item) => item.appeal_reason,
                  },
                  {
                    id: 'time',
                    header: t('Time'),
                    cellClassName: 'text-muted-foreground text-xs tabular-nums',
                    cell: (item) => formatTimestamp(item.appealed_at),
                  },
                  {
                    id: 'actions',
                    header: t('Actions'),
                    className: 'text-right',
                    cellClassName: 'text-right',
                    cell: (item) => (
                      <div className='flex justify-end gap-2'>
                        <Button
                          size='sm'
                          disabled={review.isPending}
                          onClick={() =>
                            review.mutate({ id: item.id, approve: true })
                          }
                        >
                          {t('Approve')}
                        </Button>
                        <Button
                          size='sm'
                          variant='outline'
                          disabled={review.isPending}
                          onClick={() =>
                            review.mutate({ id: item.id, approve: false })
                          }
                        >
                          {t('Reject')}
                        </Button>
                      </div>
                    ),
                  },
                ]}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>{t('Risk control records')}</CardTitle>
            </CardHeader>
            <CardContent>
              <StaticDataTable
                data={controls.data ?? []}
                getRowKey={(item) => item.id}
                emptyClassName='text-sm'
                emptyContent={t('No risk control records')}
                columns={[
                  { id: 'user', header: t('User'), cell: (item) => item.username },
                  {
                    id: 'reason',
                    header: t('Reason'),
                    cellClassName: 'text-muted-foreground text-xs',
                    cell: (item) => item.reason,
                  },
                  {
                    id: 'status',
                    header: t('Status'),
                    cell: (item) => t(STATUS_LABELS[item.status] ?? 'Restricted'),
                  },
                  {
                    id: 'time',
                    header: t('Time'),
                    cellClassName: 'text-muted-foreground text-xs tabular-nums',
                    cell: (item) => formatTimestamp(item.created_at),
                  },
                  {
                    id: 'actions',
                    header: t('Actions'),
                    className: 'text-right',
                    cellClassName: 'text-right',
                    cell: (item) =>
                      item.status === 1 || item.status === 3 || item.status === 4 ? (
                        <Button
                          size='sm'
                          variant='outline'
                          disabled={release.isPending}
                          onClick={() => release.mutate(item.id)}
                        >
                          {t('Release')}
                        </Button>
                      ) : (
                        <span className='text-muted-foreground text-xs'>
                          {item.released_at > 0
                            ? formatTimestamp(item.released_at)
                            : '--'}
                        </span>
                      ),
                  },
                ]}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>{t('Abnormal calls')}</CardTitle>
              <CardDescription>
                {t('Produced by the scheduled inspection of call logs.')}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <StaticDataTable
                data={events.data ?? []}
                getRowKey={(item) => item.id}
                emptyClassName='text-sm'
                emptyContent={t('No abnormal calls detected')}
                columns={[
                  { id: 'type', header: t('Type'), cell: (item) => item.type },
                  {
                    id: 'user',
                    header: t('User ID'),
                    cellClassName: 'tabular-nums',
                    cell: (item) => item.user_id ?? '--',
                  },
                  {
                    id: 'ip',
                    header: t('IP'),
                    cellClassName: 'font-mono text-xs',
                    cell: (item) => item.ip || '--',
                  },
                  {
                    id: 'count',
                    header: t('Calls per minute'),
                    cellClassName: 'tabular-nums',
                    cell: (item) => item.count,
                  },
                  {
                    id: 'time',
                    header: t('Time'),
                    cellClassName: 'text-muted-foreground text-xs tabular-nums',
                    cell: (item) => formatTimestamp(item.created_at),
                  },
                ]}
              />
            </CardContent>
          </Card>
        </div>
      </div>
    </Main>
  )
}
