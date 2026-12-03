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
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { BadgeCell } from '@/components/data-table/core/badge-cell'
import { StaticDataTable } from '@/components/data-table'
import { Dialog } from '@/components/dialog'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { formatTimestamp } from '@/lib/format'

import { SettingsSection } from '../../../components/settings-section'
import { useInvitationRequests, useReviewInvitationRequest } from '../hooks'
import { INVITATION_REQUEST_STATUS_LABELS, type InvitationRequestRow } from '../types'

const PAGE_SIZE = 200

/**
 * 邀请码申请审批：管理员查看待审/已审申请单，通过即发码，拒绝需填原因。
 */
export function RewardRequestsCard() {
  const { t } = useTranslation()
  const [status, setStatus] = useState('pending')
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [rejectTarget, setRejectTarget] = useState<InvitationRequestRow | null>(null)
  const [rejectNote, setRejectNote] = useState('')

  const query = useMemo(
    () => ({ p: 1, page_size: PAGE_SIZE, keyword, status }),
    [keyword, status]
  )
  const { data, isLoading } = useInvitationRequests(query)
  const review = useReviewInvitationRequest()

  const rows = data?.items ?? []
  const pendingCount = data?.pending ?? 0

  const statusOptions = [
    { value: 'pending', label: t('Awaiting review') },
    { value: 'approved', label: t('Approved') },
    { value: 'rejected', label: t('Rejected') },
    { value: 'all', label: t('All requests') },
  ]

  const handleApprove = (row: InvitationRequestRow) => {
    review.mutate({ id: row.id, approve: true })
  }

  const handleReject = async () => {
    if (!rejectTarget || !rejectNote.trim()) return
    await review.mutateAsync({
      id: rejectTarget.id,
      approve: false,
      note: rejectNote.trim(),
    })
    setRejectTarget(null)
    setRejectNote('')
  }

  return (
    <SettingsSection title={t('Invitation requests')}>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex min-w-0 flex-1 flex-wrap items-center gap-2'>
          <Input
            className='max-w-xs'
            value={keywordInput}
            placeholder={t('Search by username')}
            aria-label={t('Search by username')}
            onChange={(event) => setKeywordInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') setKeyword(keywordInput.trim())
            }}
          />
          <Button variant='outline' onClick={() => setKeyword(keywordInput.trim())}>
            {t('Search')}
          </Button>
          <Select
            value={status}
            items={statusOptions}
            onValueChange={(value) => setStatus(String(value))}
          >
            <SelectTrigger className='w-44'>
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
        <span className='text-muted-foreground text-sm'>
          {t('Pending requests: {{count}}', { count: pendingCount })}
        </span>
      </div>

      {isLoading ? (
        <div className='text-muted-foreground py-8 text-center text-sm'>
          {t('Loading...')}
        </div>
      ) : (
        <StaticDataTable
          data={rows}
          getRowKey={(row) => row.id}
          emptyClassName='text-sm'
          emptyContent={t('No requests to review')}
          columns={[
            {
              id: 'user',
              header: t('User'),
              cell: (row) => (
                <div className='flex flex-col'>
                  <span className='font-medium'>{row.username}</span>
                  <span className='text-muted-foreground text-xs'>
                    #{row.user_id} {row.email}
                  </span>
                </div>
              ),
            },
            {
              id: 'metrics',
              header: t('Eligibility snapshot'),
              cellClassName: 'text-xs text-muted-foreground',
              cell: (row) =>
                `L${row.linux_do_trust_level} · ${row.register_days}d · ${row.active_days}d`,
            },
            {
              id: 'created',
              header: t('Applied at'),
              cellClassName: 'tabular-nums text-sm',
              cell: (row) => formatTimestamp(row.created_at),
            },
            {
              id: 'reason',
              header: t('Applicant note'),
              cellClassName: 'text-muted-foreground max-w-[200px] truncate text-xs',
              cell: (row) => row.reason || '--',
            },
            {
              id: 'status',
              header: t('Status'),
              cell: (row) => (
                <BadgeCell>
                  <StatusBadge
                    label={t(
                      INVITATION_REQUEST_STATUS_LABELS[row.status] ?? 'Awaiting review'
                    )}
                    variant={
                      row.status === 2 ? 'success' : row.status === 3 ? 'neutral' : 'info'
                    }
                    copyable={false}
                  />
                </BadgeCell>
              ),
            },
            {
              id: 'review',
              header: t('Review'),
              cellClassName: 'text-xs text-muted-foreground max-w-[200px] truncate',
              cell: (row) => row.review_note || row.code || '--',
            },
            {
              id: 'actions',
              header: t('Actions'),
              className: 'text-right',
              cellClassName: 'text-right',
              cell: (row) =>
                row.status === 1 ? (
                  <div className='flex justify-end gap-2'>
                    <Button
                      size='sm'
                      disabled={review.isPending}
                      onClick={() => handleApprove(row)}
                    >
                      {t('Approve')}
                    </Button>
                    <Button
                      size='sm'
                      variant='outline'
                      disabled={review.isPending}
                      onClick={() => {
                        setRejectTarget(row)
                        setRejectNote('')
                      }}
                    >
                      {t('Reject')}
                    </Button>
                  </div>
                ) : (
                  <span className='text-muted-foreground text-xs'>
                    {row.reviewed_at > 0 ? formatTimestamp(row.reviewed_at) : '--'}
                  </span>
                ),
            },
          ]}
        />
      )}

      <Dialog
        open={!!rejectTarget}
        onOpenChange={(open) => {
          if (!open) {
            setRejectTarget(null)
            setRejectNote('')
          }
        }}
        title={t('Reject invitation request')}
        description={t(
          'Tell {{username}} why this request is rejected.',
          { username: rejectTarget?.username ?? '' }
        )}
        contentClassName='max-w-md'
        headerClassName='text-left'
        contentHeight='auto'
        bodyClassName='space-y-3'
        footer={
          <>
            <Button
              variant='outline'
              onClick={() => {
                setRejectTarget(null)
                setRejectNote('')
              }}
              disabled={review.isPending}
            >
              {t('Cancel')}
            </Button>
            <Button
              variant='destructive'
              onClick={handleReject}
              disabled={review.isPending || !rejectNote.trim()}
            >
              {t('Reject')}
            </Button>
          </>
        }
      >
        <div className='space-y-1.5'>
          <Label htmlFor='reject-note'>{t('Rejection reason (required)')}</Label>
          <Textarea
            id='reject-note'
            rows={3}
            value={rejectNote}
            onChange={(event) => setRejectNote(event.target.value)}
            placeholder={t('Visible to the applicant')}
          />
        </div>
      </Dialog>
    </SettingsSection>
  )
}
