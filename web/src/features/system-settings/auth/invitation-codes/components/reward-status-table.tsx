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
import { StatusBadge } from '@/components/status-badge'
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

import { SettingsSection } from '../../../components/settings-section'
import { useCheckInvitationRewards, useInvitationRewards } from '../hooks'

const PAGE_SIZE = 200

/**
 * 达标状态与发放记录：展示每个用户的 LinuxDO 等级、注册天数、窗口内活跃天数、
 * 是否达标、已发放的邀请码，并提供「检查并发放」。
 */
export function RewardStatusTable() {
  const { t } = useTranslation()
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [filter, setFilter] = useState('all')
  const checkRewards = useCheckInvitationRewards()

  const query = useMemo(
    () => ({ p: 1, page_size: PAGE_SIZE, keyword, filter }),
    [keyword, filter]
  )
  const { data, isLoading } = useInvitationRewards(query)
  const rows = data?.items ?? []
  const rules = data?.rules
  const total = data?.total ?? 0

  const filterOptions = [
    { value: 'all', label: t('All users') },
    { value: 'eligible', label: t('Eligible only') },
    { value: 'granted', label: t('Granted only') },
  ]

  return (
    <SettingsSection title={t('Eligibility and granted codes')}>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex min-w-0 flex-1 flex-wrap items-center gap-2'>
          <Input
            className='max-w-xs'
            value={keywordInput}
            placeholder={t('Search by username, email or LinuxDO ID')}
            aria-label={t('Search by username, email or LinuxDO ID')}
            onChange={(event) => setKeywordInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                setKeyword(keywordInput.trim())
              }
            }}
          />
          <Button variant='outline' onClick={() => setKeyword(keywordInput.trim())}>
            {t('Search')}
          </Button>
          <Select
            value={filter}
            items={filterOptions}
            onValueChange={(value) => setFilter(String(value))}
          >
            <SelectTrigger className='w-44'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {filterOptions.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Button
          size='sm'
          disabled={checkRewards.isPending}
          onClick={() => checkRewards.mutate(undefined)}
        >
          {t('Check and grant now')}
        </Button>
      </div>

      <p className='text-muted-foreground text-sm'>
        {rules
          ? t(
              'Rules in effect: LinuxDO level ≥ {{level}}, registered ≥ {{days}} days, active ≥ {{active}} days within {{window}} days.',
              {
                level: rules.min_linuxdo_trust_level,
                days: rules.min_register_days,
                active: rules.active_min_days,
                window: rules.active_window_days,
              }
            )
          : null}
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
          data={rows}
          getRowKey={(row) => row.user_id}
          emptyClassName='text-sm'
          emptyContent={t('No users to show')}
          columns={[
            {
              id: 'username',
              header: t('User'),
              cellClassName: 'font-medium',
              cell: (row) => (
                <div className='flex flex-col'>
                  <span>{row.username}</span>
                  <span className='text-muted-foreground text-xs'>
                    #{row.user_id} {row.email}
                  </span>
                </div>
              ),
            },
            {
              id: 'linuxdo',
              header: t('LinuxDO level'),
              cell: (row) =>
                row.linux_do_id
                  ? `L${row.linux_do_trust_level}`
                  : t('Not bound'),
            },
            {
              id: 'register-days',
              header: t('Registered days'),
              cellClassName: 'tabular-nums',
              cell: (row) => row.register_days,
            },
            {
              id: 'active-days',
              header: t('Active days'),
              cellClassName: 'tabular-nums',
              cell: (row) => (
                <span title={t('token {{token}} · check-in {{checkin}}', {
                  token: row.activity_days,
                  checkin: row.checkin_days,
                })}>
                  {row.active_days}
                </span>
              ),
            },
            {
              id: 'token-calls',
              header: t('Token calls'),
              cellClassName: 'tabular-nums',
              cell: (row) => row.token_calls ?? 0,
            },
            {
              id: 'eligible',
              header: t('Eligible'),
              cell: (row) => (
                <BadgeCell>
                  <StatusBadge
                    label={row.eligible ? t('Yes') : t('No')}
                    variant={row.eligible ? 'success' : 'neutral'}
                    copyable={false}
                  />
                </BadgeCell>
              ),
            },
            {
              id: 'missing',
              header: t('Missing conditions'),
              cellClassName: 'text-muted-foreground max-w-[260px] text-xs',
              cell: (row) =>
                row.missing_conditions?.length
                  ? row.missing_conditions
                      .map((condition) =>
                        t(condition.key, condition.params as Record<string, string>)
                      )
                      .join('；')
                  : '--',
            },
            {
              id: 'reward-code',
              header: t('Granted code'),
              cell: (row) =>
                row.reward_code ? (
                  <BadgeCell>
                    <StatusBadge
                      label={row.reward_code}
                      variant='info'
                      copyable
                    />
                  </BadgeCell>
                ) : (
                  '--'
                ),
            },
            {
              id: 'granted-at',
              header: t('Granted at'),
              cellClassName: 'text-muted-foreground text-sm',
              cell: (row) =>
                row.reward_granted_at > 0
                  ? formatTimestamp(row.reward_granted_at)
                  : '--',
            },
          ]}
        />
      )}
    </SettingsSection>
  )
}
