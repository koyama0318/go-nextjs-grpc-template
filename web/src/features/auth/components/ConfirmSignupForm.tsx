'use client'

import { useRouter } from 'next/navigation'
import { useId, useState, useTransition } from 'react'
import { Button } from '@/ui-components/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'
import { confirmSignupAction } from '../actions'
import type { ConfirmSignupFormData } from '../models'

type ConfirmSignupFormProps = {
  email: string
}

export function ConfirmSignupForm({ email }: ConfirmSignupFormProps) {
  const router = useRouter()
  const codeId = useId()
  const [formData, setFormData] = useState<ConfirmSignupFormData>({
    email,
    code: ''
  })
  const [error, setError] = useState('')
  const [isPending, startTransition] = useTransition()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    startTransition(async () => {
      try {
        await confirmSignupAction(formData)
        router.push('/login')
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Network error occurred')
      }
    })
  }

  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle>メールアドレス確認</CardTitle>
        <CardDescription>{email} に送信された6桁の確認コードを入力してください</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={codeId}>確認コード</Label>
            <Input
              id={codeId}
              type="text"
              value={formData.code}
              onChange={e => setFormData({ ...formData, code: e.target.value })}
              required
              maxLength={6}
              pattern="[0-9]{6}"
              placeholder="123456"
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <Button type="submit" disabled={isPending} className="w-full">
            {isPending ? '確認中...' : '確認'}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
