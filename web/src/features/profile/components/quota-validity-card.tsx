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
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { api } from '@/lib/api'
import { formatNumber } from '@/lib/format'
import { requireServerSuccess } from '@/lib/server-error-message'

type QuotaGrantSummary = {
  kind: string
  amount: number
  consumed: number
  remaining: number
  expire_at: number
}

type QuotaGrantsResponse = {
  summary: QuotaGrantSummary[]
  checkin_expire_days: number
  redeem_expire_days: number
}

const KIND_LABELS: Record<string, string> = {
  checkin: 'Check-in quota',
  redeem: 'Redemption code quota',
}

/** 展示签到余额与兑换码余额各自的剩余量与到期时间。 */
export function QuotaValidityCard() {
  const { t } = useTranslation()
  const { data } = useQuery({
    queryKey: ['quota-grants'],
    queryFn: async () =>
      requireServerSuccess(
        await api.get('/api/user/quota_grants')
      ).data as QuotaGrantsResponse,
  })

  const rows = (data?.summary ?? []).filter((item) => item.remaining > 0)

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t('Quota validity')}</CardTitle>
        <CardDescription>
          {t(
            'Expired quota is cleared automatically once the validity period ends.'
          )}
        </CardDescription>
      </CardHeader>
      <CardContent className='space-y-2 text-sm'>
        {rows.length === 0 ? (
          <p className='text-muted-foreground'>
            {t('No expiring quota right now')}
          </p>
        ) : (
          rows.map((item) => {
            const daysLeft =
              item.expire_at > 0
                ? Math.max(
                    Math.ceil((item.expire_at * 1000 - Date.now()) / 86_400_000),
                    0
                  )
                : 0
            return (
              <div
                key={item.kind}
                className='border-border flex items-center justify-between gap-3 rounded-lg border px-3 py-2'
              >
                <span>{t(KIND_LABELS[item.kind] ?? item.kind)}</span>
                <span className='flex items-center gap-3'>
                  <span className='tabular-nums font-medium'>
                    {formatNumber(item.remaining)}
                  </span>
                  <span className='text-muted-foreground text-xs'>
                    {item.expire_at > 0
                      ? t('Expires in {{days}} day(s)', { days: daysLeft })
                      : t('Never expires')}
                  </span>
                </span>
              </div>
            )
          })
        )}
      </CardContent>
    </Card>
  )
}
