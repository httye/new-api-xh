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
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { CopyButton } from '@/components/copy-button'
import { Dialog } from '@/components/dialog'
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

import { safeNumberFieldProps } from '../../../utils/numeric-field'
import { useCreateInvitationCodes } from '../hooks'
import { INVITATION_CODE_MAX_BATCH_SIZE } from '../types'

const generateFormSchema = z.object({
  count: z.coerce
    .number()
    .int()
    .min(1, 'At least 1 invitation code is required')
    .max(INVITATION_CODE_MAX_BATCH_SIZE, 'At most 100 invitation codes per batch'),
  note: z.string().max(255).optional(),
  expireDays: z.coerce.number().int().min(0).max(3650),
})

type GenerateFormValues = z.infer<typeof generateFormSchema>

type GenerateInvitationCodesDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
}

const GENERATE_FORM_ID = 'generate-invitation-codes-form'

export function GenerateInvitationCodesDialog(
  props: GenerateInvitationCodesDialogProps
) {
  const { t } = useTranslation()
  const createCodes = useCreateInvitationCodes()
  const [generatedCodes, setGeneratedCodes] = useState<string[]>([])

  const form = useForm<GenerateFormValues>({
    resolver: zodResolver(generateFormSchema),
    defaultValues: { count: 5, note: '', expireDays: 0 },
  })

  useEffect(() => {
    if (props.open) {
      form.reset({ count: 5, note: '', expireDays: 0 })
      setGeneratedCodes([])
    }
  }, [props.open, form])

  const onSubmit = async (values: GenerateFormValues) => {
    const expireDays = Number(values.expireDays) || 0
    const expiredTime =
      expireDays > 0 ? Math.floor(Date.now() / 1000) + expireDays * 86400 : 0
    const res = await createCodes.mutateAsync({
      count: values.count,
      note: values.note?.trim() || '',
      expired_time: expiredTime,
    })
    setGeneratedCodes(res.data?.codes ?? [])
  }

  const footer =
    generatedCodes.length > 0 ? (
      <>
        <CopyButton
          value={generatedCodes.join('\n')}
          variant='outline'
          size='sm'
        >
          {t('Copy all')}
        </CopyButton>
        <Button type='button' onClick={() => props.onOpenChange(false)}>
          {t('Done')}
        </Button>
      </>
    ) : (
      <>
        <Button
          type='button'
          variant='outline'
          onClick={() => props.onOpenChange(false)}
          disabled={createCodes.isPending}
        >
          {t('Cancel')}
        </Button>
        <Button
          type='submit'
          form={GENERATE_FORM_ID}
          disabled={createCodes.isPending}
        >
          {t('Generate')}
        </Button>
      </>
    )

  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={t('Generate invitation codes')}
      description={t(
        'Each new account consumes one invitation code when invitation-only registration is enabled.'
      )}
      contentClassName='max-w-lg'
      headerClassName='text-left'
      contentHeight='auto'
      bodyClassName='space-y-4'
      footer={footer}
    >
      {generatedCodes.length > 0 ? (
        <div className='space-y-2'>
          <p className='text-sm font-medium'>
            {t('Generated invitation codes')}
          </p>
          <div className='bg-muted max-h-64 overflow-y-auto rounded-md p-3'>
            <pre className='font-mono text-xs break-all whitespace-pre-wrap'>
              {generatedCodes.join('\n')}
            </pre>
          </div>
        </div>
      ) : (
        <Form {...form}>
          <form
            id={GENERATE_FORM_ID}
            onSubmit={form.handleSubmit(onSubmit)}
            className='grid gap-4'
          >
            <FormField
              control={form.control}
              name='count'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Number of codes')}</FormLabel>
                  <FormControl>
                    <Input
                      type='number'
                      min={1}
                      max={100}
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormDescription>
                    {t('Up to 100 codes per batch')}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='note'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Note')}</FormLabel>
                  <FormControl>
                    <Input
                      placeholder={t('Optional, e.g. customer name')}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='expireDays'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Valid for (days)')}</FormLabel>
                  <FormControl>
                    <Input
                      type='number'
                      min={0}
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormDescription>
                    {t('0 means the codes never expire')}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </form>
        </Form>
      )}
    </Dialog>
  )
}
