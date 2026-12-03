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
import { Ban, CircleCheck, Plus, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { BadgeCell } from '@/components/data-table/core/badge-cell'
import { StaticDataTable } from '@/components/data-table'
import { StatusBadge, type StatusVariant } from '@/components/status-badge'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { formatTimestamp } from '@/lib/format'

import { SettingsSwitchField } from '../../components/settings-form-layout'
import { SettingsSection } from '../../components/settings-section'
import { useUpdateOption } from '../../hooks/use-update-option'

import { GenerateInvitationCodesDialog } from './components/generate-invitation-codes-dialog'
import { RewardRequestsCard } from './components/reward-requests-card'
import { RewardRulesCard } from './components/reward-rules-card'
import { RewardStatusTable } from './components/reward-status-table'
import {
  useDeleteInvitationCode,
  useInvitationCodes,
  useInvitationRewards,
  useUpdateInvitationCode,
} from './hooks'
import {
  INVITATION_CODE_STATUS_DISABLED,
  INVITATION_CODE_STATUS_ENABLED,
  INVITATION_CODE_STATUS_USED,
  type InvitationCode,
} from './types'

const PAGE_SIZE = 200

type InvitationCodesSectionProps = {
  registerEnabledByInvitationCode: boolean
}

export function InvitationCodesSection(props: InvitationCodesSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const updateInvitationCode = useUpdateInvitationCode()
  const deleteInvitationCode = useDeleteInvitationCode()

  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState('')
  const [generateOpen, setGenerateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<InvitationCode | null>(null)

  const query = useMemo(
    () => ({ p: 1, page_size: PAGE_SIZE, keyword, status }),
    [keyword, status]
  )
  const { data, isLoading } = useInvitationCodes(query)
  const invitationCodes = data?.items ?? []
  const total = data?.total ?? 0
  const { data: rewardData } = useInvitationRewards({ p: 1, page_size: 1 })
  const rewardRules = rewardData?.rules

  const statusOptions = [
    { value: 'all', label: t('All statuses') },
    { value: '1', label: t('Available') },
    { value: '2', label: t('Used') },
    { value: '3', label: t('Disabled') },
    { value: 'expired', label: t('Expired') },
  ]

  const statusLabels: Record<number, { label: string; variant: StatusVariant }> =
    {
      [INVITATION_CODE_STATUS_ENABLED]: {
        label: t('Available'),
        variant: 'success',
      },
      [INVITATION_CODE_STATUS_USED]: { label: t('Used'), variant: 'info' },
      [INVITATION_CODE_STATUS_DISABLED]: {
        label: t('Disabled'),
        variant: 'neutral',
      },
    }

  const handleToggleStatus = (invitationCode: InvitationCode) => {
    const nextStatus =
      invitationCode.status === INVITATION_CODE_STATUS_ENABLED
        ? INVITATION_CODE_STATUS_DISABLED
        : INVITATION_CODE_STATUS_ENABLED
    updateInvitationCode.mutate({ id: invitationCode.id, status: nextStatus })
  }

  const handleDelete = async () => {
    if (!deleteTarget) return
    await deleteInvitationCode.mutateAsync(deleteTarget.id)
    setDeleteTarget(null)
  }

  const isTogglePending = updateInvitationCode.isPending

  return (
    <div className='flex flex-col gap-10'>
      <SettingsSection title={t('Invitation Codes')}>
        <Alert>
        <AlertTitle>{t('Invitation-only registration')}</AlertTitle>
        <AlertDescription className='text-sm'>
          {t(
            'When enabled, every new password registration must provide an unused invitation code. Third-party sign-in no longer creates accounts automatically, so existing users can still sign in.'
          )}
        </AlertDescription>
      </Alert>

      <SettingsSwitchField
        controlId='invitation-code-register-enabled'
        checked={props.registerEnabledByInvitationCode}
        onCheckedChange={(checked) =>
          updateOption.mutate({
            key: 'InvitationCodeRegisterEnabled',
            value: checked,
          })
        }
        label={t('Require invitation code for registration')}
        description={t('Only users holding an invitation code can sign up')}
        disabled={updateOption.isPending}
      />

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex min-w-0 flex-1 flex-wrap items-center gap-2'>
          <Input
            className='max-w-xs'
            value={keywordInput}
            placeholder={t('Search by code or note')}
            aria-label={t('Search by code or note')}
            onChange={(event) => setKeywordInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                setKeyword(keywordInput.trim())
              }
            }}
          />
          <Button
            variant='outline'
            onClick={() => setKeyword(keywordInput.trim())}
          >
            {t('Search')}
          </Button>
          <Select
            value={status || 'all'}
            onValueChange={(value) =>
              setStatus(value === 'all' ? '' : String(value))
            }
            items={statusOptions}
          >
            <SelectTrigger className='w-40'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {statusOptions.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Button size='sm' onClick={() => setGenerateOpen(true)}>
          <Plus className='mr-1.5 h-4 w-4' />
          {t('Generate codes')}
        </Button>
      </div>

      <p className='text-muted-foreground text-sm'>
        {t('Total:')} {total}
        {total > PAGE_SIZE
          ? ` ${t('(showing the latest 200, narrow the search to see more)')}`
          : ''}
      </p>

      {isLoading ? (
        <div className='text-muted-foreground py-8 text-center text-sm'>
          {t('Loading...')}
        </div>
      ) : (
        <StaticDataTable
          data={invitationCodes}
          getRowKey={(invitationCode) => invitationCode.id}
          emptyClassName='text-sm'
          emptyContent={t('No invitation codes yet. Generate a batch first.')}
          columns={[
            {
              id: 'code',
              header: t('Invitation code'),
              cellClassName: 'font-mono text-sm',
              cell: (invitationCode) => (
                <BadgeCell>
                  <StatusBadge
                    label={invitationCode.code}
                    variant='neutral'
                    copyable
                  />
                </BadgeCell>
              ),
            },
            {
              id: 'status',
              header: t('Status'),
              cell: (invitationCode) => {
                const meta = statusLabels[invitationCode.status]
                return (
                  <BadgeCell>
                    <StatusBadge
                      label={meta?.label ?? t('Unknown')}
                      variant={meta?.variant ?? 'neutral'}
                      copyable={false}
                    />
                  </BadgeCell>
                )
              },
            },
            {
              id: 'note',
              header: t('Note'),
              cellClassName: 'text-muted-foreground max-w-[160px] truncate',
              cell: (invitationCode) => invitationCode.note || '--',
            },
            {
              id: 'used-by',
              header: t('Used by'),
              cell: (invitationCode) =>
                invitationCode.used_by_user_id > 0 ? (
                  `#${invitationCode.used_by_user_id}`
                ) : (
                  <span className='text-muted-foreground'>--</span>
                ),
            },
            {
              id: 'created-time',
              header: t('Created at'),
              cellClassName: 'text-muted-foreground text-sm',
              cell: (invitationCode) =>
                formatTimestamp(invitationCode.created_time),
            },
            {
              id: 'expired-time',
              header: t('Valid until'),
              cellClassName: 'text-muted-foreground text-sm',
              cell: (invitationCode) =>
                invitationCode.expired_time > 0
                  ? formatTimestamp(invitationCode.expired_time)
                  : t('Never expires'),
            },
            {
              id: 'actions',
              header: t('Actions'),
              className: 'text-right',
              cellClassName: 'text-right',
              cell: (invitationCode) => (
                <div className='flex justify-end gap-1'>
                  <Button
                    variant='ghost'
                    size='icon-sm'
                    disabled={
                      isTogglePending ||
                      invitationCode.status === INVITATION_CODE_STATUS_USED
                    }
                    aria-label={
                      invitationCode.status === INVITATION_CODE_STATUS_ENABLED
                        ? t('Disable')
                        : t('Enable')
                    }
                    onClick={() => handleToggleStatus(invitationCode)}
                  >
                    {invitationCode.status ===
                    INVITATION_CODE_STATUS_ENABLED ? (
                      <Ban />
                    ) : (
                      <CircleCheck />
                    )}
                  </Button>
                  <Button
                    variant='ghost'
                    size='icon-sm'
                    aria-label={t('Delete')}
                    onClick={() => setDeleteTarget(invitationCode)}
                  >
                    <Trash2 className='text-destructive' />
                  </Button>
                </div>
              ),
            },
          ]}
        />
      )}

      <GenerateInvitationCodesDialog
        open={generateOpen}
        onOpenChange={setGenerateOpen}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title={t('Delete invitation code')}
        desc={t(
          'Are you sure you want to delete invitation code "{{code}}"?',
          { code: deleteTarget?.code || '' }
        )}
        confirmText={t('Delete')}
        destructive
        handleConfirm={handleDelete}
        isLoading={deleteInvitationCode.isPending}
      />
      </SettingsSection>

      <RewardRulesCard
        rules={
          rewardRules ?? {
            enabled: false,
            min_linuxdo_trust_level: 0,
            min_register_days: 0,
            active_window_days: 30,
            active_min_days: 0,
            code_expire_days: 30,
            cooldown_days: 30,
            max_unused: 1,
            require_approval: false,
            min_token_calls: 0,
            token_window_days: 30,
          }
        }
      />
      <RewardStatusTable />
      <RewardRequestsCard />
    </div>
  )
}
