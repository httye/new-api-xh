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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'

import { SettingsSection } from '../../../components/settings-section'
import { useUpdateOption } from '../../../hooks/use-update-option'
import type { InvitationRewardRules } from '../types'

type RewardRulesCardProps = {
  rules: InvitationRewardRules
}

type RuleFieldKey =
  | 'InvitationRewardMinLinuxDOTrustLevel'
  | 'InvitationRewardMinRegisterDays'
  | 'InvitationRewardActiveWindowDays'
  | 'InvitationRewardActiveMinDays'
  | 'InvitationRewardCodeExpireDays'

const RULE_FIELDS: {
  key: RuleFieldKey
  ruleKey: keyof InvitationRewardRules
  labelKey: string
  hintKey: string
  min: number
  max: number
}[] = [
  {
    key: 'InvitationRewardMinLinuxDOTrustLevel',
    ruleKey: 'min_linuxdo_trust_level',
    labelKey: 'Minimum LinuxDO trust level',
    hintKey: '0 means no requirement',
    min: 0,
    max: 4,
  },
  {
    key: 'InvitationRewardMinRegisterDays',
    ruleKey: 'min_register_days',
    labelKey: 'Minimum days since registration',
    hintKey: '0 means no requirement',
    min: 0,
    max: 3650,
  },
  {
    key: 'InvitationRewardActiveWindowDays',
    ruleKey: 'active_window_days',
    labelKey: 'Activity window (days)',
    hintKey: 'Counts days with token usage or check-in inside this window',
    min: 1,
    max: 365,
  },
  {
    key: 'InvitationRewardActiveMinDays',
    ruleKey: 'active_min_days',
    labelKey: 'Minimum active days in the window',
    hintKey: '0 means no requirement',
    min: 0,
    max: 365,
  },
  {
    key: 'InvitationRewardCodeExpireDays',
    ruleKey: 'code_expire_days',
    labelKey: 'Reward code validity (days)',
    hintKey: '0 means the granted code never expires',
    min: 0,
    max: 3650,
  },
  {
    key: 'InvitationRewardCooldownDays',
    ruleKey: 'cooldown_days',
    labelKey: 'Claim cooldown (days)',
    hintKey: 'Users can claim another code only after this many days',
    min: 0,
    max: 3650,
  },
  {
    key: 'InvitationRewardMaxUnused',
    ruleKey: 'max_unused',
    labelKey: 'Max unused codes per user',
    hintKey: 'How many unused reward codes a user may hold at the same time',
    min: 1,
    max: 100,
  },
  {
    key: 'InvitationRewardTokenWindowDays',
    ruleKey: 'token_window_days',
    labelKey: 'Token call window (days)',
    hintKey: 'Window used to count successful token calls',
    min: 1,
    max: 365,
  },
  {
    key: 'InvitationRewardMinTokenCalls',
    ruleKey: 'min_token_calls',
    labelKey: 'Minimum token calls in the window',
    hintKey: '0 means no requirement',
    min: 0,
    max: 1000000,
  },
]

/**
 * 达标自动发放规则的配置卡片：全部条件同时满足才发放一枚邀请码。
 * 规则落在 InvitationReward* 选项上，保存后 10 秒内生效。
 */
export function RewardRulesCard(props: RewardRulesCardProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  // 开关先本地乐观更新，避免依赖接口回包才翻转（服务端慢或缓存未刷新时看起来"点不动"）。
  const [enabled, setEnabled] = useState(props.rules.enabled)

  useEffect(() => {
    setEnabled(props.rules.enabled)
  }, [props.rules.enabled])

  const updateRule = (key: RuleFieldKey, value: number) => {
    updateOption.mutate({ key, value })
  }

  const toggleEnabled = (checked: boolean) => {
    setEnabled(checked)
    updateOption.mutate(
      { key: 'InvitationRewardEnabled', value: checked },
      {
        onError: () => setEnabled(props.rules.enabled),
      }
    )
  }

  return (
    <SettingsSection title={t('Automatic invitation codes for eligible users')}>
      <Alert>
        <AlertTitle>{t('How the reward works')}</AlertTitle>
        <AlertDescription className='text-sm'>
          {t(
            'Users who meet every configured condition receive one invitation code automatically. Days of activity are counted from token usage and check-in records inside the activity window.'
          )}
        </AlertDescription>
      </Alert>

      <div className='border-border flex items-center justify-between gap-4 rounded-lg border p-3'>
        <div className='space-y-1'>
          <Label htmlFor='invitation-reward-enabled'>
            {t('Enable automatic reward')}
          </Label>
          <p className='text-muted-foreground text-sm'>
            {t('Evaluate eligibility after each request and when checking manually')}
          </p>
        </div>
        <Switch
          id='invitation-reward-enabled'
          checked={enabled}
          disabled={updateOption.isPending}
          onCheckedChange={toggleEnabled}
        />
      </div>

      <div className='border-border flex items-center justify-between gap-4 rounded-lg border p-3'>
        <div className='space-y-1'>
          <Label htmlFor='invitation-reward-require-approval'>
            {t('Require administrator approval')}
          </Label>
          <p className='text-muted-foreground text-sm'>
            {t(
              'When enabled, eligible users submit a request and an administrator must approve it before a code is issued.'
            )}
          </p>
        </div>
        <Switch
          id='invitation-reward-require-approval'
          checked={props.rules.require_approval}
          disabled={updateOption.isPending}
          onCheckedChange={(checked) =>
            updateOption.mutate({
              key: 'InvitationRewardRequireApproval',
              value: checked,
            })
          }
        />
      </div>

      <div className='grid gap-4 md:grid-cols-2 xl:grid-cols-3'>
        {RULE_FIELDS.map((field) => (
          <div key={field.key} className='space-y-1.5'>
            <Label htmlFor={field.key}>{t(field.labelKey)}</Label>
            <Input
              id={field.key}
              type='number'
              min={field.min}
              max={field.max}
              defaultValue={String(props.rules[field.ruleKey])}
              disabled={updateOption.isPending}
              onBlur={(event) => {
                const next = Number.parseInt(event.target.value, 10)
                const value = Number.isFinite(next) ? next : field.min
                const current = props.rules[field.ruleKey]
                if (value !== current) {
                  updateRule(field.key, value)
                }
              }}
            />
            <p className='text-muted-foreground text-xs'>{t(field.hintKey)}</p>
          </div>
        ))}
      </div>
    </SettingsSection>
  )
}
