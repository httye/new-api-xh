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
import { zodResolver } from '@hookform/resolvers/zod'
import { Loader2, Shield } from 'lucide-react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'

import { AuthLayout } from '../auth-layout'

const invitationRegisterSchema = z.object({
  invitationCode: z.string().trim().min(1, 'Please enter your invitation code'),
})

type InvitationRegisterValues = z.infer<typeof invitationRegisterSchema>

type OAuthRegisterInvitationScreenProps = {
  providerName: string
  suggestedUsername?: string
  isSubmitting: boolean
  onSubmit: (invitationCode: string) => void
  onBack: () => void
}

/**
 * 第三方授权已成功，但站点要求邀请码时才建号：这里收集邀请码，
 * 不填就直接返回则不会创建任何账号。
 */
export function OAuthRegisterInvitationScreen(
  props: OAuthRegisterInvitationScreenProps
) {
  const { t } = useTranslation()
  const form = useForm<InvitationRegisterValues>({
    resolver: zodResolver(invitationRegisterSchema),
    defaultValues: { invitationCode: '' },
  })

  return (
    <AuthLayout>
      <div className='w-full space-y-6'>
        <div className='flex flex-col items-center space-y-4 text-center'>
          <div className='bg-muted flex h-16 w-16 items-center justify-center rounded-2xl'>
            <Shield className='h-8 w-8' />
          </div>
          <div className='space-y-2'>
            <h2 className='text-2xl font-semibold tracking-tight'>
              {t('Finish registration with an invitation code')}
            </h2>
            <p className='text-muted-foreground text-sm sm:text-base'>
              {t(
                'Your {{provider}} account is authorized. Enter an invitation code to create the account, otherwise no account will be created.',
                { provider: props.providerName || 'OAuth' }
              )}
            </p>
          </div>
        </div>

        <Form {...form}>
          <form
            className='space-y-4'
            onSubmit={form.handleSubmit((values) =>
              props.onSubmit(values.invitationCode.trim())
            )}
          >
            <FormField
              control={form.control}
              name='invitationCode'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Invitation code')}</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      autoComplete='off'
                      className='font-mono'
                      placeholder={t('Enter your invitation code')}
                    />
                  </FormControl>
                  <FormDescription>
                    {props.suggestedUsername
                      ? t('The new account will use the username {{username}}.', {
                          username: props.suggestedUsername,
                        })
                      : t(
                          'Registration is invitation-only. Ask the operator for an invitation code.'
                        )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button
              type='submit'
              className='w-full justify-center gap-2'
              disabled={props.isSubmitting}
            >
              {props.isSubmitting ? (
                <Loader2 className='h-4 w-4 animate-spin' />
              ) : null}
              {t('Create account')}
            </Button>

            <Button
              type='button'
              variant='ghost'
              className='w-full'
              disabled={props.isSubmitting}
              onClick={props.onBack}
            >
              {t('Cancel and return to sign in')}
            </Button>
          </form>
        </Form>
      </div>
    </AuthLayout>
  )
}
